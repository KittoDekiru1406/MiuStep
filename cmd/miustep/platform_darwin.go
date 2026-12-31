package main

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore -framework Carbon -framework WebKit
#include <CoreGraphics/CoreGraphics.h>
#include <stdlib.h>
void openPreferences(const char*);
void launchPet(int);
void present(void*,int,double,double,int);
int updateMarker(double,double,int);
int bindKey(int);
*/
import "C"
import (
	"miustep/internal/animation"
	"miustep/internal/audio"
	"time"
	"unsafe"
)

func showSettings() {
	url := C.CString(settingsURL)
	defer C.free(unsafe.Pointer(url))
	C.openPreferences(url)
}

var mac engine
var key string

func run()              { defer guard.close(); C.launchPet(C.int(*size)) }
func hidePointer() bool { return C.CGDisplayHideCursor(0) == 0 }
func restorePointer()   { C.CGDisplayShowCursor(0) }

//export useVietnamese
func useVietnamese() C.int {
	if preferences.Load().Language == "vi" {
		return 1
	}
	return 0
}

//export selectedPet
func selectedPet() C.int { return C.int(preferences.Load().Index()) }

//export menuAction
func menuAction(action C.int) {
	switch action {
	case 10, 11, 12, 13, 14, 15:
		change(func(s *Settings) { s.Choose(int(action) - 10) })
	case 1:
		pause(!paused.Load())
	case 2:
		showSettings()
	case 3:
		change(func(s *Settings) { s.Sound = false })
		audio.Silence()
	case 4:
		replacing.Store(false)
	case 5:
		pause(true)
		quitting.Store(true)
	}
	if !replacing.Load() {
		guard.close()
		C.updateMarker(0, 0, 0)
	}
}

//export tick
func tick(x, y, l, t, r, b, scale C.double, buttons C.int, wheel C.double) C.int {
	s := preferences.Load()
	if key != s.Shortcut {
		key = s.Shortcut
		hotkeyOK.Store(C.bindKey(C.int(key[0])) != 0)
	}
	if quitting.Load() || *stop > 0 && !mac.start.IsZero() && time.Since(mac.start) >= *stop && paused.Load() {
		return 1
	}
	if paused.Load() {
		guard.beat(false)
		C.updateMarker(0, 0, 0)
		return 2
	}
	m := animation.Sample(float64(x), float64(y), int(buttons), float64(wheel), float64(l), float64(t), float64(r), float64(b), 1)
	n := int(float64(s.Size) * float64(scale))
	pixels, end := mac.frame(m, n, float64(s.Size), s.Coat)
	if end {
		return 1
	}
	if pixels != nil {
		C.present(unsafe.Pointer(&pixels[0]), C.int(n), C.double(mac.x), C.double(mac.y), C.int(s.Size))
	}
	mode := markerMode(s)
	ready := C.updateMarker(x, -y, C.int(mode)) != 0
	guard.beat(ready)
	return 0
}
