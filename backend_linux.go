package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

const kwinService = "org.kde.KWin"
const kwinIface = "org.kde.KWin.InputDevice"
const kwinPrefix = "/org/kde/KWin/InputDevice/"

var eventPath = regexp.MustCompile(`^/org/kde/KWin/InputDevice/event[0-9]+$`)

type linuxBackend struct{}

func newBackend() Backend { return &linuxBackend{} }
func bus(args ...string) (string, error) {
	return run("busctl", append([]string{"--user", "--no-pager", "--timeout=3s"}, args...)...)
}
func prop(path, key string) (Value, error) {
	if !eventPath.MatchString(path) {
		return Value{}, errors.New("invalid touchpad path")
	}
	s, e := bus("get-property", kwinService, path, kwinIface, key)
	if e != nil {
		return Value{}, e
	}
	v := strings.SplitN(s, " ", 2)
	if len(v) != 2 {
		return Value{}, errors.New("unexpected D-Bus reply")
	}
	return Value{Kind: v[0], Data: strings.TrimSpace(v[1])}, nil
}
func (b *linuxBackend) devices() ([]Device, error) {
	if os.Getenv("XDG_SESSION_TYPE") != "wayland" {
		return nil, errors.New("此版本需要 KDE Plasma Wayland 工作階段；目前未偵測到 Wayland")
	}
	s, e := bus("tree", "--list", kwinService)
	if e != nil {
		return nil, e
	}
	ds := []Device{}
	for _, l := range strings.Fields(s) {
		if !eventPath.MatchString(l) {
			continue
		}
		v, e := prop(l, "touchpad")
		if e != nil || v.Data != "true" {
			continue
		}
		n, e := prop(l, "name")
		if e != nil {
			continue
		}
		name, e := strconv.Unquote(n.Data)
		if e != nil {
			name = n.Data
		}
		vendor, e1 := prop(l, "vendor")
		product, e2 := prop(l, "product")
		if e1 != nil || e2 != nil {
			continue
		}
		g, _ := prop(l, "gestureSupport")
		ds = append(ds, Device{l, name, vendor.Data + ":" + product.Data + ":" + name, g.Data == "true"})
	}
	if len(ds) == 0 {
		return ds, errors.New("KWin 未回報可設定的觸控板")
	}
	return ds, nil
}
func boolean(b bool) Value    { return Value{Kind: "b", Data: strconv.FormatBool(b)} }
func decimal(v float64) Value { return Value{Kind: "d", Data: strconv.FormatFloat(v, 'f', 4, 64)} }

type linuxSetting struct {
	key, support string
	value        Value
}

func linuxSpecs(p Profile) []linuxSetting {
	return []linuxSetting{{"pointerAcceleration", "supportsPointerAcceleration", decimal(float64(p.Speed)/50 - 1)}, {"naturalScroll", "supportsNaturalScroll", boolean(p.Natural)}, {"tapToClick", "", boolean(p.Tap)}, {"tapAndDrag", "", boolean(p.TapDrag)}, {"disableWhileTyping", "supportsDisableWhileTyping", boolean(p.TypingGuard)}, {"scrollFactor", "", decimal(p.ScrollFactor)}}
}

// Mutually exclusive KWin properties are saved/restored as one logical value.
var linuxModes = map[string][]string{
	"accelerationMode": {"pointerAccelerationProfileAdaptive", "pointerAccelerationProfileFlat"},
	"scrollMode":       {"scrollTwoFinger", "scrollEdge", "scrollOnButtonDown"},
	"clickMode":        {"clickMethodClickfinger", "clickMethodAreas"},
}

