package main

import (
	"testing"
	"time"
)

func TestMacClockKeepsMarkerLive(t *testing.T) {
	var e engine
	active := e.nextClock(0)
	e.idle = 1
	rest := e.nextClock(0)
	if rest == active || !e.paced {
		t.Fatal("did not enter paced rest")
	}
	e.idle = 10
	nap := e.nextClock(0)
	if nap == active || nap == rest || !e.paced {
		t.Fatal("did not enter paced nap")
	}
	for mode := 1; mode <= 3; mode++ {
		if e.nextClock(mode) != active || e.paced {
			t.Fatal("replacement heartbeat throttled", mode)
		}
	}
	e.nextClock(0)
	e.idle = 0
	if e.nextClock(0) != active || e.paced {
		t.Fatal("first input did not restore display clock")
	}
}

// Exercise failure recovery without ever launching a cursor guard or hiding
// the host pointer. A failed visibility check must close the existing pipe.
type testPipe struct {
	closed bool
	done   chan error
}

func (p *testPipe) Close() error                   { p.closed = true; p.done <- nil; return nil }
func (p *testPipe) Write(data []byte) (int, error) { return len(data), nil }
func TestMacGuardStopsOnLostMarkerOrStall(t *testing.T) {
	oldKey, oldReplace, reason := hotkeyOK.Load(), replacing.Load(), guardFailure.get()
	t.Cleanup(func() { hotkeyOK.Store(oldKey); replacing.Store(oldReplace); guardFailure.set(reason) })
	hotkeyOK.Store(true)
	for _, ready := range []bool{true, false} {
		replacing.Store(true)
		pipe := &testPipe{done: make(chan error, 1)}
		g := watchdog{pipe: pipe, done: pipe.done, last: time.Now()}
		if ready {
			g.last = g.last.Add(-time.Second)
		}
		g.beat(ready)
		if !pipe.closed || replacing.Load() {
			t.Fatal("guard still enabled", ready)
		}
	}
}
