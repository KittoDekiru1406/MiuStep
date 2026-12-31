package audio

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

func output(b []byte) (func() error, func()) {
	proc := syscall.NewLazyDLL("winmm.dll").NewProc("PlaySoundW")
	var pin runtime.Pinner
	pin.Pin(&b[0])
	ok, _, err := proc.Call(uintptr(unsafe.Pointer(&b[0])), 0, 7)
	done := make(chan struct{})
	return func() error {
		defer pin.Unpin()
		if ok == 0 {
			return err
		}
		select {
		case <-done:
		case <-time.After(time.Duration(len(b))*time.Second/(rate*2) + 100*time.Millisecond):
			proc.Call(0, 0, 0)
		}
		return nil
	}, func() { proc.Call(0, 0, 0); close(done); audio.stop = nil }
}
