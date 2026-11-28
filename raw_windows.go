// Windows precision touchpad adapter. Raw Input / HID API design follows the
// MIT-licensed ThreeFingerDragOnWindows project and the documented Windows HID APIs; this Go
// implementation is deliberately limited to complete, parallel contact reports.
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	u32              = syscall.NewLazyDLL("user32.dll")
	hid              = syscall.NewLazyDLL("hid.dll")
	k32              = syscall.NewLazyDLL("kernel32.dll")
	getList          = u32.NewProc("GetRawInputDeviceList")
	getInfo          = u32.NewProc("GetRawInputDeviceInfoW")
	getRaw           = u32.NewProc("GetRawInputData")
	regRaw           = u32.NewProc("RegisterRawInputDevices")
	getCaps          = hid.NewProc("HidP_GetCaps")
	getValueCaps     = hid.NewProc("HidP_GetValueCaps")
	getValue         = hid.NewProc("HidP_GetUsageValue")
	getUsages        = hid.NewProc("HidP_GetUsages")
	sendInput        = u32.NewProc("SendInput")
	getAsync         = u32.NewProc("GetAsyncKeyState")
	registerClass    = u32.NewProc("RegisterClassExW")
	unregisterClass  = u32.NewProc("UnregisterClassW")
	createWindow     = u32.NewProc("CreateWindowExW")
	destroyWindow    = u32.NewProc("DestroyWindow")
	defWindow        = u32.NewProc("DefWindowProcW")
	postQuit         = u32.NewProc("PostQuitMessage")
	postMessage      = u32.NewProc("PostMessageW")
	getMessage       = u32.NewProc("GetMessageW")
	translateMessage = u32.NewProc("TranslateMessage")
	dispatchMessage  = u32.NewProc("DispatchMessageW")
	setTimer         = u32.NewProc("SetTimer")
	killTimer        = u32.NewProc("KillTimer")
	moduleHandle     = k32.NewProc("GetModuleHandleW")
)

const hidSuccess = 0x00110000
const failUint = 0xffffffff

func ptr(b []byte) unsafe.Pointer {
	if len(b) == 0 {
		return nil
	}
	return unsafe.Pointer(&b[0])
}
func le16(b []byte) uint16 { return binary.LittleEndian.Uint16(b) }
func le32(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }
func le64(b []byte) uint64 { return binary.LittleEndian.Uint64(b) }
func ptpDevices() ([]uintptr, error) {
	var n uint32
	r, _, _ := getList.Call(0, uintptr(unsafe.Pointer(&n)), 16)
	if uint32(r) == failUint || n > 4096 {
		return nil, errors.New("GetRawInputDeviceList failed")
	}
	if n == 0 {
		return nil, nil
	}
	buf := make([]byte, int(n)*16)
	r, _, _ = getList.Call(uintptr(ptr(buf)), uintptr(unsafe.Pointer(&n)), 16)
	if uint32(r) == failUint || r > uintptr(len(buf)/16) {
		return nil, errors.New("raw device list changed; retry")
	}
	var devices []uintptr
	for i := 0; i < int(r); i++ {
		b := buf[i*16:]
		if le32(b[8:]) != 2 {
			continue
		}
		h := uintptr(le64(b))
		info := make([]byte, 32)
		binary.LittleEndian.PutUint32(info, 32)
		size := uint32(len(info))
		v, _, _ := getInfo.Call(h, 0x2000000b, uintptr(ptr(info)), uintptr(unsafe.Pointer(&size)))
		if uint32(v) == failUint || size < 24 {
			continue
		}
		if le32(info[4:]) == 2 && le16(info[20:]) == 0xd && le16(info[22:]) == 5 {
			devices = append(devices, h)
		}
	}
	return devices, nil
}
func ptpCount() (int, error) { d, e := ptpDevices(); return len(d), e }

type hidDecoder struct {
	prep   []byte
	values []valueCap
	handle uintptr
}

