package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const ptpKey = `HKCU\SOFTWARE\Microsoft\Windows\CurrentVersion\PrecisionTouchPad`

type windowsBackend struct {
	mu     sync.Mutex
	engine *winEngine
	last   string
}

func newBackend() Backend { return &windowsBackend{last: "已停用；需手動啟用實驗性拖曳"} }
func reg(args ...string) (string, error) {
	root := os.Getenv("SystemRoot")
	if root == "" {
		return "", errors.New("SystemRoot missing")
	}
	return run(filepath.Join(root, "System32", "reg.exe"), args...)
}
func regValues() (map[string]Value, error) {
	s, e := reg("query", ptpKey)
	if e != nil {
		return nil, e
	}
	m := map[string]Value{}
	for _, l := range strings.Split(s, "\n") {
		f := strings.Fields(l)
		if len(f) == 3 && f[1] == "REG_DWORD" {
			n, e := strconv.ParseUint(f[2], 0, 32)
			if e == nil {
				m[f[0]] = Value{Kind: "DWORD", Data: strconv.FormatUint(n, 10)}
			}
		} else if len(f) >= 2 && strings.HasPrefix(f[1], "REG_") {
			m[f[0]] = Value{Kind: f[1]}
		}
	}
	return m, nil
}
func (b *windowsBackend) devices() ([]Device, error) {
	count, e := ptpCount()
	if e != nil {
		return nil, e
	}
	if count == 0 {
		return nil, errors.New("未偵測到 Windows Precision Touchpad（HID 0D:05）")
	}
	if _, e = regValues(); e != nil {
		return nil, e
	}
	return []Device{{"ptp-user", fmt.Sprintf("Windows Precision Touchpad（%d 個 HID 裝置）", count), "ptp-hkcu", true}}, nil
}

func (b *windowsBackend) plan(d Device, p Profile) ([]Change, []string, error) {
	m, e := regValues()
	if e != nil {
		return nil, nil, e
	}
	s := winSpecs(p)
	cs := []Change{}
	for _, k := range winOrder {
		v, ok := m[k]
		if !ok {
			v = Value{Kind: "DWORD", Missing: true}
		} else if v.Kind != "DWORD" {
			return nil, nil, fmt.Errorf("unexpected registry type: %s", k)
		}
		if !equal(v, s[k]) {
			cs = append(cs, Change{k, v, s[k]})
		}
	}
	return cs, []string{"PTP 登錄值讀回不代表手勢已生效；Windows 可能須登出再登入。", "四指手勢請由 Windows 進階觸控板設定配置；未改動其原生動畫。", "滾動速度倍率、加速度曲線由系統／應用程式管理，本版本不套用。"}, nil
}
func allowedWin(k string, v Value) bool {
	if v.Kind != "DWORD" {
		return false
	}
	if v.Missing {
		for _, n := range winOrder {
			if k == n {
				return true
			}
		}
		return false
	}
	n, e := strconv.Atoi(v.Data)
	if e != nil {
		return false
	}
	switch k {
	case "CursorSpeed":
		return n >= 1 && n <= 20
	case "AAPThreshold":
		return n >= 0 && n <= 4
	case "ScrollDirection", "TapsEnabled", "TwoFingerTapEnabled", "PanEnabled", "ZoomEnabled", "TapAndDrag":
		return n == 0 || n == 1
	}
	return false
}
func (b *windowsBackend) read(d Device, k string) (Value, error) {
	m, e := regValues()
	if e != nil {
		return Value{}, e
	}
	v, ok := m[k]
	if !ok {
		return Value{Kind: "DWORD", Missing: true}, nil
	}
	return v, nil
}
func (b *windowsBackend) write(d Device, k string, v Value) error {
	if d.ID != "ptp-user" || !allowedWin(k, v) {
		return errors.New("invalid registry setting")
	}
	if v.Missing {
		m, e := regValues()
		if e != nil {
			return e
		}
		if _, ok := m[k]; !ok {
			return nil
		}
		_, e = reg("delete", ptpKey, "/v", k, "/f")
		return e
	}
	_, e := reg("add", ptpKey, "/v", k, "/t", "REG_DWORD", "/d", v.Data, "/f")
	return e
}
func (b *windowsBackend) settings() error { return shellOpen("ms-settings:devices-touchpad") }
func (b *windowsBackend) startDrag(p Profile) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.engine != nil {
		return errors.New("drag engine already started; stop it before changing parameters")
	}
	if !p.Drag {
		return errors.New("請先勾選實驗性拖曳並確認已在 Windows 關閉三指手勢與雙擊拖曳")
	}
	m, e := regValues()
	if e != nil {
		return e
	}
	for _, k := range []string{"ThreeFingerSlideEnabled", "ThreeFingerTapEnabled", "TapAndDrag"} {
		if v, ok := m[k]; !ok || v.Kind != "DWORD" || v.Data != "0" {
			return fmt.Errorf("請在 Windows 設定關閉 %s 後再試（避免與原生手勢衝突）", k)
		}
	}
	n, e := ptpCount()
	if e != nil || n != 1 {
		return errors.New("實驗後端需要恰好一個 PTP HID 裝置")
	}
	engine, e := startWinEngine(p)
	if e != nil {
		return e
	}
	b.engine = engine
	b.last = "運作中（實驗性）；以四指或逾時取消"
	return nil
}
func (b *windowsBackend) stopDrag() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.engine == nil {
		return nil
	}
	e := b.engine.stop()
	if e != nil {
		return e
	}
	b.engine = nil
	b.last = "已停止"
	return nil
}
func (b *windowsBackend) dragStatus() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.engine != nil {
		select {
		case <-b.engine.done:
			if b.engine.held {
				return "引擎已退出，但合成滑鼠按鍵釋放未確認；請重試停止"
			}
			return "引擎已退出，請先按停止"
		default:
		}
	}
	return b.last
}
func shellOpen(target string) error {
	p := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	return exec.Command(p, target).Start()
}
func openURL(url string) error { return shellOpen(url) }
