package main

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// No coordinates, application identifiers or per-event logs. A short lease
// stops collection automatically when a settings tab disappears.
var diagnostics struct {
	sync.Mutex
	requests         sync.Mutex
	until            atomic.Int64
	last             time.Time
	cpu              time.Duration
	positions, poses int
	work             [512]time.Duration
	count            int
	gaps             [512]time.Duration
	gapCount         int
}

type health struct {
	Ready                                     bool
	CPU, ResidentMiB, Positions, Poses, P95ms float64
	Gap95ms, Gap99ms                          float64
	GapSamples                                int
}

func recordWork(start time.Time) {
	d := &diagnostics
	cost := time.Since(start)
	d.Lock()
	defer d.Unlock()
	if start.Before(d.last) {
		return
	}
	d.work[d.count%len(d.work)] = cost
	d.count++
}

// Native calls have returned by this point. These are submissions to
// the OS, not compositor timestamps or input-to-photon measurements.
func recordSubmission(now, previous time.Time, reused bool) {
	d := &diagnostics
	d.Lock()
	defer d.Unlock()
	if now.Before(d.last) {
		return
	}
	d.positions++
	if !reused {
		d.poses++
	}
	if !previous.IsZero() && !previous.Before(d.last) {
		d.gaps[d.gapCount%len(d.gaps)] = now.Sub(previous)
		d.gapCount++
	}
}

func readHealth() health {
	d := &diagnostics
	// Keep process accounting and concurrent API clients out of the
	// render loop's critical section.
	d.requests.Lock()
	defer d.requests.Unlock()
	cpu, resident := processUsage()
	d.Lock()
	defer d.Unlock()
	now := time.Now()
	delta := now.Sub(d.last)
	h := health{ResidentMiB: float64(resident) / (1 << 20)}
	if delta < time.Second && !d.last.IsZero() {
		return h
	}
	if delta < 5*time.Second {
		h.Ready = true
		if cpu >= d.cpu {
			h.CPU = 100 * (cpu - d.cpu).Seconds() / delta.Seconds()
		}
		h.Positions = float64(d.positions) / delta.Seconds()
		h.Poses = float64(d.poses) / delta.Seconds()
		gaps := d.gaps[:min(d.gapCount, len(d.gaps))]
		h.GapSamples = len(gaps)
		if len(gaps) > 0 {
			slices.Sort(gaps)
			h.Gap95ms = float64(gaps[(95*len(gaps)-1)/100]) / 1e6
			h.Gap99ms = float64(gaps[(99*len(gaps)-1)/100]) / 1e6
		}
		costs := d.work[:min(d.count, len(d.work))]
		if len(costs) > 0 {
			slices.Sort(costs)
			h.P95ms = float64(costs[(95*len(costs)-1)/100]) / 1e6
		}
	}
	d.positions, d.poses, d.count, d.gapCount = 0, 0, 0, 0
	d.last, d.cpu = now, cpu
	d.until.Store(now.Add(5 * time.Second).UnixNano())
	return h
}
