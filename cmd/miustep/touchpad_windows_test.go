package main

import (
	"fmt"
	"os"
	"testing"
	"time"
	"unsafe"
)

// The tray must be available before the message pump starts. Check the
// exact sizes on native Windows runners, with no external input required.
func TestWindowsInputABI(t *testing.T) {
	traySize, rawHeader := uintptr(976), uintptr(24)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		traySize, rawHeader = 956, 16
	}
	if unsafe.Sizeof(notify{}) != traySize ||
		unsafe.Offsetof(rawMouse{}.flags) != rawHeader || unsafe.Sizeof(point{}) != 8 ||
		unsafe.Offsetof(mouseEvent{}.at) != 0 || unsafe.Offsetof(mouseEvent{}.data) != 8 {
		t.Fatal("incorrect Win32 input or notification area structure layout")
	}
}

func TestWindowsMouseObserver(t *testing.T) {
	var e pointerEvents
	stop, ok := observeTouchpad(&e)
	defer stop()
	if !ok {
		t.Fatal("desktop mouse observer unavailable, raw input fallback only")
	}
}

// TestWindowsTouchpadDevice is deliberately opt-in. It never injects input.
// Check on an interactive desktop with no external mouse in use. Passing
// means that mouse messages reached the observer, not that the OS identified
// a specific device or that a gesture handled privately by an app will work.
func TestWindowsTouchpadDevice(t *testing.T) {
	if os.Getenv("MIUSTEP_TEST_TOUCHPAD") != "1" {
		t.Skip("manual touchpad check, see docs/release.md")
	}
	var input pointerEvents
	stop, ok := observeTouchpad(&input)
	defer stop()
	if !ok {
		t.Fatal("mouse observer unavailable, app must rely on fallback input")
	}
	fmt.Println("For 20 seconds use only the touchpad. On a scrollable page, scroll, tap once, then tap with two fingers.")
	var left, right, wheel bool
	until := time.Now().Add(20 * time.Second)
	for time.Now().Before(until) {
		time.Sleep(10 * time.Millisecond)
		_, buttons, delta := input.take(point{})
		left = left || buttons&1 != 0
		right = right || buttons&2 != 0
		wheel = wheel || delta != 0
		if left && right && wheel {
			break
		}
	}
	t.Logf("received mouse messages: left=%t right=%t scroll=%t", left, right, wheel)
	if !left || !right || !wheel {
		t.Error("incomplete input, check gesture settings and retry in another application")
	}
}
