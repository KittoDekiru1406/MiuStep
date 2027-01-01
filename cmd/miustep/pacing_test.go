package main

import (
	"bytes"
	"fmt"
	"math"
	"miustep/internal/animation"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestPoseClock(t *testing.T) {
	start := time.Unix(100, 0)
	for _, in := range []int{60, 90, 120, 144} {
		for _, rate := range []int{0, 30, 60} {
			var c poseClock
			frames := 0
			for i := 0; i < in*2; i++ {
				at := start.Add(time.Second * time.Duration(i) / time.Duration(in))
				if i%2 == 1 {
					at = at.Add(time.Millisecond)
				}
				if c.due(at, rate, false) {
					frames++
				}
			}
			want := rate * 2
			if rate == 0 {
				want = in * 2
			}
			if frames != want {
				t.Errorf("%d Hz, limit %d: %d poses, want %d", in, rate, frames, want)
			}
		}
	}
	c := poseClock{battery: true, powerCheck: start.Add(time.Hour)}
	if c.frequency("auto", start) != 60 || c.frequency("saver", start) != 30 || c.frequency("smooth", start) != 0 {
		t.Fatal("battery policy")
	}
	c.battery = false
	if c.frequency("auto", start) != 0 || c.frequency("balanced", start) != 60 {
		t.Fatal("AC policy")
	}
}

func TestPositionReuseAndCriticalPoses(t *testing.T) {
	old := preferences.Load()
	t.Cleanup(func() { preferences.Store(old) })
	prefs := defaults
	prefs.Performance = "saver"
	preferences.Store(&prefs)
	var e engine
	step := func(x float64, buttons int, wheel float64) {
		e.last = time.Now().Add(-time.Second / 120)
		data, end := e.frame(animation.Sample(x, 250, buttons, wheel, 0, 0, 1200, 800, 1), 96, 96, 0)
		if end || len(data) != 96*96*4 {
			t.Fatal("lost presentation")
		}
	}
	for i := 0; i < 20; i++ {
		step(400+float64(i), 0, 0)
	}
	e.clock.next = time.Now().Add(time.Second)
	before := e.x
	step(420, 0, 0)
	if !e.moveOnly || e.x == before {
		t.Fatal("did not move existing artwork")
	}
	e.invalidate()
	step(421, 0, 0)
	if e.moveOnly {
		t.Fatal("stale artwork after expose")
	}
	for _, input := range []struct {
		button int
		wheel  float64
	}{{1, 0}, {0, 0}, {0, 1}} {
		e.clock.next = time.Now().Add(time.Second)
		step(423, input.button, input.wheel)
		if e.moveOnly {
			t.Fatal("delayed reaction", input)
		}
	}
}

// A repeatable 96-point ellipse on a 2x display. Feed the same timestamps
// to every mode regardless of how fast the test machine can render.
func BenchmarkPacedMotion(b *testing.B)       { benchmarkMotion(b, 100) }
func BenchmarkTranslucentMotion(b *testing.B) { benchmarkMotion(b, 67) }

func benchmarkMotion(b *testing.B, opacity int) {
	old := preferences.Load()
	b.Cleanup(func() { preferences.Store(old) })
	for _, hz := range []int{60, 120} {
		for _, mode := range []string{"smooth", "balanced", "saver"} {
			b.Run(fmt.Sprintf("%dHz/%s", hz, mode), func(b *testing.B) {
				s := defaults
				s.Performance = mode
				s.Opacity = opacity
				preferences.Store(&s)
				var e engine
				start := time.Now()
				step := func(i int) {
					t := float64(i) / float64(hz) * 3.4
					sample := animation.Sample(450+190*math.Cos(t), 400+170*math.Sin(t), 0, 0, 0, 0, 1440, 900, 1)
					e.frameAt(start.Add(time.Duration(i)*time.Second/time.Duration(hz)), sample, 192, 96, 0)
				}
				for i := 0; i < hz; i++ {
					step(i)
				}
				costs := make([]time.Duration, min(4096, b.N))
				poses := 0
				before := e.frames
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					now := time.Now()
					step(hz + i)
					costs[i%len(costs)] = time.Since(now)
					if !e.moveOnly {
						poses++
					}
				}
				b.StopTimer()
				if e.frames-before != b.N {
					b.Fatal("missed positions")
				}
				slices.Sort(costs)
				b.ReportMetric(float64(poses*hz)/float64(b.N), "poses/s")
				b.ReportMetric(float64(costs[(len(costs)*95-1)/100])/1e6, "p95-ms")
				b.ReportMetric(float64(costs[(len(costs)*99-1)/100])/1e6, "p99-ms")
			})
		}
	}
}

