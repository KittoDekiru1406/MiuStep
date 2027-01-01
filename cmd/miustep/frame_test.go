package main

import (
	"bytes"
	"miustep/internal/animation"
	"testing"
	"time"
)

func TestQuietArtworkCache(t *testing.T) {
	old := preferences.Load()
	t.Cleanup(func() { preferences.Store(old) })
	var e engine
	s := defaults
	s.QuietMotion = true
	s.Opacity = 66
	preferences.Store(&s)
	draw := func(x float64, n int) []byte {
		m := animation.Sample(x, 400, 0, 0, 0, 0, 1200, 900, 1)
		data, done := e.frame(m, n, float64(n), 0)
		if done || len(data) != n*n*4 {
			t.Fatal("bad frame")
		}
		return bytes.Clone(data)
	}
	first := draw(500, 96)
	if !bytes.Equal(first, draw(503, 96)) {
		t.Fatal("reapplied opacity")
	}
	next := s
	next.Pet = animation.Golden
	preferences.Store(&next)
	if bytes.Equal(first, draw(510, 96)) {
		t.Fatal("old pet still visible")
	}
	draw(512, 144)
	if e.staticPrefs != &next {
		t.Fatal("cache was not refreshed")
	}
	preferences.Store(&defaults)
	draw(506, 144)
	if e.staticPrefs != nil {
		t.Fatal("animated frame cached")
	}
}

func TestIdleFrameInvalidation(t *testing.T) {
	old := preferences.Load()
	t.Cleanup(func() { preferences.Store(old) })
	prefs := defaults
	preferences.Store(&prefs)
	var e engine
	still := animation.Sample(340, 300, 0, 0, 0, 0, 1024, 768, 1)
	for range 180 {
		e.actor.Update(still, 1./24, 96, "auto")
	}
	mustPaint := func(input animation.Input, n int, want bool) {
		t.Helper()
		pixels, end := e.frame(input, n, 96, 0)
		if end || (pixels != nil) != want || want && len(pixels) != 4*n*n {
			t.Fatalf("unexpected frame: n=%d idle=%v len=%d", n, e.idle, len(pixels))
		}
	}
	mustPaint(still, 96, true)
	mustPaint(still, 96, false)
	next := prefs
	next.Opacity = 50
	preferences.Store(&next)
	mustPaint(still, 96, true)
	mustPaint(still, 192, true)
	e.paced = true
	mustPaint(still, 192, true)
	e.paced = false
	// Move from a Retina display to another display at a negative origin.
	other := animation.Sample(-410, 300, 0, 0, -1024, 0, 0, 768, 1)
	mustPaint(other, 96, true)
	if e.idle != 0 || e.x >= 0 {
		t.Fatal("missed display switch", e.idle, e.x)
	}
}

func TestQuietStationaryDoesNotPresent(t *testing.T) {
	old := preferences.Load()
	t.Cleanup(func() { preferences.Store(old) })
	prefs := defaults
	prefs.QuietMotion = true
	preferences.Store(&prefs)
	var e engine
	e.paced = true
	draw := func(x float64) bool {
		e.last = time.Now().Add(-time.Second / 30)
		data, _ := e.frame(animation.Sample(x, 300, 0, 0, 0, 0, 1200, 900, 1), 96, 96, 0)
		return data != nil
	}
	if !draw(500) || !draw(500) {
		t.Fatal("missing readiness frame")
	}
	for range 120 {
		draw(500)
	}
	if draw(500) {
		t.Fatal("submitted identical image and position")
	}
	e.invalidate()
	if !draw(500) {
		t.Fatal("did not repair exposed window")
	}
	if !draw(520) {
		t.Fatal("first movement must not wait for a timer")
	}
}

func TestTrialSeparatesSamplingFromPresentation(t *testing.T) {
	var m metrics
	t0 := time.Unix(100, 0)
	for i := 0; i <= 10; i++ {
		now := t0.Add(time.Duration(i) * 10 * time.Millisecond)
		m.tick(now, 8)
		if i%5 == 0 {
			m.paint(now, time.Millisecond)
		}
	}
	nap := m.phases[2]
	if nap.ticks != 11 || nap.frames != 3 || p95(nap.intervals) != 10 || p95(nap.gaps) != 50 || p95(nap.costs) != 1 {
		t.Fatal(nap)
	}
	now := t0.Add(time.Minute)
	m.tick(now, 0)
	m.paint(now, time.Millisecond)
	m.reset()
	m.tick(now.Add(time.Minute), 0)
	m.paint(now.Add(time.Minute), time.Millisecond)
	if len(m.phases[0].intervals) != 0 || len(m.phases[0].gaps) != 0 {
		t.Fatal("counted transition or pause as a dropped frame")
	}
}

func TestOpacityPremultiplied(t *testing.T) {
	for percent := 30; percent <= 100; percent++ {
		for a := 0; a <= 255; a++ {
			raw := [4]byte{byte(a / 2), byte(a / 3), byte(a), byte(a)}
			pixel := raw
			applyOpacity(pixel[:], percent)
			for i, v := range raw {
				if got, want := pixel[i], byte((int(v)*percent+50)/100); got != want {
					t.Fatalf("%d%% channel %d: got %d want %d", percent, i, got, want)
				}
			}
		}
	}
}
