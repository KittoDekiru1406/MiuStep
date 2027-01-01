package audio

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
	"time"
)

func TestSound(t *testing.T) {
	for kind := range durations {
		b := wave(kind, 100)
		if string(b[:4]) != "RIFF" || int(binary.LittleEndian.Uint32(b[40:])) != len(b)-44 {
			t.Fatal("WAV")
		}
		peak := 0
		for i := 44; i < len(b); i += 2 {
			v := int(int16(binary.LittleEndian.Uint16(b[i:])))
			peak = max(peak, v, -v)
		}
		if peak < 2000 || peak > 22500 {
			t.Fatal(kind, peak)
		}
		if !bytes.Equal(wave(kind, 0)[44:], make([]byte, len(b)-44)) {
			t.Fatal("mute")
		}
	}
	audio.current = "tap"
	audio.busy = true
	if Play("tap", 30) {
		t.Fatal("overlap")
	}
	audio.busy = false
	audio.until = time.Now().Add(time.Second)
	if Play("tap", 30) {
		t.Fatal("cooldown")
	}
	audio.until = time.Time{}
	audio.current = ""
}

// Optional listening sample. No player is started and the machine volume
// stays untouched. The gaps make the different gestures easy to compare.
func TestMotionSample(t *testing.T) {
	if os.Getenv("MIU_AUDIO") == "" {
		t.Skip()
	}
	var clip []byte
	for _, name := range []string{"meow", "mew", "purr", "bark", "woof", "breath", "chirp", "tap", "roll", "drag", "drop", "stride", "dash", "rattle", "roar", "axe", "hammer", "thunder"} {
		b := wave(name, 75)
		if clip == nil {
			clip = append(clip, b[:44]...)
		}
		if len(clip)%2 != 0 {
			t.Fatal("unaligned PCM", name)
		}
		clip = append(clip, b[44:]...)
		clip = append(clip, make([]byte, 2*(rate/4))...)
	}
	binary.LittleEndian.PutUint32(clip[4:], uint32(len(clip)-8))
	binary.LittleEndian.PutUint32(clip[40:], uint32(len(clip)-44))
	if err := os.MkdirAll("../../dist", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("../../dist/MiuStep-cues.wav", clip, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestPriorityAndMute(t *testing.T) {
	audio.busy = true
	audio.current = "purr"
	audio.until = time.Now().Add(time.Second)
	stopped := false
	audio.stop = func() { stopped = true }
	defer func() {
		audio.busy = false
		audio.current = ""
		audio.next = cue{}
		audio.stop = nil
		audio.until = time.Time{}
	}()
	if !Play("meow", 45) || !stopped || audio.next.kind != "meow" {
		t.Fatal("missing wake-up call")
	}
	if Play("stride", 85) || Play("tap", 90) {
		t.Fatal("movement replaced the call")
	}
	Silence()
	if audio.next.kind != "" {
		t.Fatal("mute left a pending call")
	}
}

func TestCatSyllables(t *testing.T) {
	for _, kind := range []string{"meow", "mew"} {
		pcm := wave(kind, 50)[44:]
		n := len(pcm) / 2
		var peaks [3]int
		for i := 0; i < n; i++ {
			part := 0
			if i*100 >= 45*n {
				part = 1
			}
			if i*100 >= 49*n {
				part = 2
			}
			v := int(int16(binary.LittleEndian.Uint16(pcm[2*i:])))
			peaks[part] = max(peaks[part], v, -v)
		}
		if peaks[0] < 2500 || peaks[1] != 0 || peaks[2] < 2500 {
			t.Fatal(kind, peaks)
		}
	}
}

func TestDesktopClipCache(t *testing.T) {
	var clips clipCache
	tap := cue{"tap", 50}
	first := wave(tap.kind, tap.volume)
	clips.remember(tap, first)
	for _, name := range []string{"dash", "meow", "stride"} {
		clips.remember(cue{name, 50}, wave(name, 50))
	}
	if b := clips.lookup(tap); len(b) == 0 || &b[0] != &first[0] || !bytes.Equal(b, Sample("tap", 50)) {
		t.Fatal("missed identical cue")
	}
	louder := cue{"tap", 90}
	if clips.lookup(louder) != nil {
		t.Fatal("reused wrong gain")
	}
	clips.remember(louder, wave(louder.kind, louder.volume))
	if clips.lookup(tap) != nil || !bytes.Equal(clips.lookup(louder), Sample("tap", 90)) {
		t.Fatal("old gain retained")
	}
	clips.remember(cue{"drop", 50}, wave("drop", 50))
	if clips.lookup(cue{"dash", 50}) != nil || clips.lookup(louder) == nil {
		t.Fatal("wrong eviction order")
	}
	audio.Lock()
	audio.clips = clips
	audio.Unlock()
	Silence()
	audio.Lock()
	defer audio.Unlock()
	for _, clip := range audio.clips {
		if clip.data != nil {
			t.Fatal("mute retained PCM")
		}
	}
}

func BenchmarkDesktopClips(b *testing.B) {
	for _, cached := range []bool{false, true} {
		name := "synthesize"
		if cached {
			name = "reuse"
		}
		b.Run(name, func(b *testing.B) {
			sequence := [...]cue{{"tap", 50}, {"stride", 30}, {"dash", 30}, {"meow", 60}}
			var clips clipCache
			for _, c := range sequence {
				clips.remember(c, wave(c.kind, c.volume))
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c := sequence[i%len(sequence)]
				if cached {
					data := clips.lookup(c)
					if data == nil {
						b.Fatal(c)
					}
					clips.remember(c, data)
				} else {
					if len(wave(c.kind, c.volume)) == 0 {
						b.Fatal(c)
					}
				}
			}
		})
	}
}
