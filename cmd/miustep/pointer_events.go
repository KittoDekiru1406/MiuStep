package main

import (
	"encoding/binary"
	"sync/atomic"
)

// Win32 POINT uses signed LONGs, including on x64 and on screens to the
// left of the primary display.
type point struct{ X, Y int32 }

type press struct {
	at      point
	buttons int
}

// The hook and the renderer run on separate threads. Publish a button
// and its position together. A tap may finish before the next paint.
// No motion history, timestamps or device IDs are collected.
type pointerEvents struct {
	pending atomic.Pointer[press]
	wheel   atomic.Int32
	rawDown int // only touched by the window thread
}

const (
	leftDown        = 0x201
	rightDown       = 0x204
	middleDown      = 0x207
	verticalWheel   = 0x20a
	horizontalWheel = 0x20e
)

func (e *pointerEvents) observe(msg uint32, data uint32, at point) {
	var bit int
	switch msg {
	case leftDown:
		bit = 1
	case rightDown:
		bit = 2
	case middleDown:
		bit = 4
	case verticalWheel, horizontalWheel:
		e.scroll(int16(data >> 16))
		return
	default:
		return
	}
	// Only the hook writes presses. The renderer can clear pending at
	// any time. Do not replay an already consumed button in a new chord.
	p := &press{at: at}
	for {
		old := e.pending.Load()
		p.buttons = bit
		if old != nil {
			p.buttons |= old.buttons
		}
		if e.pending.CompareAndSwap(old, p) {
			return
		}
	}
}

func (e *pointerEvents) scroll(delta int16) {
	// Preserve even sub-detent deltas from a precision touchpad.
	if delta != 0 {
		e.wheel.Store(int32(delta))
	}
}

// WM_INPUT has no reliable absolute position for a relative mouse. Merge
// those edges with the observer without overwriting a precise tap.
func (e *pointerEvents) raw(flags, data uint16) {
	if flags&0xc00 != 0 {
		e.scroll(int16(data))
	}
	if flags&1 != 0 {
		e.rawDown |= 1
	}
	if flags&4 != 0 {
		e.rawDown |= 2
	}
	if flags&16 != 0 {
		e.rawDown |= 4
	}
}

// Use the press location for the initial animation sample only. The
// system pointer stays live. Held buttons follow it on subsequent frames.
func (e *pointerEvents) take(live point) (point, int, float64) {
	buttons := e.rawDown
	e.rawDown = 0
	if p := e.pending.Swap(nil); p != nil {
		live = p.at
		buttons |= p.buttons
	}
	return live, buttons, float64(e.wheel.Swap(0))
}

// GetRawInputBuffer returns variable-sized, pointer-aligned RAWINPUT
// blocks. The buffered path is only used with a native 64-bit header.
// Ignore non-mouse blocks without interpreting their payload.
func (e *pointerEvents) batch64(b []byte, count int) {
	for ; count > 0 && len(b) >= 24; count-- {
		size := int(binary.LittleEndian.Uint32(b[4:8]))
		if size < 24 || size > len(b) {
			return
		}
		if size >= 48 && binary.LittleEndian.Uint32(b) == 0 {
			e.raw(binary.LittleEndian.Uint16(b[28:30]), binary.LittleEndian.Uint16(b[30:32]))
		}
		next := (size + 7) &^ 7
		if next > len(b) {
			return
		}
		b = b[next:]
	}
}
