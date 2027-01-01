package main

import (
	"bytes"
	"image"
	"miustep/internal/animation"
	"miustep/internal/config"
	"testing"
	"time"
)

func TestSleepCrop(t *testing.T) {
	const n = 12
	for _, r := range []image.Rectangle{{}, image.Rect(0, 0, n, n), image.Rect(11, 11, n, n), image.Rect(3, 1, 9, 6)} {
		src := make([]byte, 4*n*n)
		if !r.Empty() {
			src[4*(r.Min.Y*n+r.Min.X)+3] = 1
			src[4*((r.Max.Y-1)*n+r.Max.X-1)+3] = 255
		}
		var frame sleepFrame
		frame.capture(src, n)
		dst := bytes.Repeat([]byte{255}, len(src))
		frame.restore(dst, n)
		if frame.bounds != r || !bytes.Equal(src, dst) {
			t.Fatalf("lost edge or left stale pixels for %v", r)
		}
	}
}

func sleepingEngine(t *testing.T, pet, n int) (engine, animation.Input) {
	t.Helper()
	old := preferences.Load()
	t.Cleanup(func() { preferences.Store(old) })
	s := defaults
	s.Choose(pet)
	s.Opacity, s.Sound, s.Performance = 67, false, "balanced"
	preferences.Store(&s)
	e := engine{paced: true}
	m := animation.Sample(500, 400, 0, 0, 0, 0, 1440, 900, 1)
	e.actor.Configure(s.Behavior)
	for range 180 {
		e.actor.Update(m, 1./24, 96, s.Position)
	}
	now := time.Unix(1700000000, 0)
	for range 16 {
		e.frameAt(now, m, n, 96, s.Coat)
		if e.nap != nil && e.nap.frames[0].pixels != nil {
			return e, m
		}
		now = now.Add(time.Second / 4)
	}
	t.Fatal("no sleep cycle")
	return e, m
}

func TestSleepCycle(t *testing.T) {
	for i, pet := range config.Library {
		for _, n := range []int{192, 368} {
			e, m := sleepingEngine(t, i, n)
			next := func() []byte {
				pixels, done := e.frameAt(e.last.Add(time.Second/4), m, n, 96, e.lastPalette)
				if done || len(pixels) != n*n*4 || e.moveOnly {
					t.Fatal("missed presentation")
				}
				return pixels
			}
			var frames [animation.SleepFrames][]byte
			frames[0] = bytes.Clone(e.buf)
			changes, retained := 0, 0
			for j := 1; j < len(frames); j++ {
				frames[j] = bytes.Clone(next())
				if !bytes.Equal(frames[j-1], frames[j]) {
					changes++
				}
			}
			for j, want := range frames {
				if got := next(); !e.replayed || !bytes.Equal(want, got) {
					t.Fatalf("%s: changed pixels on replay %d", pet, j)
				}
				retained += len(e.nap.frames[j].pixels)
			}
			if changes < 4 || retained >= len(e.buf)*len(frames) {
				t.Fatalf("%s: %d changes, %d bytes", pet, changes, retained)
			}
			t.Logf("%s %d px: %d retained bytes", pet, n, retained)
		}
	}
}

func TestSleepInvalidation(t *testing.T) {
	base, m := sleepingEngine(t, 0, 192)
	for range animation.SleepFrames {
		base.frameAt(base.last.Add(time.Second/4), m, 192, 96, base.lastPalette)
	}
	if !base.replayed {
		t.Fatal("expected warm cache")
	}
	for _, change := range []string{"motion", "click", "wheel", "bounds", "size", "large", "logical", "palette", "opacity", "pet", "quiet", "expose"} {
		t.Run(change, func(t *testing.T) {
			e, input, n, size, palette := base, m, 192, 96., base.lastPalette
			e.buf = bytes.Clone(base.buf)
			s := *base.lastPrefs
			preferences.Store(base.lastPrefs)
			switch change {
			case "motion":
				input = animation.Sample(501, 400, 0, 0, 0, 0, 1440, 900, 1)
			case "click":
				input = animation.Sample(500, 400, 1, 0, 0, 0, 1440, 900, 1)
			case "wheel":
				input = animation.Sample(500, 400, 0, 1, 0, 0, 1440, 900, 1)
			case "bounds":
				input = animation.Sample(500, 400, 0, 0, 0, 0, 1024, 768, 1)
			case "large":
				n = maxSleepSide + 1
			case "size":
				n = 96
			case "logical":
				size = 104
			case "palette":
				palette = (palette + 1) % animation.PaletteCount()
			case "opacity":
				s.Opacity = 91
				preferences.Store(&s)
			case "pet":
				s.Choose(1)
				preferences.Store(&s)
			case "quiet":
				s.QuietMotion = true
				preferences.Store(&s)
			case "expose":
				e.invalidate()
			}
			direct := e
			direct.nap = nil
			direct.buf = bytes.Clone(e.buf)
			now := base.last.Add(time.Second / 4)
			if change == "click" || change == "motion" || change == "wheel" {
				now = base.last.Add(time.Millisecond)
				e.paced, direct.paced = false, false
			}
			got, _ := e.frameAt(now, input, n, size, palette)
			want, _ := direct.frameAt(now, input, n, size, palette)
			if n > maxSleepSide && e.nap != nil {
				t.Fatal("retained oversized cache")
			}
			if e.nap == base.nap || e.replayed || e.moveOnly || len(got) == 0 || !bytes.Equal(got, want) {
				t.Fatal("stale sleep frame or delayed reaction")
			}
		})
	}
}
