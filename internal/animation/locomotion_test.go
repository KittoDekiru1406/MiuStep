package animation

import (
	"image"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestLocomotion(t *testing.T) {
	for _, hz := range []int{30, 60, 120, 144} {
		for _, scale := range []float64{1, 1.5, 2} {
			for _, speed := range []float64{1, 110, 370, 1300} {
				var a Animator
				m := Sample(100*scale, 300*scale, 0, 0, 0, 0, 1600*scale, 800*scale, scale)
				dt := 1 / float64(hz)
				step := func(v float64) { m.x += v * dt * scale; a.Update(m, dt, 96*scale, "auto") }
				step(0)
				for i := 0; i < hz/2; i++ {
					step(speed)
				}
				w := a.c.travel
				if math.Abs(w.speed-speed) > .01 || speed == 1 && (w.stalk != 0 || a.c.gait != 0) ||
					speed == 110 && w.stalk < .96 || speed == 370 && (w.stalk > .02 || w.run != 0) ||
					speed == 1300 && w.run < .96 {
					t.Fatalf("speed=%g hz=%d scale=%v weights=%+v", speed, hz, scale, w)
				}
				for i := 0; i < hz/12; i++ {
					step(0)
				}
				if speed == 1300 && a.c.travel.brake < .45 || speed <= 110 && a.c.travel.brake > .02 {
					t.Fatal(hz, speed, a.c.travel)
				}
				for i := 0; i < hz/2; i++ {
					step(0)
				}
				if a.c.travel.brake > .01 || a.c.travel.run > .01 || a.c.gait > .01 {
					t.Fatal("stuck in motion", a.c.travel)
				}
			}
		}
	}
}

func TestBankAndDrag(t *testing.T) {
	for _, dir := range []float64{-1, 1} {
		var a Animator
		for i := 0; i < 120; i++ {
			q := dir * float64(i) * tau / 120
			a.Update(Sample(600-220*math.Cos(q), 550+220*math.Sin(q), 1, 0, 0, 0, 1200, 1100, 1), 1./120, 96, "auto")
		}
		if a.c.travel.bank*dir < .55 || a.c.travel.run < .98 || a.c.hold < .98 {
			t.Fatal(dir, a.c.travel, a.c.hold)
		}
		a.Configure(Behavior{Pet: Bobtail, Still: true})
		a.Update(paceInput(1), 1./120, 96, "auto")
		if a.c.travel != (travel{}) || a.c.gait != 0 {
			t.Fatal("motion in reduced mode")
		}
	}
}

func TestSpeedSheet(t *testing.T) {
	if os.Getenv("MIU_SPEED") == "" {
		t.Skip()
	}
	const n = 176
	times := []float64{.35, .79, .87, .96, 1.25, 1.70, 2.12, 2.74, 3.11, 3.57}
	out := image.NewRGBA(image.Rect(0, 0, n*len(times), n*2))
	buf := make([]byte, n*n*4)
	for row, pet := range []Species{Bobtail, Golden} {
		frames := paceTrace(pet)
		for i, v := range times {
			c := frames[int(math.Round(v*paceHz))]
			if row == 0 {
				t.Logf("%.2f stalk %.2f run %.2f brake %.2f bank %.2f hold %.2f", v, c.travel.stalk, c.travel.run, c.travel.brake, c.travel.bank, c.hold)
			}
			render(buf, n, c, 0)
			for j := 0; j < n*n; j++ {
				k := (row*n+j/n)*out.Stride + 4*(i*n+j%n)
				bg := byte(240 - row*198)
				copy(out.Pix[k:], []byte{bg, bg, bg, 255})
			}
			composite(out, buf, n, i*n, row*n)
		}
	}
	if err := os.MkdirAll("../../dist", 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create("../../dist/speed.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}

func TestCatFootPairs(t *testing.T) {
	for _, pet := range []Species{Bobtail, Shorthair} {
		for _, speed := range []float64{110, 820, 1300} {
			c := pose{behavior: Behavior{Pet: pet}, orientation: facing(.73)}
			for i := 0; i < 60; i++ {
				c.move(speed/120, 0, 1./120)
			}
			c.travel.bank = .65
			for i := 0; i < 8; i++ {
				c.phase = tau * float64(i) / 8
				p := catAnkles(t, c)
				for _, j := range []int{0, 2} {
					delta := basis(c.body).local(p[j].sub(p[j+1]))
					gap := math.Hypot(delta.y, delta.z)
					if speed > 800 && gap > .001 || speed == 110 && gap < 1 {
						t.Fatal("incorrect left/right phasing", pet, speed, i, j, delta)
					}
				}
				if speed > 800 && (i == 2 && p[0].y > p[2].y-8 || i == 6 && p[2].y > p[0].y-8) {
					t.Fatal("fore and hind paws must take turns supporting the body", pet, speed, i, p)
				}
			}
		}
	}
}
