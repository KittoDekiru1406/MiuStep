package main

import "time"

// Position is sampled on every display tick. Only the artwork has a
// deadline. Carry fractional intervals across ticks to avoid turning a
// jittery 60 Hz display into a 30 Hz one.
type poseClock struct {
	next, powerCheck time.Time
	battery          bool
	rate             int
}

func (c *poseClock) frequency(mode string, now time.Time) int {
	switch mode {
	case "smooth":
		return 0
	case "balanced":
		return 60
	case "saver":
		return 30
	}
	if !now.Before(c.powerCheck) {
		c.battery = onBattery()
		c.powerCheck = now.Add(15 * time.Second)
	}
	if c.battery {
		return 60
	}
	return 0
}

func (c *poseClock) due(now time.Time, hz int, force bool) bool {
	if hz == 0 {
		c.rate = 0
		return true
	}
	interval := time.Second / time.Duration(hz)
	if force || hz != c.rate || now.Sub(c.next) >= interval {
		c.next = now.Add(interval)
		c.rate = hz
		return true
	}
	if c.next.Sub(now) > 3*time.Millisecond {
		return false
	}
	c.next = c.next.Add(interval)
	return true
}
