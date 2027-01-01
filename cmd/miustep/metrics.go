package main

import (
	"fmt"
	"os"
	"slices"
	"time"
)

// Only enabled during a bounded -duration trial. Keep input sampling,
// time between painted frames, and simulation/render cost separate.
type samples struct {
	ticks, frames          int
	intervals, gaps, costs []float64
}
type metrics struct {
	phases                          [3]samples
	phase                           int
	lastTick, lastPaint, lastSubmit time.Time
	submissions                     []float64
}

const sampleLimit = 10000

func (m *metrics) reset() {
	m.lastTick, m.lastPaint, m.lastSubmit = time.Time{}, time.Time{}, time.Time{}
}

func (m *metrics) tick(now time.Time, idle float64) {
	phase := 0
	if idle > napAfter {
		phase = 2
	} else if idle > restAfter {
		phase = 1
	}
	if m.phase != phase {
		m.reset()
		m.phase = phase
	}
	s := &m.phases[phase]
	s.ticks++
	if !m.lastTick.IsZero() && len(s.intervals) < sampleLimit {
		s.intervals = append(s.intervals, float64(now.Sub(m.lastTick))/1e6)
	}
	m.lastTick = now
}

func (m *metrics) paint(now time.Time, cost time.Duration) {
	s := &m.phases[m.phase]
	s.frames++
	if len(s.costs) < sampleLimit {
		s.costs = append(s.costs, float64(cost)/1e6)
		if !m.lastPaint.IsZero() {
			s.gaps = append(s.gaps, float64(now.Sub(m.lastPaint))/1e6)
		}
	}
	m.lastPaint = now
}

// Called only after a successful native update, including moves with
// reused pixels. The active loop must not sample clocks when diagnostics
// are off. Rest, hiding and display recovery break the interval series.
func (e *engine) submitted() {
	live := diagnostics.until.Load() > e.last.UnixNano()
	if !live && *stop <= 0 {
		return
	}
	e.submitAt(time.Now(), live, *stop > 0)
}

func (e *engine) submitAt(now time.Time, live, trial bool) {
	m := &e.timing
	previous := m.lastSubmit
	if e.idle > restAfter {
		previous, m.lastSubmit = time.Time{}, time.Time{}
	} else {
		m.lastSubmit = now
	}
	if trial && !previous.IsZero() && len(m.submissions) < sampleLimit {
		m.submissions = append(m.submissions, float64(now.Sub(previous))/1e6)
	}
	if live {
		recordSubmission(now, previous, e.moveOnly || e.replayed)
	}
}

func p95(x []float64) float64 { slices.Sort(x); return x[(len(x)*95+99)/100-1] }

func percentile(x []float64) string {
	if len(x) == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.2f ms", p95(x))
}

func tail99(x []float64) string {
	if len(x) == 0 {
		return "n/a"
	}
	slices.Sort(x)
	return fmt.Sprintf("%.2f ms", x[(len(x)*99-1)/100])
}

func (m *metrics) report(frames int) {
	fmt.Fprintf(os.Stderr, "trial finished: %d frames\n", frames)
	fmt.Fprintf(os.Stderr, "active submissions: n=%d gaps p95 %s p99 %s\n", len(m.submissions), percentile(m.submissions), tail99(m.submissions))
	for i, s := range m.phases {
		if s.ticks > 0 {
			fmt.Fprintf(os.Stderr, "%s n=%d ticks=%d p95 tick %s frame interval %s render path %s\n", []string{"active", "idle", "sleep"}[i], s.frames, s.ticks, percentile(s.intervals), percentile(s.gaps), percentile(s.costs))
			fmt.Fprintf(os.Stderr, "  p99 tick %s frame interval %s render path %s\n", tail99(s.intervals), tail99(s.gaps), tail99(s.costs))
		}
	}
}