func newDecoder(h uintptr) (*hidDecoder, error) {
	var size uint32
	r, _, _ := getInfo.Call(h, 0x20000005, 0, uintptr(unsafe.Pointer(&size)))
	if uint32(r) == failUint || size == 0 || size > 1<<20 {
		return nil, errors.New("invalid HID preparsed data")
	}
	d := &hidDecoder{prep: make([]byte, size), handle: h}
	r, _, _ = getInfo.Call(h, 0x20000005, uintptr(ptr(d.prep)), uintptr(unsafe.Pointer(&size)))
	if uint32(r) == failUint {
		return nil, errors.New("cannot read HID descriptor")
	}
	caps := make([]byte, 64)
	r, _, _ = getCaps.Call(uintptr(ptr(d.prep)), uintptr(ptr(caps)))
	if uint32(r) != hidSuccess || le16(caps) != 5 || le16(caps[2:]) != 0xd {
		return nil, errors.New("not a precision touchpad descriptor")
	}
	n := le16(caps[48:])
	if n == 0 || n > 1024 {
		return nil, errors.New("invalid HID caps count")
	}
	arr := make([]byte, int(n)*72)
	r, _, _ = getValueCaps.Call(0, uintptr(ptr(arr)), uintptr(unsafe.Pointer(&n)), uintptr(ptr(d.prep)))
	if uint32(r) != hidSuccess || int(n) > len(arr)/72 {
		return nil, errors.New("HidP_GetValueCaps failed")
	}
	for i := 0; i < int(n); i++ {
		v := arr[i*72:]
		pg, link := le16(v), le16(v[6:])
		min, max := le16(v[56:]), le16(v[56:])
		if v[12] != 0 {
			max = le16(v[58:])
		}
		if max < min || max-min > 64 {
			continue
		}
		for us := uint32(min); us <= uint32(max); us++ {
			if (pg == 1 && (us == 0x30 || us == 0x31)) || (pg == 0xd && (us == 0x51 || us == 0x54)) {
				d.values = append(d.values, valueCap{pg, link, uint16(us), v[2], int32(le32(v[40:])), int32(le32(v[44:]))})
			}
		}
	}
	if !parallelDescriptorCandidate(d.values) {
		return nil, errors.New("descriptor cannot demonstrate three complete contacts in one report; hybrid/unknown mode not supported")
	}
	return d, nil
}
func (d *hidDecoder) value(c valueCap, report []byte) (int32, bool) {
	var v uint32
	r, _, _ := getValue.Call(0, uintptr(c.page), uintptr(c.link), uintptr(c.usage), uintptr(unsafe.Pointer(&v)), uintptr(ptr(d.prep)), uintptr(ptr(report)), uintptr(len(report)))
	return int32(v), uint32(r) == hidSuccess
}
func (d *hidDecoder) buttons(link uint16, report []byte) (bool, bool) {
	var arr [64]uint16
	n := uint32(len(arr))
	r, _, _ := getUsages.Call(0, 0xd, uintptr(link), uintptr(unsafe.Pointer(&arr[0])), uintptr(unsafe.Pointer(&n)), uintptr(ptr(d.prep)), uintptr(ptr(report)), uintptr(len(report)))
	if uint32(r) != hidSuccess || n > uint32(len(arr)) {
		return false, false
	}
	tip, confidence := false, false
	for _, u := range arr[:n] {
		if u == 0x42 {
			tip = true
		}
		if u == 0x47 {
			confidence = true
		}
	}
	return tip, confidence
}

type contact struct {
	id             int32
	x, y           float64
	idOK, xOK, yOK bool
}

func (d *hidDecoder) decode(report []byte) (int, float64, float64, bool) {
	if len(report) == 0 {
		return 0, 0, 0, false
	}
	count := -1
	cs := map[uint16]contact{}
	for _, c := range d.values {
		if c.report != 0 && report[0] != c.report {
			continue
		}
		v, ok := d.value(c, report)
		if !ok {
			continue
		}
		if c.page == 0xd && c.usage == 0x54 && c.link == 0 {
			count = int(v)
			continue
		}
		if c.link == 0 {
			continue
		}
		q := cs[c.link]
		switch {
		case c.page == 0xd && c.usage == 0x51:
			q.id = v
			q.idOK = true
		case c.page == 1 && c.usage == 0x30 && c.max > c.min:
			if v >= c.min && v <= c.max {
				q.x = 1000 * float64(int64(v)-int64(c.min)) / float64(int64(c.max)-int64(c.min))
				q.xOK = true
			}
		case c.page == 1 && c.usage == 0x31 && c.max > c.min:
			if v >= c.min && v <= c.max {
				q.y = 1000 * float64(int64(v)-int64(c.min)) / float64(int64(c.max)-int64(c.min))
				q.yOK = true
			}
		}
		cs[c.link] = q
	}
	// Never synthesize a click from an incomplete/serial or low-confidence frame.
	if count == 0 {
		return 0, 0, 0, true
	}
	if count < 0 || count > 10 {
		return 0, 0, 0, false
	}
	if count >= 4 {
		return count, 0, 0, true
	}
	ids := map[int32]bool{}
	var x, y float64
	for l, c := range cs {
		tip, conf := d.buttons(l, report)
		if !tip {
			continue
		}
		if !conf || !c.idOK || !c.xOK || !c.yOK || ids[c.id] {
			return 0, 0, 0, false
		}
		ids[c.id] = true
		x += c.x
		y += c.y
	}
	if len(ids) != count {
		return 0, 0, 0, false
	}
	return count, x / float64(count), y / float64(count), true
}

