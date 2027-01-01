package main

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestFocus(t *testing.T) {
	defer func() { ruleHidden.Store(false); pause(false) }()
	s := defaults
	s.Exclusions = " Demo, Browser.exe "
	var r focusRules
	replacing.Store(true)
	r.apply(&s, "browser.EXE", false)
	if !hidden() || replacing.Load() {
		t.Fatal("did not restore system pointer")
	}
	pauseFor(true, 15*time.Minute)
	r.apply(&s, "browser", false)
	if ruleHidden.Load() || !hidden() || pauseMinutes() != 15 {
		t.Fatal("partial match or lost pause")
	}
	pauseFor(true, time.Millisecond)
	pause(true)
	time.Sleep(10 * time.Millisecond)
	if pauseMinutes() != 0 || !hidden() {
		t.Fatal("stale timer resumed a manual pause")
	}
	s.HideFullscreen = true
	r.apply(&s, "", true)
	pauseFor(true, time.Millisecond)
	for stop := time.Now().Add(time.Second); paused.Load() && time.Now().Before(stop); {
		time.Sleep(time.Millisecond)
	}
	if paused.Load() || !hidden() {
		t.Fatal("timer overrode fullscreen")
	}
	r.apply(&s, "", false)
	if hidden() || replacing.Load() {
		t.Fatal("must return alongside")
	}
}

func TestBatch64(t *testing.T) {
	var e pointerEvents
	var b [152]byte
	for _, offset := range []int{0, 56, 104} {
		binary.LittleEndian.PutUint32(b[offset+4:], 48)
	}
	b[4] = 51
	b[28], b[56+28], b[104+29], b[104+30] = 1, 4, 4, 17
	e.batch64(b[:], 3)
	if e.rawDown != 3 || e.wheel.Load() != 17 {
		t.Fatal("lost mouse edges")
	}
	for i := 0; i <= len(b); i++ {
		e.batch64(b[:i], 4)
	}
	b[4] = 0
	e.batch64(b[:], 1)
}

func TestHealth(t *testing.T) {
	d := &diagnostics
	defer func() { d.until.Store(0); d.last = time.Time{} }()
	d.last = time.Now().Add(-2 * time.Second)
	recordWork(time.Now().Add(-time.Millisecond))
	recordWork(time.Now())
	var e engine
	start := d.last.Add(time.Second)
	for i := 0; i < 200; i++ {
		e.moveOnly = i%2 != 0
		delay := 8 * time.Millisecond
		if i > 188 {
			delay = 18 * time.Millisecond
		}
		if i > 196 {
			delay = 28 * time.Millisecond
		}
		start = start.Add(delay)
		e.submitAt(start, true, false)
	}
	h := readHealth()
	if !h.Ready || h.ResidentMiB <= 0 || h.P95ms < 1 || h.Positions != h.Poses*2 || h.Poses <= 0 || h.GapSamples != 199 || h.Gap95ms != 18 || h.Gap99ms != 28 {
		t.Fatalf("%+v", h)
	}
}

func TestSubmissionIntervals(t *testing.T) {
	var e engine
	for _, ms := range []int{0, 8, 16, 500, 600, 610, 625, 630} {
		if ms == 625 {
			e.invalidate()
		}
		e.idle = 0
		if ms == 500 {
			e.idle = napAfter + 1
		}
		e.submitAt(time.UnixMilli(int64(ms)), false, true)
	}
	if got := e.timing.submissions; len(got) != 4 || got[0] != 8 || got[1] != 8 || got[2] != 10 || got[3] != 5 {
		t.Fatal(got)
	}
	for i := 0; i < sampleLimit+10; i++ {
		e.submitAt(time.UnixMilli(int64(640+i)), false, true)
	}
	if len(e.timing.submissions) != sampleLimit {
		t.Fatal("unbounded trial")
	}
}

func TestMix(t *testing.T) {
	s := defaults
	s.Volume = 40
	s.TapVolume = 0
	s.VoiceVolume = 75
	s.MotionVolume = 25
	for name, want := range map[string]int{"tap": 0, "hammer": 0, "stride": 10, "rattle": 10, "purr": 30, "bark": 30} {
		if s.CueVolume(name) != want {
			t.Fatal(name)
		}
	}
	s.TapVolume = 101
	if s.Valid() {
		t.Fatal("accepted invalid gain")
	}
}
