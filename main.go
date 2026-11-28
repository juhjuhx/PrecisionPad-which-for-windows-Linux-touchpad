package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed ui/*
var assets embed.FS

const version = "0.1.0-preview-r04"

func run(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if e != nil {
		return "", fmt.Errorf("%s: %w (%s)", name, e, strings.TrimSpace(string(b)))
	}
	return strings.TrimSpace(string(b)), nil
}
func atomicJSON(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".pp-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	if c := f.Close(); e == nil {
		e = c
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func readJSON(path string, v any) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 65536))
	d.DisallowUnknownFields()
	if e = d.Decode(v); e != nil {
		return e
	}
	var extra any
	if e = d.Decode(&extra); e != io.EOF {
		return errors.New("unexpected trailing data")
	}
	return nil
}

type app struct {
	mu               sync.Mutex
	b                Backend
	dir, token, host string
	profile          Profile
	profileOrigin    string
	quit             chan struct{}
	once             sync.Once
	demo             bool
	notice           string
}

func (a *app) snapshotPath() string { return filepath.Join(a.dir, "rollback.json") }
func (a *app) pending() bool        { _, e := os.Stat(a.snapshotPath()); return !os.IsNotExist(e) }
func (a *app) resolve(id, fp string) (Device, error) {
	ds, e := a.b.devices()
	if e != nil {
		return Device{}, e
	}
	for _, d := range ds {
		if d.ID == id && d.Fingerprint == fp {
			return d, nil
		}
	}
	return Device{}, errors.New("touchpad not found or identity changed; no changes made")
}
func (a *app) apply(d Device, p Profile) ([]string, error) {
	if a.pending() {
		return nil, errors.New("已有待確認的備份；先復原或保留設定")
	}
	if e := p.validate(); e != nil {
		return nil, e
	}
	d, e := a.resolve(d.ID, d.Fingerprint)
	if e != nil {
		return nil, e
	}
	changes, notes, e := a.b.plan(d, p)
	if e != nil {
		return notes, e
	}
	if len(changes) == 0 {
		return notes, nil
	}
	s := Snapshot{1, runtime.GOOS, d, changes}
	if e = atomicJSON(a.snapshotPath(), s); e != nil {
		return notes, e
	}
	for _, c := range changes {
		var current Value
		current, e = a.b.read(d, c.Key)
		if e == nil && !equal(current, c.Before) {
			e = fmt.Errorf("external change: %s", c.Key)
		}
		if e == nil {
			e = a.b.write(d, c.Key, c.After)
		}
		if e == nil {
			var v Value
			v, e = a.b.read(d, c.Key)
			if e == nil && !equal(v, c.After) {
				e = fmt.Errorf("readback mismatch: %s", c.Key)
			}
		}
		if e != nil {
			re := a.restore()
			return notes, fmt.Errorf("apply failed: %v; rollback result: %v", e, re)
		}
	}
	return notes, nil
}
func (a *app) restore() error {
	var s Snapshot
	if e := readJSON(a.snapshotPath(), &s); e != nil {
		return e
	}
	if s.Version != 1 || s.Platform != runtime.GOOS {
		return errors.New("incompatible rollback file")
	}
	d, e := a.resolve(s.Device.ID, s.Device.Fingerprint)
	if e != nil {
		return e
	}
	var errs []string
	for i := len(s.Changes) - 1; i >= 0; i-- {
		c := s.Changes[i]
		v, e := a.b.read(d, c.Key)
		if e == nil && equal(v, c.Before) {
			continue
		}
		if e == nil && !equal(v, c.After) {
			e = errors.New("changed externally; refusing overwrite")
		}
		if e == nil {
			e = a.b.write(d, c.Key, c.Before)
		}
		if e == nil {
			v, e = a.b.read(d, c.Key)
			if e == nil && !equal(v, c.Before) {
				e = errors.New("rollback readback mismatch")
			}
		}
		if e != nil {
			errs = append(errs, c.Key+": "+e.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return os.Remove(a.snapshotPath())
}
func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || r.Method != "GET" {
			http.NotFound(w, r)
			return
		}
		b, _ := assets.ReadFile("ui/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, strings.ReplaceAll(string(b), "__TOKEN__", a.token))
	})
	for _, name := range []string{"style.css", "app.js"} {
		n := name
		mux.HandleFunc("/"+n, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" {
				http.Error(w, "method", 405)
				return
			}
			b, _ := assets.ReadFile("ui/" + n)
			if strings.HasSuffix(n, "css") {
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
			} else {
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			}
			w.Write(b)
		})
	}
	mux.HandleFunc("/api", a.api)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != a.host {
			http.Error(w, "invalid host", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func (a *app) api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	out := map[string]any{}
	send := func(e error) {
		if e != nil {
			out["error"] = e.Error()
			w.WriteHeader(400)
		}
		json.NewEncoder(w).Encode(out)
	}
	if r.Method != "POST" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-PrecisionPad")), []byte(a.token)) != 1 || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+a.host) {
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]string{"error": "forbidden"})
		return
	}
	var q struct {
		Action  string  `json:"action"`
		Device  Device  `json:"device"`
		Profile Profile `json:"profile"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&q); e != nil {
		send(e)
		return
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		send(errors.New("unexpected trailing JSON"))
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	var e error
	switch q.Action {
	case "status":
		ds, err := a.b.devices()
		out["devices"] = ds
		out["diagnostic"] = a.notice
		if err != nil {
			out["diagnostic"] = err.Error()
		}
		out["profile"] = a.profile
		out["profileOrigin"] = a.profileOrigin
		out["platform"] = runtime.GOOS
		out["version"] = version
		out["demo"] = a.demo
	case "save":
		if e = q.Profile.validate(); e == nil {
			e = atomicJSON(filepath.Join(a.dir, "profile.json"), q.Profile)
			if e == nil {
				a.profile = q.Profile
				a.profileOrigin = "SAVED"
			}
		}
	case "preview":
		if a.demo {
			e = errors.New("demo: no real system settings observed")
			break
		}
		if e = q.Profile.validate(); e != nil {
			break
		}
		var d Device
		if d, e = a.resolve(q.Device.ID, q.Device.Fingerprint); e != nil {
			break
		}
		var changes []Change
		var notes []string
		changes, notes, e = a.b.plan(d, q.Profile)
		if e == nil {
			if changes == nil {
				changes = []Change{}
			}
			out["changes"] = changes
			out["notes"] = notes
			out["effective"] = "NOT_VERIFIED"
		}
	case "apply":
		if a.demo {
			e = errors.New("demo cannot modify system")
			break
		}
		out["notes"], e = a.apply(q.Device, q.Profile)
	case "rollback":
		if a.demo {
			e = errors.New("demo mode")
			break
		}
		e = a.restore()
	case "commit":
		if a.demo {
			e = errors.New("demo mode")
			break
		}
		e = os.Remove(a.snapshotPath())
	case "settings":
		if !a.demo {
			e = a.b.settings()
		}
	case "start":
		if a.demo {
			e = errors.New("demo mode")
			break
		}
		if e = q.Profile.validate(); e == nil {
			e = a.b.startDrag(q.Profile)
		}
	case "stop":
		e = a.b.stopDrag()
	case "quit":
		e = a.b.stopDrag()
		if e == nil {
			a.once.Do(func() { close(a.quit) })
		}
	default:
		e = errors.New("unknown action")
	}
	out["pending"] = a.pending()
	out["dragStatus"] = a.b.dragStatus()
	send(e)
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("PrecisionPad", version, runtime.GOOS, runtime.GOARCH)
		return
	}
	demo := false
	noOpen := false
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--demo":
			demo = true
		case "--no-open":
			noOpen = true
		default:
			log.Fatal("unknown argument: " + arg)
		}
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		log.Fatal(e)
	}
	dir = filepath.Join(dir, "PrecisionPad")
	if demo {
		dir, e = os.MkdirTemp("", "precisionpad-demo-")
		if e != nil {
			log.Fatal(e)
		}
		defer os.RemoveAll(dir)
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		log.Fatal(e)
	}
	lock, e := instanceLock(filepath.Join(dir, "instance.lock"))
	if e != nil {
		log.Fatal("PrecisionPad is already running or cannot lock its configuration: ", e)
	}
	defer lock.Close()
	b := make([]byte, 32)
	if _, e = rand.Read(b); e != nil {
		log.Fatal(e)
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		log.Fatal(e)
	}
	a := &app{b: newBackend(), dir: dir, token: hex.EncodeToString(b), host: l.Addr().String(), profile: defaults(), profileOrigin: "DEFAULTS", quit: make(chan struct{}), demo: demo}
	if e = readJSON(filepath.Join(dir, "profile.json"), &a.profile); e != nil || a.profile.validate() != nil {
		a.profile = defaults()
		if !os.IsNotExist(e) {
			a.notice = "Invalid saved profile; defaults loaded without overwriting it."
		}
	} else {
		a.profileOrigin = "SAVED"
	}
	if demo {
		a.b = &demoBackend{}
	}
	srv := &http.Server{Handler: a.handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	go func() {
		if e := srv.Serve(l); e != nil && e != http.ErrServerClosed {
			log.Print(e)
			a.once.Do(func() { close(a.quit) })
		}
	}()
	url := "http://" + a.host + "/"
	fmt.Println(url)
	if !noOpen {
		if e := openURL(url); e != nil {
			log.Print("Open the URL above manually: ", e)
		}
	}
	s := make(chan os.Signal, 1)
	signal.Notify(s, os.Interrupt)
	select {
	case <-s:
	case <-a.quit:
	}
	signal.Stop(s)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.b.stopDrag(); err != nil {
		log.Print("Shutdown: input release not confirmed: ", err)
		// Preserve on-disk rollback data and explicitly fail instead of reporting success.
		lock.Close()
		if demo {
			os.RemoveAll(dir)
		}
		os.Exit(1)
	}
}
