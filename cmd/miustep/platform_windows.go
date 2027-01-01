package main

import (
	"miustep/internal/animation"
	"miustep/internal/audio"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var queryImage = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW")

func foreground(wantName, wantFull bool) (name string, full bool) {
	h := win("GetForegroundWindow")
	if h == 0 || h == win("GetDesktopWindow") || h == win("GetShellWindow") {
		return
	}
	if wantFull {
		var bounds rect
		var m info
		m.size = uint32(unsafe.Sizeof(m))
		mon := win("MonitorFromWindow", h, 2)
		if win("GetWindowRect", h, uintptr(unsafe.Pointer(&bounds))) != 0 && win("GetMonitorInfoW", mon, uintptr(unsafe.Pointer(&m))) != 0 {
			full = bounds.l <= m.monitor.l && bounds.t <= m.monitor.t && bounds.r >= m.monitor.r && bounds.b >= m.monitor.b
		}
	}
	if wantName {
		var pid uint32
		win("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&pid)))
		if proc, err := syscall.OpenProcess(0x1000, false, pid); err == nil {
			defer syscall.CloseHandle(proc)
			var buf [1024]uint16
			n := uint32(len(buf))
			if ok, _, _ := queryImage.Call(uintptr(proc), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); ok != 0 {
				name = filepath.Base(syscall.UTF16ToString(buf[:n]))
			}
		}
	}
	return
}

var powerStatus = syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemPowerStatus")

func onBattery() bool {
	var status [12]byte
	ok, _, _ := powerStatus.Call(uintptr(unsafe.Pointer(&status[0])))
	return ok != 0 && status[0] == 0
}

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")

// Win32 dispatch and window callbacks run exclusively on the locked UI thread.
var procedures = make(map[string]*syscall.LazyProc)

func procedure(name string) *syscall.LazyProc {
	if p := procedures[name]; p != nil {
		return p
	}
	p := user.NewProc(name)
	procedures[name] = p
	return p
}

//go:uintptrescapes
func win(name string, args ...uintptr) uintptr { v, _, _ := procedure(name).Call(args...); return v }

type rect struct{ l, t, r, b int32 }
type message struct {
	wnd   uintptr
	id    uint32
	w, l  uintptr
	time  uint32
	p     point
	extra uint32
}
type wmclass struct {
	style                                  uint32
	proc                                   uintptr
	extra1, extra2                         int32
	instance, icon, cursor, bg, menu, name uintptr
}
type notify struct {
	cb                  uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	// NOTIFYICONDATAW must report its complete native size to Shell32.
	state, stateMask uint32
	info             [256]uint16
	version          uint32
	title            [64]uint16
	infoFlags        uint32
	guid             [16]byte
	balloonIcon      uintptr
}
type info struct {
	size          uint32
	monitor, work rect
	flags         uint32
}
type rawDevice struct {
	page, usage uint16
	flags       uint32
	target      uintptr
}
type rawMouse struct {
	typ, size                 uint32
	dev, w                    uintptr
	flags, pad, buttons, data uint16
	raw                       uint32
	x, y                      int32
	extra                     uint32
}

func wide(s string) *uint16 { v, _ := syscall.UTF16PtrFromString(s); return v }
func cursorGuard()          {}

// Early Windows 10 builds only provide the system-wide scale. Resolve
// optional functions once, not on each frame of an older desktop.
func windowScale(hwnd, dc uintptr) func() float64 {
	dpi := procedure("GetDpiForWindow")
	if dpi.Find() == nil {
		return func() float64 {
			value, _, _ := dpi.Call(hwnd)
			return max(1, float64(value)/96)
		}
	}
	const logPixelsX = 88
	value, _, _ := gdi.NewProc("GetDeviceCaps").Call(dc, logPixelsX)
	scale := max(1, float64(value)/96)
	return func() float64 { return scale }
}

func run() {
	// A click-through layered popup and an independent tray menu.
	var aware uintptr
	if p := user.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		aware, _, _ = p.Call(^uintptr(3)) // Per-monitor V2 on recent Windows
		if aware == 0 {
			aware, _, _ = p.Call(^uintptr(2)) // Per-monitor V1
		}
	}
	if aware == 0 {
		win("SetProcessDPIAware")
	}
	var quit bool
	key := ""
	start := time.Now()
	var events pointerEvents
	// WM_INPUT may arrive much faster than the display clock.
	var event rawMouse
	var batch [768]uint64
	var count uint32
	var icon notify
	trayProc := shell.NewProc("Shell_NotifyIconW")
	taskbarCreated := uint32(win("RegisterWindowMessageW", uintptr(unsafe.Pointer(wide("TaskbarCreated")))))
	const tray = 0x8001
	proc := syscall.NewCallback(func(h uintptr, msg uint32, w, l uintptr) uintptr {
		// Explorer recreates the notification area on restart. Re-add the
		// same icon and callback so settings, pause and quit remain reachable.
		if taskbarCreated != 0 && msg == taskbarCreated && icon.hwnd != 0 {
			trayProc.Call(0, uintptr(unsafe.Pointer(&icon)))
			return 0
		}
		switch msg {
		case 0x8002:
			showSettings()
			return 0
		case 0x312:
			pause(!paused.Load())
			return 0
		case 0x00ff: // WM_INPUT, mouse only
			if hidden() {
				break // DefWindowProc still owns cleanup.
			}
			count = uint32(unsafe.Sizeof(event))
			if win("GetRawInputData", l, 0x10000003, uintptr(unsafe.Pointer(&event)), uintptr(unsafe.Pointer(&count)), unsafe.Offsetof(event.flags)) == uintptr(count) && event.typ == 0 {
				events.raw(event.buttons, event.data)
				// The current message has already been removed. Drain at most one
				// more buffer before returning to hotkeys and the frame deadline.
				// WOW64 keeps the original GetRawInputData path.
				if unsafe.Sizeof(uintptr(0)) == 8 && win("GetQueueStatus", 0x400)>>16&0x400 != 0 {
					count = uint32(unsafe.Sizeof(batch))
					n := win("GetRawInputBuffer", uintptr(unsafe.Pointer(&batch[0])), uintptr(unsafe.Pointer(&count)), unsafe.Offsetof(event.flags))
					if n > 0 && n <= unsafe.Sizeof(batch)/24 {
						events.batch64(unsafe.Slice((*byte)(unsafe.Pointer(&batch[0])), unsafe.Sizeof(batch)), int(n))
					}
				}
			}
		case 0x10, 0x2:
			quit = true
			return 0
		case tray:
			if l == 0x205 || l == 0x202 {
				var pt point
				win("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
				menu := win("CreatePopupMenu")
				label := "Pause"
				if paused.Load() {
					label = "Resume"
				}
				items := []string{label, "Settings...", "Mute", "Japanese Bobtail", "Shiba Inu", "Rabbit", "Domestic Shorthair", "Golden Retriever", "Storm", "Hide for 15 minutes", "Quit MiuStep"}
				if preferences.Load().Language == "vi" {
					items = []string{"Ẩn / hiện thú cưng", "Thiết lập…", "Tắt âm thanh", "Japanese Bobtail", "Shiba Inu", "Thỏ tai dài", "Mèo lông ngắn", "Golden Retriever", "Storm", "Ẩn trong 15 phút", "Thoát MiuStep"}
				}
				for i, s := range items {
					flag := uintptr(0)
					if i == 3+preferences.Load().Index() {
						flag = 8
					}
					win("AppendMenuW", menu, flag, uintptr(i+1), uintptr(unsafe.Pointer(wide(s))))
				}
				win("SetForegroundWindow", h)
				action := win("TrackPopupMenu", menu, 0x102, uintptr(pt.X), uintptr(pt.Y), 0, h, 0)
				win("DestroyMenu", menu)
				switch action {
				case 1:
					pause(!paused.Load())
				case 2:
					showSettings()
				case 3:
					change(func(s *Settings) { s.Sound = false })
					audio.Silence()
				case 4, 5, 6, 7, 8, 9:
					change(func(s *Settings) { s.Choose(int(action) - 4) })
				case 10:
					pauseFor(true, 15*time.Minute)
				case 11:
					quit = true
				}
			}
			return 0
		}
		return win("DefWindowProcW", h, uintptr(msg), w, l)
	})
	mod, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	name := wide("MiuStep")
	class := wmclass{proc: proc, instance: mod, name: uintptr(unsafe.Pointer(name))}
	if win("RegisterClassW", uintptr(unsafe.Pointer(&class))) == 0 {
		return
	}
	hwnd := win("CreateWindowExW", 0x080800a8, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)), 0x80000000, 0, 0, 1, 1, 0, 0, mod, 0)
	if hwnd == 0 {
		return
	}
	defer win("DestroyWindow", hwnd)
	icon = notify{cb: uint32(unsafe.Sizeof(icon)), hwnd: hwnd, id: 1, flags: 7, callback: tray, icon: win("LoadIconW", 0, 32512)}
	text, _ := syscall.UTF16FromString("MiuStep")
	copy(icon.tip[:], text)
	if ok, _, _ := trayProc.Call(0, uintptr(unsafe.Pointer(&icon))); ok == 0 {
		return
	}
	defer trayProc.Call(2, uintptr(unsafe.Pointer(&icon)))
	device := rawDevice{1, 2, 0x100, hwnd}
	win("RegisterRawInputDevices", uintptr(unsafe.Pointer(&device)), 1, unsafe.Sizeof(device))
	stopObserver, _ := observeTouchpad(&events)
	defer stopObserver()
	dc, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return
	}
	defer gdi.NewProc("DeleteDC").Call(dc)
	scaleForFrame := windowScale(hwnd, dc)
	var bits unsafe.Pointer
	var dib, old uintptr
	var prev int
	release := func() {
		if dib != 0 {
			gdi.NewProc("SelectObject").Call(dc, old)
			gdi.NewProc("DeleteObject").Call(dib)
			dib = 0
		}
	}
	defer release()
	var e engine
	var msg message
	// Syscall pointer arguments escape to the heap. These synchronous calls
	// only need one set of scratch values for the lifetime of the UI thread.
	var pt, dest, sz, src point
	var pixel rect
	var mi info
	blend := uint32(0x01ff0000)
	ticker := time.NewTicker(desktopTick)
	defer ticker.Stop()
	win("ShowWindow", hwnd, 8)
	shown := true
	defer win("UnregisterHotKey", hwnd, 1)
	for !quit && !quitting.Load() {
		prefs := preferences.Load()
		if key != prefs.Shortcut {
			win("UnregisterHotKey", hwnd, 1)
			key = prefs.Shortcut
			hotkeyOK.Store(win("RegisterHotKey", hwnd, 1, 0x4003, uintptr(key[0])) != 0)
		}
		*size = prefs.Size
		*coatID = prefs.Coat
		<-ticker.C
		for win("PeekMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1) != 0 {
			win("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
		}
		e.rules.check(prefs)
		if shown == hidden() {
			shown = !shown
			e.invalidate()
			if shown {
				ticker.Reset(desktopTick)
				win("ShowWindow", hwnd, 8)
			} else {
				ticker.Reset(hiddenTick)
				win("ShowWindow", hwnd, 0)
			}
		}
		if hidden() {
			events.take(point{})
			if *stop > 0 && time.Since(start) >= *stop {
				e.timing.report(e.frames)
				break
			}
			continue
		}
		if win("GetCursorPos", uintptr(unsafe.Pointer(&pt))) == 0 {
			events.take(point{})
			continue
		}
		var taps int
		var scroll float64
		pt, taps, scroll = events.take(pt)
		// Pass a rectangle by pointer so negative coordinates work on x86 too.
		pixel = rect{pt.X, pt.Y, pt.X + 1, pt.Y + 1}
		mon := win("MonitorFromRect", uintptr(unsafe.Pointer(&pixel)), 2)
		mi.size = uint32(unsafe.Sizeof(mi))
		if win("GetMonitorInfoW", mon, uintptr(unsafe.Pointer(&mi))) == 0 {
			continue
		}
		scale := scaleForFrame()
		n := int(float64(*size) * scale)
		for i, key := range []uintptr{1, 2, 4} {
			if win("GetAsyncKeyState", key)&0x8000 != 0 {
				taps |= 1 << i
			}
		}
		r := mi.monitor
		data, end := e.frame(animation.Sample(float64(pt.X), float64(pt.Y), taps, scroll, float64(r.l), float64(r.t), float64(r.r), float64(r.b), scale), n, float64(n), *coatID)
		if end {
			break
		}
		if data == nil {
			continue
		}
		if prev != n {
			release()
			header := [11]int32{40, int32(n), -int32(n), 32<<16 | 1}
			dib, _, _ = gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
			if dib == 0 {
				return
			}
			old, _, _ = gdi.NewProc("SelectObject").Call(dc, dib)
			prev = n
		}
		dest = point{int32(e.x) - int32(n/2), int32(e.y) - int32(n/2)}
		// With no new pixels the compositor can keep its previous bitmap.
		// Fall back to a full update if the position-only call fails.
		if e.moveOnly && win("UpdateLayeredWindow", hwnd, 0, uintptr(unsafe.Pointer(&dest)), 0, 0, 0, 0, 0, 0) != 0 {
			e.submitted()
			continue
		}
		copy(unsafe.Slice((*byte)(bits), len(data)), data)
		sz = point{int32(n), int32(n)}
		if win("UpdateLayeredWindow", hwnd, 0, uintptr(unsafe.Pointer(&dest)), uintptr(unsafe.Pointer(&sz)), dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2) == 0 {
			e.invalidate()
		} else {
			e.submitted()
		}
	}
}

func instance() (func(), bool) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	h, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\MiuStepDesktop"))))
	if err == syscall.Errno(183) {
		name := wide("MiuStep")
		if target := win("FindWindowW", uintptr(unsafe.Pointer(name)), 0); target != 0 && !*loginRun {
			win("PostMessageW", target, 0x8002, 0, 0)
		}
		return nil, false
	}
	return func() { kernel.NewProc("CloseHandle").Call(h) }, true
}
