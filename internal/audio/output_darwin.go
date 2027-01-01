package audio

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework AVFoundation
void *cueCreate(const void *, int);
int cuePlayAndWait(void *);
void cueStop(void *);
void cueRelease(void *);
*/
import "C"
import (
	"errors"
	"sync"
	"unsafe"
)

// The native player copies PCM on the audio worker. Only play and stop
// are dispatched to AppKit. Never wait for the main queue under audio.Lock.
func output(b []byte) (func() error, func()) {
	var player unsafe.Pointer
	if len(b) > 0 {
		player = C.cueCreate(unsafe.Pointer(&b[0]), C.int(len(b)))
	}
	failure := errors.New("audio playback failed")
	if player == nil {
		return func() error { return failure }, nil
	}
	var mu sync.Mutex
	return func() error {
			ok := C.cuePlayAndWait(player)
			mu.Lock()
			C.cueRelease(player)
			player = nil
			mu.Unlock()
			if ok == 0 {
				return failure
			}
			return nil
		}, func() {
			mu.Lock()
			if player != nil {
				C.cueStop(player)
			}
			mu.Unlock()
			audio.stop = nil
		}
}
