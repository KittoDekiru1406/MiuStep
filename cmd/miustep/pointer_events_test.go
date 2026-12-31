package main

import (
	"miustep/internal/animation"
	"runtime"
	"testing"
)

func TestTouchpadEdges(t *testing.T) {
	for _, tc := range []struct {
		msg, data uint32
		button    int
		wheel     float64
		cue       string
	}{
		{leftDown, 0, 1, 0, "tap"}, {rightDown, 0, 2, 0, "tap"}, {middleDown, 0, 4, 0, "meow"},
		{verticalWheel, 1 << 16, 0, 1, "roll"}, {horizontalWheel, 0xffff0000, 0, -1, "roll"},
		{verticalWheel, 0xff880000, 0, -120, "roll"}, {0x200, 0, 0, 0, ""},
	} {
		var input pointerEvents
		input.observe(tc.msg, tc.data, point{500, 300})
		input.observe(tc.msg, tc.data, point{500, 300})
		input.observe(0x202, 0, point{510, 320}) // Up before the next paint.
		input.observe(verticalWheel, 0, point{})
		_, button, wheel := input.take(point{})
		if button != tc.button || wheel != tc.wheel {
			t.Fatal(tc, button, wheel)
		}
		var pet animation.Animator
		cue, _ := pet.Update(animation.Sample(500, 300, button, wheel, 0, 0, 1200, 800, 1), 1./60, 96, "auto")
		if cue != tc.cue {
			t.Fatal(tc, cue)
		}
		if _, b, w := input.take(point{}); b != 0 || w != 0 {
			t.Fatal("stale event")
		}
	}
}

func TestTouchpadPressLocation(t *testing.T) {
	for _, origin := range []point{{0, 0}, {-1350, -120}, {1919, 1079}} {
		for _, tc := range []struct {
			msg    uint32
			raw    uint16
			button int
		}{{leftDown, 1, 1}, {rightDown, 4, 2}, {middleDown, 16, 4}} {
			var input pointerEvents
			live := point{origin.X + 17, origin.Y - 12}
			input.observe(tc.msg, 0, origin)
			input.observe(0x200, 0, live)
			input.observe(0x202, 0, live)
			input.raw(tc.raw, 0)
			at, buttons, _ := input.take(live)
			if at != origin || buttons != tc.button {
				t.Fatalf("press shifted to %v (%d), want %v (%d)", at, buttons, origin, tc.button)
			}
			at, buttons, _ = input.take(live)
			if at != live || buttons != 0 || input.pending.Load() != nil {
				t.Fatal("cursor did not resume live tracking")
			}
			input.raw(tc.raw, 0)
			if at, buttons, _ := input.take(live); at != live || buttons != tc.button {
				t.Fatal("raw fallback used a stale position")
			}
		}
	}
}

func TestTouchpadDoubleTapWhileMoving(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		var pet animation.Animator
		var input pointerEvents
		origin := point{-560, 316}
		tick := func(live point, held int) string {
			at, buttons, wheel := input.take(live)
			cue, _ := pet.Update(animation.Sample(float64(at.X), float64(at.Y),
				buttons|held, wheel, -1600, 0, 0, 900, scale), 1./60, 96*scale, "auto")
			return cue
		}
		tick(origin, 0)
		// The two taps happened at the same spot. The first was already
		// released and the finger had moved before the render tick.
		input.observe(leftDown, 0, origin)
		if tick(point{-540, 320}, 0) != "tap" {
			t.Fatal("missing short tap")
		}
		tick(origin, 0)
		input.observe(leftDown, 0, origin)
		if tick(origin, 0) != "meow" {
			t.Fatal("lost double-click at scale", scale)
		}
		drag := false
		for i := int32(1); i <= 30; i++ {
			if tick(point{origin.X + 3*i, origin.Y}, 1) == "drag" {
				drag = true
			}
		}
		if !drag || tick(point{origin.X + 90, origin.Y}, 0) != "drop" {
			t.Fatal("press position interfered with dragging", scale)
		}
	}
}

func TestTouchpadChordAndWheel(t *testing.T) {
	var input pointerEvents
	input.observe(leftDown, 0, point{1, 2})
	input.observe(rightDown, 0, point{3, 4})
	input.raw(1|4, 0)
	if at, buttons, _ := input.take(point{}); buttons != 3 || at != (point{3, 4}) {
		t.Fatal("lost simultaneous buttons")
	}
	for _, raw := range []uint16{0x400, 0x800} {
		input.raw(raw, 0xffff)
		if at, b, w := input.take(point{5, 6}); at != (point{5, 6}) || b != 0 || w != -1 {
			t.Fatal("lost fine scroll or replayed a button")
		}
	}
}

func TestTouchpadConcurrentPress(t *testing.T) {
	var input pointerEvents
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := int32(1); i <= 5000; i++ {
			input.observe(leftDown, 0, point{i, -i})
		}
	}()
	last := int32(0)
	read := func() {
		at, buttons, _ := input.take(point{})
		if buttons != 0 {
			if buttons != 1 || at.X <= last || at.X != -at.Y {
				t.Fatalf("torn press %v after %d", at, last)
			}
			last = at.X
		}
	}
	for {
		select {
		case <-done:
			read()
			if last != 5000 {
				t.Fatal("lost final press")
			}
			return
		default:
			read()
			runtime.Gosched()
		}
	}
}
