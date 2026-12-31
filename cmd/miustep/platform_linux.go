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
	"time"
	"unsafe"
)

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
	tick := time.NewTicker(time.Second / 60)
	defer tick.Stop()
	for range tick.C {
		if quitting.Load() || *stop > 0 && time.Since(start) >= *stop && paused.Load() {
			return
		}
		s := preferences.Load()
		if key != s.Shortcut {
			key = s.Shortcut
			hotkeyOK.Store(C.bind_key(C.int(key[0])) != 0)
		}
		status := C.pet_poll(&p)
		if status == 2 {
			pause(!paused.Load())
		}
		if status < 0 {
			return
		}
		if visible == paused.Load() {
			visible = !visible
			if visible {
				C.pet_visible(1)
			} else {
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
			C.pet_draw(unsafe.Pointer(&data[0]), C.int(e.x), C.int(e.y))
		}
	}
}
