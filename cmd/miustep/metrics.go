package main

import (
	"fmt"
	"os"
	"slices"
	"time"
)

type samples struct{ interval, cost []float64 }
type metrics [3]samples

func (m *metrics) record(dt float64, cost time.Duration, idle float64) {
	i := 0
	if idle > .7 {
		i = 1
	}
	if idle > 6.5 {
		i = 2
	}
	s := &m[i]
	if len(s.cost) >= 10000 {
		return
	}
	s.interval = append(s.interval, dt*1000)
	s.cost = append(s.cost, float64(cost)/1e6)
}
func p95(x []float64) float64 { slices.Sort(x); return x[(len(x)*95+99)/100-1] }
func (m *metrics) report(frames int) {
	fmt.Fprintf(os.Stderr, "trial finished: %d frames\n", frames)
	for i, s := range m {
		if len(s.cost) > 0 {
			fmt.Fprintf(os.Stderr, "%s n=%d p95 tick %.2f ms render path %.2f ms\n", []string{"active", "idle", "sleep"}[i], len(s.cost), p95(s.interval), p95(s.cost))
		}
	}
}
