package audio

import (
	"encoding/binary"
	"math"
	"sync"
	"time"
)

const tau = 2 * math.Pi

func ease(v float64) float64 { x := max(0, min(1, v)); return x * x * (3 - 2*x) }
func Failed() bool           { audio.Lock(); defer audio.Unlock(); return audio.failed }

const rate = 22050

// Monophonic, original PCM. The voice changes pitch and vowel during the call.
var durations = map[string]float64{"stride": .20, "dash": .25, "rattle": .34, "thunder": .49, "roll": .36, "drag": .15, "drop": .105, "meow": .96, "mew": .78, "roar": .62, "hammer": .48, "axe": .38, "purr": 1.16, "tap": .096, "bark": .39, "woof": .31, "chirp": .27, "breath": 1.1}

// Sample renders the same PCM as the desktop without occupying its player.
func Sample(kind string, volume int) []byte { return wave(kind, max(0, min(100, volume))) }
func wave(kind string, volume int) []byte {
	duration := durations[kind]
	n := int(duration * rate)
	if n == 0 {
		return nil
	}
	// Mono PCM16 has a fixed 44-byte WAV header. Fill the exact-size
	// output directly, including for uncached preview requests.
	w := make([]byte, 44+2*n)
	copy(w, "RIFF")
	binary.LittleEndian.PutUint32(w[4:], uint32(len(w)-8))
	copy(w[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(w[16:], 16)
	binary.LittleEndian.PutUint16(w[20:], 1) // PCM
	binary.LittleEndian.PutUint16(w[22:], 1) // one channel
	binary.LittleEndian.PutUint32(w[24:], rate)
	binary.LittleEndian.PutUint32(w[28:], 2*rate)
	binary.LittleEndian.PutUint16(w[32:], 2)
	binary.LittleEndian.PutUint16(w[34:], 16)
	copy(w[36:], "data")
	binary.LittleEndian.PutUint32(w[40:], uint32(2*n))
	synth := instrument{seed: 41}
	attack := .009
	if kind == "tap" || kind == "drop" {
		attack = .0025
	}
	for i := 0; i < n; i++ {
		t := float64(i) / rate
		u := t / duration
		v := synth.sample(kind, t, u)
		amp := ease(t/attack) * ease((1-u)*5) * float64(volume) * 220
		v = max(-1, min(1, v))
		pcm := int16(v * amp)
		binary.LittleEndian.PutUint16(w[44+2*i:], uint16(pcm))
	}
	return w
}

// The device is monophonic. Keep at most one replacement cue while the
// previous output is stopping. Never build a backlog of footsteps.
type cue struct {
	kind   string
	volume int
}

// Only the desktop player uses this cache. Sample returns a separate,
// writable slice. Keep one level per sound and cap the retained PCM at
// four clips, even when the volume slider changes continuously.
type clipCache [4]struct {
	cue
	data []byte
}

func (clips *clipCache) lookup(c cue) []byte {
	for i := range clips {
		if clips[i].cue == c {
			return clips[i].data
		}
	}
	return nil
}

func (clips *clipCache) remember(c cue, data []byte) {
	i := 0
	for i < len(clips)-1 && clips[i].kind != c.kind {
		i++
	}
	copy(clips[1:i+1], clips[:i])
	clips[0].cue, clips[0].data = c, data
}

func priority(kind string) int {
	switch kind {
	case "meow", "mew", "woof", "bark", "chirp", "roar", "thunder":
		return 3
	case "axe", "hammer":
		return 2
	case "tap", "drop":
		return 1
	}
	return 0
}

var audio struct {
	sync.Mutex
	busy    bool
	until   time.Time
	stop    func()
	failed  bool
	current string
	next    cue
	clips   clipCache
}

func Silence() {
	audio.Lock()
	defer audio.Unlock()
	audio.next = cue{}
	audio.clips = clipCache{}
	if audio.stop != nil {
		audio.stop()
	}
}
func Play(kind string, volume int) bool {
	audio.Lock()
	defer audio.Unlock()
	if volume <= 0 || volume > 100 || durations[kind] == 0 {
		return false
	}
	rank := priority(kind)
	if audio.busy {
		if audio.current == "" || rank <= max(priority(audio.current), priority(audio.next.kind)) {
			return false
		}
		audio.next = cue{kind, volume}
		if audio.stop != nil {
			audio.stop()
		}
		return true
	}
	if time.Now().Before(audio.until) && rank <= priority(audio.current) {
		return false
	}
	start(cue{kind, volume})
	return true
}

// Called under the player lock. Go synthesis and OS player startup happen
// on the worker. Cancel both sides of the unlocked device startup window.
func start(c cue) {
	audio.busy = true
	audio.current = c.kind
	cooldown := 280 * time.Millisecond
	if c.kind == "tap" || c.kind == "drop" {
		cooldown = 130 * time.Millisecond
	}
	audio.until = time.Now().Add(cooldown)
	canceled := false
	audio.stop = func() { canceled = true }
	cached := audio.clips.lookup(c)
	go func() {
		b := cached
		if b == nil {
			b = wave(c.kind, c.volume)
		}
		audio.Lock()
		if canceled {
			finish()
			audio.Unlock()
			return
		}
		audio.clips.remember(c, b)
		audio.Unlock()
		wait, cancel := output(b)
		audio.Lock()
		audio.stop = cancel
		if canceled && cancel != nil {
			cancel()
		}
		audio.Unlock()
		err := wait()
		audio.Lock()
		audio.failed = err != nil
		finish()
		audio.Unlock()
	}()
}

func finish() {
	audio.busy = false
	audio.stop = nil
	if audio.next.kind != "" {
		next := audio.next
		audio.next = cue{}
		start(next)
	}
}
