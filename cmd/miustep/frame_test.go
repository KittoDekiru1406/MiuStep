package main

import (
	"bytes"
	"miustep/internal/animation"
	"testing"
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