func (b *linuxBackend) plan(d Device, p Profile) ([]Change, []string, error) {
	notes := []string{"保留 KWin 原生四指手勢；雙指捏合及慣性由應用程式處理。", "三指拖曳由原生 libinput／合成器處理；若未提供開關，另見套件內的 Linux-native-drag.md。"}
	cs := []Change{}
	for _, s := range linuxSpecs(p) {
		if s.support != "" {
			v, e := prop(d.ID, s.support)
			if e != nil || v.Data != "true" {
				notes = append(notes, s.key+": 不支援，未變更")
				continue
			}
		}
		v, e := b.read(d, s.key)
		if e != nil || v.Kind != s.value.Kind || !linuxAllowed(s.key, v) {
			notes = append(notes, s.key+": 不可用，未變更")
			continue
		}
		if !equal(v, s.value) {
			cs = append(cs, Change{s.key, v, s.value})
		}
	}
	mode := "pointerAccelerationProfileAdaptive"
	if !p.Adaptive {
		mode = "pointerAccelerationProfileFlat"
	}
	group := []struct{ key, target, support string }{{"accelerationMode", mode, "supports" + strings.ToUpper(mode[:1]) + mode[1:]}}
	if p.TwoFinger {
		group = append(group, struct{ key, target, support string }{"scrollMode", "scrollTwoFinger", "supportsScrollTwoFinger"}, struct{ key, target, support string }{"clickMode", "clickMethodClickfinger", "supportsClickMethodClickfinger"})
	} else {
		notes = append(notes, "Linux 停用雙指操作請使用原生設定，本程式未停用雙指滾動。")
	}
	for _, g := range group {
		support, e := prop(d.ID, g.support)
		if e != nil || support.Data != "true" {
			notes = append(notes, g.key+": 不支援，未變更")
			continue
		}
		v, e := b.read(d, g.key)
		if e != nil {
			notes = append(notes, g.key+": 無法安全備份原模式，未變更")
			continue
		}
		target := Value{Kind: "mode", Data: g.target}
		if !equal(v, target) {
			cs = append(cs, Change{g.key, v, target})
		}
	}
	return cs, notes, nil
}
func linuxAllowed(k string, v Value) bool {
	if v.Missing {
		return false
	}
	if modes, ok := linuxModes[k]; ok {
		for _, m := range modes {
			if v.Kind == "mode" && v.Data == m {
				return true
			}
		}
		return false
	}
	if k == "pointerAcceleration" || k == "scrollFactor" {
		x, e := strconv.ParseFloat(v.Data, 64)
		return e == nil && v.Kind == "d" && ((k == "pointerAcceleration" && inRange(x, -1, 1)) || (k == "scrollFactor" && inRange(x, .01, 100)))
	}
	switch k {
	case "naturalScroll", "tapToClick", "tapAndDrag", "disableWhileTyping":
		return v.Kind == "b" && (v.Data == "true" || v.Data == "false")
	}
	return false
}
func (b *linuxBackend) read(d Device, k string) (Value, error) {
	if modes, ok := linuxModes[k]; ok {
		active := ""
		for _, m := range modes {
			v, e := prop(d.ID, m)
			if e != nil || v.Kind != "b" {
				return Value{}, errors.New("unknown mode property")
			}
			if v.Data == "true" {
				if active != "" {
					return Value{}, errors.New("multiple active modes")
				}
				active = m
			}
		}
		if active == "" {
			return Value{}, errors.New("unknown or disabled native mode")
		}
		return Value{Kind: "mode", Data: active}, nil
	}
	return prop(d.ID, k)
}
func (b *linuxBackend) write(d Device, k string, v Value) error {
	if !linuxAllowed(k, v) || !eventPath.MatchString(d.ID) {
		return errors.New("invalid setting")
	}
	touch, e := prop(d.ID, "touchpad")
	if e != nil || touch.Data != "true" {
		return errors.New("not a touchpad")
	}
	n, e := prop(d.ID, "name")
	if e != nil {
		return e
	}
	name, e := strconv.Unquote(n.Data)
	if e != nil {
		name = n.Data
	}
	vendor, e := prop(d.ID, "vendor")
	if e != nil {
		return e
	}
	product, e := prop(d.ID, "product")
	if e != nil {
		return e
	}
	if vendor.Data+":"+product.Data+":"+name != d.Fingerprint {
		return errors.New("touchpad identity changed")
	}
	if v.Kind == "mode" {
		k = v.Data
		v = boolean(true)
	}
	_, e = bus("set-property", kwinService, d.ID, kwinIface, k, v.Kind, v.Data)
	return e
}
func (b *linuxBackend) settings() error {
	for _, cmd := range []string{"kcmshell6", "kcmshell5"} {
		if path, e := exec.LookPath(cmd); e == nil {
			return exec.Command(path, "kcm_touchpad").Start()
		}
	}
	return fmt.Errorf("KDE 設定模組未找到")
}
func (b *linuxBackend) startDrag(Profile) error {
	return errors.New("Linux：請啟用 KDE 原生三指拖曳；若無此選項，可參考套件內 Linux-native-drag.md。此版本不會自動注入 KWin。")
}
func (b *linuxBackend) stopDrag() error { return nil }
func (b *linuxBackend) dragStatus() string {
	return "原生合成器管理；三指拖曳需要相容後端"
}
func openURL(url string) error { return exec.Command("xdg-open", url).Start() }
