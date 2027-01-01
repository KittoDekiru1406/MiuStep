package main

import (
	"miustep/internal/audio"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// A manual pause outlives an application rule. Leaving an exception or
// expiring a timer never grants permission to hide the real pointer.
var ruleHidden atomic.Bool
var snooze struct {
	sync.Mutex
	timer *time.Timer
	until time.Time
}

func hidden() bool { return paused.Load() || ruleHidden.Load() }

func pause(on bool) { pauseFor(on, 0) }

func pauseFor(on bool, d time.Duration) {
	snooze.Lock()
	defer snooze.Unlock()
	if snooze.timer != nil {
		snooze.timer.Stop()
	}
	snooze.timer = nil
	snooze.until = time.Time{}
	if on && d > 0 {
		snooze.until = time.Now().Add(d)
		var timer *time.Timer
		timer = time.AfterFunc(d, func() {
			snooze.Lock()
			defer snooze.Unlock()
			if snooze.timer == timer {
				snooze.timer = nil
				snooze.until = time.Time{}
				setPause(false)
			}
		})
		snooze.timer = timer
	}
	setPause(on)
}
func pauseMinutes() int {
	snooze.Lock()
	defer snooze.Unlock()
	if snooze.timer == nil {
		return 0
	}
	return max(1, int((time.Until(snooze.until)+time.Minute-1)/time.Minute))
}

type focusRules struct {
	next  time.Time
	prefs *Settings
}

func excluded(list, name string) bool {
	if name == "" {
		return false
	}
	for _, v := range strings.Split(list, ",") {
		if strings.EqualFold(strings.TrimSpace(v), name) {
			return true
		}
	}
	return false
}

// Called on the UI thread only. Never retain names of foreground apps.
func (r *focusRules) check(s *Settings) {
	if s.Exclusions == "" && !s.HideFullscreen {
		if r.prefs != nil {
			r.prefs = nil
			ruleHidden.Store(false)
		}
		return
	}
	now := time.Now()
	if r.prefs == s && now.Before(r.next) {
		return
	}
	r.next = now.Add(500 * time.Millisecond)
	r.prefs = s
	name, full := foreground(s.Exclusions != "", s.HideFullscreen)
	r.apply(s, name, full)
}
func (r *focusRules) apply(s *Settings, name string, full bool) {
	hide := s.HideFullscreen && full || excluded(s.Exclusions, name)
	if wasHidden := ruleHidden.Swap(hide); hide && !wasHidden {
		replacing.Store(false)
		audio.Silence()
	}
}
