package main

/*
#cgo LDFLAGS: -lX11 -lXext -lXrender -lXfixes -lXi
#include "overlay_x11.h"
*/
import "C"
import (
	"fmt"
	"miustep/internal/animation"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

func foreground(name, full bool) (string, bool) {
	var b [512]C.char
	var dest *C.char
	if name {
		dest = &b[0]
	}
	var check C.int
	if full {
		check = 1
	}
	active := C.active_app(dest, C.int(len(b)), check)
	return C.GoString(&b[0]), active != 0
}
func onBattery() bool {
	return discharging("/sys/class/power_supply")
}

// Peripherals can discharge while the computer is plugged in.
func discharging(root string) bool {
	names, _ := filepath.Glob(filepath.Join(root, "*", "status"))
	for _, name := range names {
		b, err := os.ReadFile(name)
		if err == nil && strings.TrimSpace(string(b)) == "Discharging" {
			dir := filepath.Dir(name)
			kind, _ := os.ReadFile(filepath.Join(dir, "type"))
			scope, _ := os.ReadFile(filepath.Join(dir, "scope"))
			if strings.TrimSpace(string(kind)) == "Battery" && strings.TrimSpace(string(scope)) != "Device" {
				return true
			}
		}
	}
	return false
}
func hidePointer() bool { return C.hide_pointer() != 0 }
func restorePointer()   { C.restore_pointer() }
func unsupported(reason string) {
	fmt.Fprintln(os.Stderr, reason)
	if !*loginRun && !*headless && *stop == 0 {
		_ = exec.Command("notify-send", "MiuStep", reason).Run()
	}
	os.Exit(1)
}
func run() {
	if os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != "" {
		unsupported(localized("MiuStep does not support Wayland yet. Sign in to an X11 session.", "Wayland chưa hỗ trợ theo dõi chuột toàn màn hình. Hãy dùng phiên X11."))
	}
	if C.pet_open(C.int(*size)) == 0 {
		unsupported(localized("MiuStep needs X11 with a compositor, ARGB and Shape input.", "MiuStep cần X11 với compositor, ARGB và Shape input."))
	}
	defer C.pet_close()
	if !*loginRun && !*headless && *stop == 0 {
		showSettings()
	}
	defer guard.close()
	key := ""
	visible := true
	start := time.Now()
	fmt.Fprintln(os.Stderr, "MiuStep • Ctrl+C to exit")
	var e engine
	var p C.Sample
	tick := time.NewTicker(desktopTick)
	defer tick.Stop()
	for {
		var status C.int
		// Always use the active loop while a guard is armed or shutting down.
		sleeping := visible && !hidden() && !replacing.Load() && guard.pipe == nil &&
			e.idle > napAfter && !e.paint.IsZero() && e.lastPrefs == preferences.Load()
		if sleeping {
			tick.Stop()
			status = C.poll_sleeping(&p)
			tick.Reset(desktopTick)
		} else if visible {
			<-tick.C
		} else {
			C.wait_hidden()
		}
		if quitting.Load() {
			return
		}
		if *stop > 0 && time.Since(start) >= *stop && !visible {
			e.timing.report(e.frames)
			return
		}
		s := preferences.Load()
		if key != s.Shortcut {
			key = s.Shortcut
			hotkeyOK.Store(C.bind_key(C.int(key[0])) != 0)
		}
		var sample C.int
		if visible {
			sample = 1
		}
		if !sleeping {
			status = C.pet_poll(&p, sample)
		}
		e.paced = sleeping
		if p.exposed != 0 {
			e.invalidate()
		}
		if status == 2 {
			pause(!paused.Load())
		}
		if status < 0 {
			return
		}
		e.rules.check(s)
		if visible == hidden() {
			visible = !visible
			e.invalidate()
			if visible {
				tick.Reset(desktopTick)
				C.pet_visible(1)
			} else {
				guard.beat(false)
				tick.Stop()
				C.pet_visible(0)
			}
		}
		if status != 1 || !visible {
			guard.beat(false)
			C.mark(0, 0, 0)
			continue
		}
		// Present and check the exact hotspot before spending time on fur,
		// sound or a new image buffer. The guard still expires on a stall.
		mode := markerMode(s)
		guard.beat(C.mark(p.x, p.y, C.int(mode)) != 0)
		if *size != s.Size {
			*size = s.Size
			C.pet_resize(C.int(s.Size))
		}
		data, end := e.frame(animation.Sample(float64(p.x), float64(p.y), int(p.buttons), float64(p.wheel), 0, 0, float64(p.width), float64(p.height), 1), *size, float64(*size), s.Coat)
		if end {
			return
		}
		if data != nil {
			var pixels unsafe.Pointer
			if !e.moveOnly {
				pixels = unsafe.Pointer(&data[0])
			}
			C.pet_draw(pixels, C.int(e.x), C.int(e.y))
			e.submitted()
		}
	}
}