// A press can arrive on any tick between two deadlines. Compare the
// resulting contact artwork with the full-rate renderer at the same time.
func TestContactAtEveryDeadline(t *testing.T) {
	old := preferences.Load()
	t.Cleanup(func() { preferences.Store(old) })
	for _, pet := range []animation.Species{animation.Bobtail, animation.Shorthair, animation.Golden, animation.Shiba, animation.Rabbit, animation.Storm} {
		s := defaults
		s.Pet = pet
		s.Performance = "saver"
		preferences.Store(&s)
		var e engine
		now := time.Now()
		full := make([]byte, 64*64*4)
		for i := 0; i < 240; i++ {
			button := 0
			if i%19 == 18 {
				button = 1 << ((i / 19) % 3)
			}
			wheel := 0.
			if i == 74 || i == 137 {
				wheel = 1
			}
			now = now.Add(time.Second / 120)
			input := animation.Sample(300+float64(i), 300, button, wheel, 0, 0, 1024, 768, 1)
			frame, end := e.frameAt(now, input, 64, 64, 0)
			if end || len(frame) == 0 {
				t.Fatalf("%s: lost position %d", pet, i)
			}
			if button != 0 || wheel != 0 {
				e.actor.Draw(full, 64, 0, false)
				if e.moveOnly || !bytes.Equal(full, frame) {
					t.Fatalf("%s: late or stale contact at %d", pet, i)
				}
			}
		}
	}
}

// Advance eight hours of engine time without moving the host cursor,
// playing audio or changing saved preferences. Native windows and OS
// scheduling still need a separate, real-time endurance run.
func TestEngineDay(t *testing.T) {
	if os.Getenv("MIUSTEP_ENGINE_DAY") != "1" {
		t.Skip("set MIUSTEP_ENGINE_DAY=1 for the extended simulation")
	}
	previous := preferences.Load()
	t.Cleanup(func() { preferences.Store(previous) })
	var e engine
	base := time.Unix(1700000000, 0)
	var firstHeap uint64
	ticks := 0
	for minute := 0; minute < 8*60; minute++ {
		s := defaults
		s.Choose(minute % 6)
		s.Sound = false
		s.Performance = []string{"smooth", "balanced", "saver"}[(minute/6)%3]
		preferences.Store(&s)
		e.invalidate()
		for second := 0; second < 60; second++ {
			hz := 4
			if second < 2 {
				hz = 120
			} else if second < 8 {
				hz = 24
			}
			for i := 0; i < hz; i++ {
				phase := math.Pi * min(1, float64(second)+float64(i)/float64(hz))
				button, wheel := 0, 0.
				if second == 0 && i >= 20 && i <= 52 {
					button = 1
				}
				if second == 0 && i == 100 {
					wheel = 1
				}
				m := animation.Sample(450+190*math.Cos(phase), 400+170*math.Sin(phase), button, wheel, 0, 0, 1440, 900, 1)
				now := base.Add(time.Duration(minute*60+second)*time.Second + time.Duration(i)*time.Second/time.Duration(hz))
				e.paced = hz < 120
				frame, end := e.frameAt(now, m, 192, 96, s.Coat)
				ticks++
				if end || (second == 0 && len(frame) != 192*192*4) || !(e.x >= 0 && e.x <= 1440 && e.y >= 0 && e.y <= 900) {
					t.Fatalf("invalid frame at minute %d second %d tick %d", minute, second, i)
				}
				if second == 0 && (i == 0 || i == 20 || i == 53 || i == 100) && e.moveOnly {
					t.Fatalf("stale reaction at minute %d tick %d", minute, i)
				}
			}
		}
		if e.idle <= napAfter || !e.replayed {
			t.Fatalf("did not return to sleep in minute %d", minute)
		}
		if (minute+1)%60 == 0 {
			runtime.GC()
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			if firstHeap == 0 {
				firstHeap = mem.HeapAlloc
			}
			t.Logf("hour %d ticks=%d submissions=%d live Go heap=%d bytes delta=%+d", (minute+1)/60, ticks, e.frames, mem.HeapAlloc, int64(mem.HeapAlloc)-int64(firstHeap))
		}
	}
}
