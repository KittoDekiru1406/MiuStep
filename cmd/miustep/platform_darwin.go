package main

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore -framework Carbon -framework WebKit -framework IOKit
#include <CoreGraphics/CoreGraphics.h>
#include <stdlib.h>
#include <mach/mach.h>
static uint64_t residentBytes(void) {
    mach_task_basic_info_data_t info;
    mach_msg_type_number_t count = MACH_TASK_BASIC_INFO_COUNT;
    if (task_info(mach_task_self(), MACH_TASK_BASIC_INFO, (task_info_t)&info, &count) != KERN_SUCCESS) return 0;
    return info.resident_size;
}
void openPreferences(const char*);
void launchPet(int);
void present(void*,int,double,double,int,int);
int batteryPower(void);
int activeApp(char*,int,int);
int updateMarker(double,double,int);
int bindKey(int);
void requestRefresh(void);
enum { MiuActive, MiuQuit, MiuHidden, MiuRest, MiuNap };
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
	active := C.activeApp(dest, C.int(len(b)), check)
	return C.GoString(&b[0]), active != 0
}
func onBattery() bool { return C.batteryPower() != 0 }
func run() {
	defer guard.close()
	C.launchPet(C.int(*size))
}
func init() { pauseChanged = func() { C.requestRefresh() } }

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
	case 6:
		pauseFor(true, 15*time.Minute)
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
	if mac.start.IsZero() {
		mac.start = time.Now()
		mac.last = mac.start
	}
	if quitting.Load() {
		return C.MiuQuit
	}
	mac.rules.check(s)
	if *stop > 0 && time.Since(mac.start) >= *stop && (hidden() || scale <= 0) {
		mac.timing.report(mac.frames)
		return C.MiuQuit
	}
	if hidden() || scale <= 0 {
		guard.beat(false)
		C.updateMarker(0, 0, 0)
		mac.invalidate()
		mac.paced = false
		return C.MiuHidden
	}
	// Verify the marker before any optional work on the pose.
	mode := markerMode(s)
	ready := C.updateMarker(x, -y, C.int(mode)) != 0
	guard.beat(ready)
	m := animation.Sample(float64(x), float64(y), int(buttons), float64(wheel), float64(l), float64(t), float64(r), float64(b), 1)
	n := int(float64(s.Size) * float64(scale))
	pixels, end := mac.frame(m, n, float64(s.Size), s.Coat)
	if end {
		return C.MiuQuit
	}
	if pixels != nil {
		var reuse C.int
		if mac.moveOnly {
			reuse = 1
		}
		C.present(unsafe.Pointer(&pixels[0]), C.int(n), C.double(mac.x), C.double(mac.y), C.int(s.Size), reuse)
		mac.submitted()
	}
	// Never slow down a live replacement marker or its recovery heartbeat.
	return mac.nextClock(mode)
}

func (e *engine) nextClock(mode int) C.int {
	e.paced = mode == 0 && e.idle > restAfter
	if e.paced {
		if e.idle > napAfter {
			return C.MiuNap
		}
		return C.MiuRest
	}
	return C.MiuActive
}

func residentBytes() uint64 { return uint64(C.residentBytes()) }