type winEngine struct {
	done      chan struct{}
	hwnd      atomic.Uintptr
	cancelled atomic.Bool
	ready     chan error
	profile   Profile
	decoder   *hidDecoder
	drag      dragState
	held      bool
	fx, fy    float64
}
type wndClass struct {
	size, style                                               uint32
	proc                                                      uintptr
	clsExtra, winExtra                                        int32
	instance, icon, cursor, background, menu, name, smallIcon uintptr
}

func startWinEngine(p Profile) (*winEngine, error) {
	ds, e := ptpDevices()
	if e != nil || len(ds) != 1 {
		return nil, errors.New("exactly one PTP required")
	}
	d, e := newDecoder(ds[0])
	if e != nil {
		return nil, e
	}
	w := &winEngine{done: make(chan struct{}), ready: make(chan error, 1), profile: p, decoder: d}
	go w.loop()
	select {
	case e := <-w.ready:
		if e != nil {
			return nil, e
		}
		return w, nil
	case <-time.After(5 * time.Second):
		w.cancelled.Store(true)
		if h := w.hwnd.Load(); h != 0 {
			postMessage.Call(h, 0x10, 0, 0)
		}
		return nil, errors.New("engine startup timeout")
	}
}
func (w *winEngine) stop() error {
	w.cancelled.Store(true)
	select {
	case <-w.done:
		// The input thread has exited; the backend lock serializes any retry.
		return w.release()
	default:
	}
	h := w.hwnd.Load()
	if h != 0 {
		r, _, _ := postMessage.Call(h, 0x10, 0, 0)
		if r == 0 {
			select {
			case <-w.done:
				return w.release()
			default:
			}
			return errors.New("unable to stop input window")
		}
	}
	select {
	case <-w.done:
		return w.release()
	case <-time.After(3 * time.Second):
		return errors.New("engine stop timed out; release not confirmed")
	}
}
func mouse(flags uint32, dx, dy int32) bool {
	b := make([]byte, 40)
	binary.LittleEndian.PutUint32(b[8:], uint32(dx))
	binary.LittleEndian.PutUint32(b[12:], uint32(dy))
	binary.LittleEndian.PutUint32(b[20:], flags)
	r, _, _ := sendInput.Call(1, uintptr(ptr(b)), 40)
	return r == 1
}
func (w *winEngine) release() error {
	w.fx = 0
	w.fy = 0
	return releaseOwnedButton(&w.held, func() bool { return mouse(4, 0, 0) })
}
func (w *winEngine) apply(a action) {
	if a.Up {
		w.release()
	}
	if a.Down {
		if w.held {
			w.drag.cancel()
			w.release()
			return
		}
		v, _, _ := getAsync.Call(1)
		if v&0x8000 != 0 || !mouse(2, 0, 0) {
			w.drag.cancel()
			return
		}
		w.held = true
	}
	if w.held && (a.DX != 0 || a.DY != 0) {
		w.fx += a.DX
		w.fy += a.DY
		dx, dy := int32(math.Trunc(w.fx)), int32(math.Trunc(w.fy))
		if dx != 0 || dy != 0 {
			if !mouse(1, dx, dy) {
				w.drag.cancel()
				w.release()
				return
			}
			w.fx -= float64(dx)
			w.fy -= float64(dy)
		}
	}
}
func (w *winEngine) input(h uintptr) {
	var size uint32
	r, _, _ := getRaw.Call(h, 0x10000003, 0, uintptr(unsafe.Pointer(&size)), 24)
	if uint32(r) == failUint || size < 32 || size > 1<<20 {
		w.apply(w.drag.cancel())
		return
	}
	b := make([]byte, size)
	r, _, _ = getRaw.Call(h, 0x10000003, uintptr(ptr(b)), uintptr(unsafe.Pointer(&size)), 24)
	if uint32(r) == failUint || r < 32 || r > uintptr(len(b)) {
		w.apply(w.drag.cancel())
		return
	}
	if le32(b) != 2 || uintptr(le64(b[8:])) != w.decoder.handle {
		return
	}
	rs, n := uint64(le32(b[24:])), uint64(le32(b[28:]))
	if rs == 0 || n == 0 || rs*n > uint64(r)-32 {
		w.apply(w.drag.cancel())
		return
	}
	for i := uint64(0); i < n; i++ {
		report := b[32+i*rs : 32+(i+1)*rs]
		count, x, y, ok := w.decoder.decode(report)
		if !ok {
			w.apply(w.drag.cancel())
			continue
		}
		w.apply(w.drag.frame(time.Now(), count, x, y, w.profile))
	}
}
func (w *winEngine) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(w.done)
	defer func() {
		w.apply(w.drag.cancel())
		for i := 0; i < 4 && w.held; i++ {
			w.release()
			time.Sleep(10 * time.Millisecond)
		}
	}()
	inst, _, _ := moduleHandle.Call(0)
	name, _ := syscall.UTF16PtrFromString(fmt.Sprintf("PrecisionPad_%d", time.Now().UnixNano()))
	cb := syscall.NewCallback(func(h, m, wp, lp uintptr) uintptr {
		switch m {
		case 0xff:
			if !w.cancelled.Load() {
				w.input(lp)
			}
		case 0xfe:
			w.apply(w.drag.cancel())
		case 0x113:
			if w.cancelled.Load() {
				postMessage.Call(h, 0x10, 0, 0)
				return 0
			}
			w.apply(w.drag.tick(time.Now(), w.profile))
			if !w.drag.active && w.held {
				w.release()
			}
			return 0
		case 0x10:
			killTimer.Call(h, 1)
			w.apply(w.drag.cancel())
			destroyWindow.Call(h)
			return 0
		case 2:
			postQuit.Call(0)
			return 0
		}
		r, _, _ := defWindow.Call(h, m, wp, lp)
		return r
	})
	c := wndClass{size: uint32(unsafe.Sizeof(wndClass{})), proc: cb, instance: inst, name: uintptr(unsafe.Pointer(name))}
	r, _, _ := registerClass.Call(uintptr(unsafe.Pointer(&c)))
	if r == 0 {
		w.ready <- errors.New("RegisterClassExW failed")
		return
	}
	defer unregisterClass.Call(uintptr(unsafe.Pointer(name)), inst)
	h, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0, ^uintptr(2), 0, inst, 0)
	if h == 0 {
		w.ready <- errors.New("CreateWindowExW failed")
		return
	}
	w.hwnd.Store(h)
	defer w.hwnd.Store(0)
	defer destroyWindow.Call(h)
	raw := make([]byte, 16)
	binary.LittleEndian.PutUint16(raw, 0xd)
	binary.LittleEndian.PutUint16(raw[2:], 5)
	binary.LittleEndian.PutUint32(raw[4:], 0x2100)
	binary.LittleEndian.PutUint64(raw[8:], uint64(h))
	r, _, _ = regRaw.Call(uintptr(ptr(raw)), 1, 16)
	if r == 0 {
		w.ready <- errors.New("RegisterRawInputDevices failed")
		return
	}
	defer func() {
		binary.LittleEndian.PutUint32(raw[4:], 1)
		binary.LittleEndian.PutUint64(raw[8:], 0)
		regRaw.Call(uintptr(ptr(raw)), 1, 16)
	}()
	r, _, _ = setTimer.Call(h, 1, 25, 0)
	if r == 0 {
		w.ready <- errors.New("SetTimer failed")
		return
	}
	if w.cancelled.Load() {
		w.ready <- errors.New("engine cancelled")
		return
	}
	w.ready <- nil
	msg := make([]byte, 48)
	for {
		r, _, _ = getMessage.Call(uintptr(ptr(msg)), 0, 0, 0)
		if r == 0 || uint32(r) == failUint {
			break
		}
		translateMessage.Call(uintptr(ptr(msg)))
		dispatchMessage.Call(uintptr(ptr(msg)))
	}
	runtime.KeepAlive(name)
}
