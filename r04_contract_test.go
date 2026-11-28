package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWindowsAAPSemantics(t *testing.T) {
	p := defaults()
	p.TypingGuard = false
	if v := winSpecs(p)["AAPThreshold"].Data; v != "0" {
		t.Fatalf("guard disabled must request maximum sensitivity (0), got %s", v)
	}
	p.TypingGuard = true
	if v := winSpecs(p)["AAPThreshold"].Data; v != "2" {
		t.Fatalf("guard enabled must request medium sensitivity (2), got %s", v)
	}
}

func TestPreviewReadOnly(t *testing.T) {
	f := fixture()
	a := app{b: f, dir: t.TempDir(), host: "127.0.0.1:1234", token: "secret", profile: defaults()}
	body, _ := json.Marshal(map[string]any{"action": "preview", "profile": defaults(), "device": f.d})
	r := httptest.NewRequest("POST", "http://"+a.host+"/api", strings.NewReader(string(body)))
	r.Header.Set("X-PrecisionPad", a.token)
	w := httptest.NewRecorder()
	a.handler().ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("preview status=%d: %s", w.Code, w.Body.String())
	}
	var x struct {
		Changes   []Change `json:"changes"`
		Effective string   `json:"effective"`
		Pending   bool     `json:"pending"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &x); e != nil {
		t.Fatal(e)
	}
	if len(x.Changes) != 2 || x.Effective != "NOT_VERIFIED" || x.Pending || a.pending() || f.v["one"].Data != "false" || f.v["two"].Data != "false" {
		t.Fatal("preview altered state or misrepresented evidence", x)
	}
}

func TestPreviewRejectsInvalidAndChangedDevice(t *testing.T) {
	f := fixture()
	a := app{b: f, dir: t.TempDir(), host: "127.0.0.1:1234", token: "secret", profile: defaults()}
	p := defaults()
	bad := p
	bad.Speed = 101
	d := f.d
	d.Fingerprint = "different"
	for _, tc := range []struct {
		p    Profile
		d    Device
		demo bool
	}{{bad, f.d, false}, {p, d, false}, {p, f.d, true}} {
		a.demo = tc.demo
		body, _ := json.Marshal(map[string]any{"action": "preview", "profile": tc.p, "device": tc.d})
		r := httptest.NewRequest("POST", "http://"+a.host+"/api", strings.NewReader(string(body)))
		r.Header.Set("X-PrecisionPad", a.token)
		w := httptest.NewRecorder()
		a.handler().ServeHTTP(w, r)
		if w.Code != 400 || a.pending() || f.v["one"].Data != "false" {
			t.Fatal("invalid preview should fail without writes", w.Code, w.Body.String())
		}
	}
}
