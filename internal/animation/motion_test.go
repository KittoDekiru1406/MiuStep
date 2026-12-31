package animation

import (
	"math"
	"testing"
)

func TestReactions(t *testing.T) {
	var c pose
	m := Input{x: 640, y: 300, scale: 1, right: 1280, bottom: 720}
	step := func(frames int) {
		for i := 0; i < frames; i++ {
			c.step(m, 1./60, 96)
		}
	}
	step(410)
	if c.t-c.last < 6.1 {
		t.Fatal("nap")
	}
	m.x += 10
	step(1)
	if c.wake <= 0 {
		t.Fatal("wake")
	}
	for _, btn := range []int{1, 2, 4} {
		m.buttons = btn
		step(1)
		if c.tap <= 0 || c.paw != btn {
			t.Fatal("tap")
		}
		step(16)
		if c.drag || c.stamp().press != 1 {
			t.Fatal("a stationary hold must stay down")
		}
		m.x += 5
		step(1)
		if !c.drag {
			t.Fatal("hold")
		}
		m.buttons = 0
		step(1)
		if c.drag {
			t.Fatal("release")
		}
	}
	m.wheel = -1
	step(1)
	if c.spin == 0 || c.roll != -1 {
		t.Fatal("roll")
	}
	m.wheel = 0
	step(36)
	for i := 0; i < 6; i++ {
		m.x += math.Pow(-1, float64(i+1)) * 34
		step(3)
	}
	if c.spin != 0 || c.dizzy == 0 {
		t.Fatal("shake")
	}
	step(100)
	if c.dizzy != 0 {
		t.Fatal("recover")
	}
}
func TestDisplays(t *testing.T) {
	for _, x := range []float64{-1599, -1, -700} {
		for _, y := range []float64{-899, -1, -444} {
			var c pose
			for i := 0; i < 120; i++ {
				c.step(Input{x: x, y: y, scale: 2, left: -1600, top: -900}, 1./60, 180)
			}
			if c.x < -1535 || c.x > -65 || c.y < -835 || c.y > -65 {
				t.Fatal(c.x, c.y)
			}
		}
	}
}
func TestAlpha(t *testing.T) {
	const n = 96
	p := make([]byte, n*n*4)
	for i := 0; i < 120; i++ {
		c := pose{t: float64(i) / 60, gait: 1, phase: float64(i) * .3, orientation: facing(1.27), spin: float64(i%33) / 60}
		render(p, n, c, i%3)
		if p[3] != 0 || p[(48*n+48)*4+3] == 0 {
			t.Fatal("bad silhouette")
		}
		for j := 0; j < len(p); j += 4 {
			if max(p[j], p[j+1], p[j+2]) > p[j+3] {
				t.Fatal("not premultiplied")
			}
		}
	}
}
func BenchmarkRetina(b *testing.B) {
	p := make([]byte, 192*192*4)
	for i := 0; i < b.N; i++ {
		render(p, 192, pose{t: 1, gait: 1, phase: float64(i) / 5, orientation: facing(1.27)}, 0)
	}
}

func TestSlowTurn(t *testing.T) {
	m := Input{x: 350, y: 340, right: 800, bottom: 700, scale: 1}
	var c pose
	for i := 0; i < 30; i++ {
		m.x--
		c.step(m, 1./60, 96)
	}
	if c.dir != -1 {
		t.Fatal("slow movement ignored")
	}
	for i := 0; i < 60; i++ {
		m.x += math.Pow(-1, float64(i))
		c.step(m, 1./60, 96)
	}
	if c.dir != -1 || c.dizzy > 0 {
		t.Fatal("tremor mistaken for shake")
	}
}
