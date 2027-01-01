//go:build darwin || linux

package main

import (
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// Only this process owns the hide request. A closed pipe, missed heartbeat
// or failed display check ends the request without waiting on the GUI.
func cursorGuard() {
	parent := os.Getppid()
	if parent <= 1 || os.Getenv("MIUSTEP_GUARD_PARENT") != strconv.Itoa(parent) {
		return
	}
	beats := make(chan byte)
	go func() {
		defer close(beats)
		var b [1]byte
		for {
			if _, err := io.ReadFull(os.Stdin, b[:]); err != nil || b[0] != 1 {
				return
			}
			beats <- 1
		}
	}()
	timer := time.NewTimer(350 * time.Millisecond)
	defer timer.Stop()
	hidden := false
	for {
		select {
		case _, ok := <-beats:
			if !ok {
				return
			}
			if !hidden {
				if !hidePointer() {
					os.Exit(3)
				}
				hidden = true
				defer restorePointer()
			}
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(350 * time.Millisecond)
		case <-timer.C:
			return
		}
	}
}

type watchdog struct {
	pipe         io.WriteCloser
	done         chan error
	last, arming time.Time
}

var guard watchdog

func markerMode(s *Settings) int {
	if !replacing.Load() {
		return 0
	}
	// Bit 2 scales the artwork around the same physical hotspot.
	size := 0
	if s.LargeMarker {
		size = 4
	}
	switch s.Marker {
	case "ring":
		return size + 2
	case "paw":
		return size + 3
	default:
		return size + 1
	}
}

func (g *watchdog) close() {
	g.arming = time.Time{}
	if g.pipe != nil {
		g.pipe.Close()
		select {
		case <-g.done:
		case <-time.After(450 * time.Millisecond):
		}
		g.pipe = nil
	}
}
func (g *watchdog) fail() {
	replacing.Store(false)
	guardFailure.set(localized("The click marker was lost. Your system pointer has been restored.", "Không thể duy trì dấu bấm an toàn. Đã trả lại mũi tên."))
	g.close()
}
func (g *watchdog) beat(ready bool) {
	if !replacing.Load() {
		g.close()
		return
	}
	// Allow the compositor to present a new marker before requesting hide.
	if !ready && g.pipe == nil {
		if g.arming.IsZero() {
			g.arming = time.Now()
		}
		if time.Since(g.arming) < 200*time.Millisecond {
			return
		}
	}
	if !ready || !hotkeyOK.Load() || hidden() {
		g.fail()
		return
	}
	if g.pipe == nil {
		exe, err := os.Executable()
		if err != nil {
			g.fail()
			return
		}
		cmd := exec.Command(exe, "-cursor-guard")
		cmd.Env = append(os.Environ(), "MIUSTEP_GUARD_PARENT="+strconv.Itoa(os.Getpid()))
		pipe, err := cmd.StdinPipe()
		if err != nil {
			g.fail()
			return
		}
		if cmd.Start() != nil {
			pipe.Close()
			g.fail()
			return
		}
		g.pipe = pipe
		done := make(chan error, 1)
		g.done = done
		go func() { done <- cmd.Wait() }()
	} else {
		select {
		case <-g.done:
			g.pipe.Close()
			g.pipe = nil
			g.fail()
			return
		default:
		}
		if time.Since(g.last) > 300*time.Millisecond {
			g.fail()
			return
		}
		if time.Since(g.last) < 40*time.Millisecond {
			return
		}
	}
	g.last = time.Now()
	if _, err := g.pipe.Write([]byte{1}); err != nil {
		g.fail()
	}
}
