package main

import (
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

type fixtureBackend struct {
	v    map[string]Value
	fail string
	d    Device
}

func fixture() *fixtureBackend {
	return &fixtureBackend{v: map[string]Value{"one": {"b", "false", false}, "two": {"b", "false", false}}, d: Device{"device", "Fixture", "id", true}}
}
func (f *fixtureBackend) devices() ([]Device, error) { return []Device{f.d}, nil }
func (f *fixtureBackend) plan(d Device, p Profile) ([]Change, []string, error) {
	return []Change{{"one", f.v["one"], Value{Kind: "b", Data: "true"}}, {"two", f.v["two"], Value{Kind: "b", Data: "true"}}}, nil, nil
}
func (f *fixtureBackend) read(d Device, k string) (Value, error) { return f.v[k], nil }
func (f *fixtureBackend) write(d Device, k string, v Value) error {
	if k == f.fail {
		return errors.New("injected failure")
	}
	f.v[k] = v
	return nil
}
func (f *fixtureBackend) settings() error         { return nil }
func (f *fixtureBackend) startDrag(Profile) error { return nil }
func (f *fixtureBackend) stopDrag() error         { return nil }
func (f *fixtureBackend) dragStatus() string      { return "fixture" }
func TestApplyRollback(t *testing.T) {
	f := fixture()
	a := app{b: f, dir: t.TempDir()}
	if _, e := a.apply(f.d, defaults()); e != nil {
		t.Fatal(e)
	}
	if !a.pending() || f.v["one"].Data != "true" || f.v["two"].Data != "true" {
		t.Fatal("apply failed")
	}
	if _, e := a.apply(f.d, defaults()); e == nil {
		t.Fatal("must refuse pending")
	}
	if e := a.restore(); e != nil {
		t.Fatal(e)
	}
	if a.pending() || f.v["one"].Data != "false" || f.v["two"].Data != "false" {
		t.Fatal("rollback failed")
	}
}
func TestFailedWriteRestores(t *testing.T) {
	f := fixture()
	f.fail = "two"
	a := app{b: f, dir: t.TempDir()}
	if _, e := a.apply(f.d, defaults()); e == nil {
		t.Fatal("expected failure")
	}
	if a.pending() || f.v["one"].Data != "false" {
		t.Fatal("failed write did not restore")
	}
}
func TestExternalChangePreserved(t *testing.T) {
	f := fixture()
	a := app{b: f, dir: t.TempDir()}
	if _, e := a.apply(f.d, defaults()); e != nil {
		t.Fatal(e)
	}
	f.v["two"] = Value{Kind: "b", Data: "external"}
	if e := a.restore(); e == nil {
		t.Fatal("external change should refuse")
	}
	if f.v["two"].Data != "external" || !a.pending() {
		t.Fatal("external change overwritten or backup lost")
	}
}
func TestChangedDeviceRefused(t *testing.T) {
	f := fixture()
	a := app{b: f, dir: t.TempDir()}
	d := f.d
	d.Fingerprint = "other"
	if _, e := a.apply(d, defaults()); e == nil || a.pending() {
		t.Fatal("identity must be verified")
	}
}
func TestAPIAuthAndHost(t *testing.T) {
	a := app{b: fixture(), dir: t.TempDir(), host: "127.0.0.1:1234", token: "secret", profile: defaults()}
	h := a.handler()
	for _, c := range []struct {
		host, token, origin string
		code                int
	}{{a.host, "", "", 403}, {"other.test", "secret", "", 403}, {a.host, "secret", "https://other.test", 403}, {a.host, "secret", "http://" + a.host, 200}} {
		r := httptest.NewRequest("POST", "http://"+c.host+"/api", strings.NewReader(`{"action":"status"}`))
		r.Header.Set("X-PrecisionPad", c.token)
		r.Header.Set("Origin", c.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.code {
			t.Fatalf("got %d want %d", w.Code, c.code)
		}
	}
}
func TestInstanceLock(t *testing.T) {
	p := filepath.Join(t.TempDir(), "lock")
	f, e := instanceLock(p)
	if e != nil {
		t.Fatal(e)
	}
	if f2, e := instanceLock(p); e == nil {
		f2.Close()
		t.Fatal("second instance allowed")
	}
	f.Close()
	f, e = instanceLock(p)
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
}
