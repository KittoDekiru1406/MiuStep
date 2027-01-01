package animation

import (
	"image"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestDirectionSheet(t *testing.T) {
	if os.Getenv("MIU_ANGLES") == "" {
		t.Skip()
	}
	const n = 168
	out := image.NewRGBA(image.Rect(0, 0, n*8, n*5))
	for i := 0; i < len(out.Pix); i += 4 {
		copy(out.Pix[i:], []byte{233, 233, 233, 255})
	}
	buf := make([]byte, 4*n*n)
	for j, pet := range []Species{Bobtail, Golden, Shorthair, Shiba, Rabbit} {
		for i := 0; i < 8; i++ {
			c := example(pet, "walk", .2)
			c.orientation = facing(math.Pi * float64(i) / 4)
			render(buf, n, c, 0)
			composite(out, buf, n, i*n, j*n)
		}
	}
	if err := os.MkdirAll("../../dist", 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create("../../dist/angles.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}

func TestVelocityHeading(t *testing.T) {
	for _, hz := range []float64{60, 120} {
		for _, position := range []string{"auto", "left", "right"} {
			var a Animator
			m := Sample(900, 550, 0, 0, 0, 0, 1800, 1100, 2)
			a.Update(m, 1/hz, 96, position)
			for _, i := range []int{0, 1, 2, 3, 4, 5, 6, 7, 3, 7, 2, 6} {
				want := float64(i) * tau / 8
				for j := 0; j < int(hz*.6); j++ {
					m.x += math.Sin(want) * 280 / hz
					m.y += math.Cos(want) * 280 / hz
					prev := a.c.body
					a.Update(m, 1/hz, 96, position)
					if math.Abs(arc(a.c.body-prev)) > 18/hz+.0001 {
						t.Fatal("body snapped")
					}
				}
				if math.Abs(arc(want-a.c.body)) > .005 || math.Abs(arc(want-a.c.head)) > .005 {
					t.Fatalf("%v Hz %s: got %f, want %f", hz, position, a.c.body, want)
				}
			}
		}
	}
}

func TestVerySlowTurnAndRearSeam(t *testing.T) {
	o := facing(math.Pi - .05)
	for i := 0; i < 30; i++ {
		o.track(-.2, -3, 1./60, float64(i)/60, 1, false)
		if math.Cos(o.body) > -.95 {
			t.Fatal("went the long way around")
		}
	}
	for i := 0; i < 160; i++ {
		o.track(0, .13, 1./120, .5+float64(i)/120, 1, false)
	}
	if math.Cos(o.body) < .999 {
		t.Fatal("missed very slow travel")
	}
	for i := 0; i < 40; i++ {
		o.track(float64(1-2*(i%2)), 0, 1./120, 1.85+float64(i)/120, 1, false)
	}
	if math.Cos(o.body) < .99 {
		t.Fatal("responded to hand tremor")
	}
}

func TestPawContact(t *testing.T) {
	for _, hz := range []float64{60, 120} {
		for _, button := range []int{1, 2, 4} {
			var a Animator
			m := Sample(420, 280, 0, 0, 0, 0, 900, 600, 1)
			for i := 0; i < int(2*hz); i++ {
				a.Update(m, 1/hz, 96, "auto")
			}
			x, y := a.Center()
			m.buttons = button
			a.Update(m, 1/hz, 96, "auto")
			// A single frame (including macOS' latched mouse-down) must
			// complete the press after release, without moving the target.
			m.buttons = 0
			for i := 0; i < int(.11*hz); i++ {
				a.Update(m, 1/hz, 96, "auto")
			}
			if stamp := a.c.stamp(); stamp.press < .99 || stamp.lift != 0 || a.c.drag {
				t.Fatal(stamp)
			}
			u, v := a.Center()
			if math.Hypot(x-u, y-v) > .01 {
				t.Fatal("stationary click displaced the entire overlay")
			}
			for i := 0; i < int(.4*hz); i++ {
				a.Update(m, 1/hz, 96, "auto")
			}
			if a.c.stamp().press != 0 {
				t.Fatal("paw stuck")
			}
			m.buttons = button
			for i := 0; i < int(hz); i++ {
				m.x = 420 + float64(i%2)
				a.Update(m, 1/hz, 96, "auto")
			}
			if a.c.settle < .99 || a.c.gait > .01 || math.Abs(a.c.body-1.18) > .01 {
				t.Fatalf("press jitter broke the seated pose at %.0f Hz, sit %.2f, gait %.2f", hz, a.c.settle, a.c.gait)
			}
			if a.c.drag || a.c.hold > 0 || a.c.stamp().press < .99 {
				t.Fatal("stationary press turned into drag")
			}
			m.x += 6
			for i := 0; i < int(hz*.3); i++ {
				a.Update(m, 1/hz, 96, "auto")
			}
			if !a.c.drag || a.c.hold < .99 {
				t.Fatal("drag not engaged")
			}
		}
	}
}

func TestRenderedDownstroke(t *testing.T) {
	const n = 128
	buf := make([]byte, n*n*4)
	for _, pet := range []Species{Bobtail, Golden, Shiba, Rabbit, Shorthair} {
		for _, action := range []string{"tap", "right", "middle"} {
			bottom := func(t float64) int {
				render(buf, n, example(pet, action, t), 0)
				for i := n*n - 1; i >= 0; i-- {
					if buf[i*4+3] > 128 {
						return i / n
					}
				}
				return 0
			}
			rest, contact := bottom(0), bottom(.1)
			if contact < rest+4 || bottom(.4) > contact-3 {
				t.Errorf("%s %s: rest %d, contact %d", pet, action, rest, contact)
			}
		}
	}
}

// Exercise the live path, including the change from sitting and repeated
// horizontal reversals. Circles must not trigger the shake gesture.
func TestCircleContinuity(t *testing.T) {
	for _, hz := range []float64{60, 120} {
		for _, period := range []float64{.54, 1, 2.4} {
			for _, sign := range []float64{-1, 1} {
				var a Animator
				var prev, head, offset float64
				for i := -int(2 * hz); i < int(5*hz); i++ {
					now := float64(i) / hz
					angle := sign * tau * max(0, now) / period
					m := Sample(640-68*math.Cos(angle), 440+68*math.Sin(angle), 0, 0, 0, 0, 1280, 880, 1)
					a.Update(m, 1/hz, 96, "auto")
					c := a.c
					if i > 0 && (math.Abs(arc(c.head-head))*hz > 18.01 || math.Abs(arc(c.body-prev))*hz > 15.01 || c.shiver > 0 || c.dizzy > 0) {
						t.Fatalf("interrupted turn at %.3fs: %+v", now, c)
					}
					if now > .7 && (sign*arc(c.body-prev) <= 0 || math.Abs(arc(c.head-c.body)) > .52 || math.Abs(c.offset-offset)*hz > 13) {
						t.Fatalf("discontinuity at %.3fs, %.1fHz period %.2f: %+v", now, hz, period, c)
					}
					prev, head, offset = c.body, c.head, c.offset
				}
			}
		}
	}
}

func TestTurnLoop(t *testing.T) {
	// Body, coat, stride and ear animations must close on the very same
	// pose. A mismatched secondary clock creates a jump every revolution.
	const n = 160
	for _, pet := range []Species{Bobtail, Golden, Shiba, Rabbit, Shorthair} {
		start, end := make([]byte, 4*n*n), make([]byte, 4*n*n)
		render(start, n, example(pet, "turn", 0), 0)
		render(end, n, example(pet, "turn", 1), 0)
		total := 0
		for i, v := range start {
			total += int(math.Abs(float64(v) - float64(end[i])))
		}
		if total > 100 {
			t.Errorf("%s loop boundary changed by %d levels", pet, total)
		}
	}
}

func TestPosePriorityFollowsAngularSpeed(t *testing.T) {
	var a Animator
	a.Configure(Behavior{Pet: Bobtail})
	step := func(x, y float64) {
		a.Update(Sample(x, y, 0, 0, 0, 0, 1400, 900, 1), 1./120, 96, "auto")
	}
	for i := 0; i < 480; i++ {
		angle := float64(i) * 3.4 / 120
		step(450+190*math.Cos(angle), 400+170*math.Sin(angle))
		if i > 120 && a.NeedsFreshPose() {
			t.Fatalf("extra drawing on a gentle arc at %d: body %.3f head %.3f", i, a.c.rotation, a.c.gaze)
		}
	}
	for _, axis := range []float64{0, math.Pi / 2, math.Pi / 4} {
		a = Animator{}
		a.Configure(Behavior{Pet: Bobtail})
		advance := func(distance float64) { step(550+math.Sin(axis)*distance, 400+math.Cos(axis)*distance) }
		for i := 0; i <= 60; i++ {
			advance(3 * float64(i))
		}
		if a.NeedsFreshPose() {
			t.Fatal("constant velocity")
		}
		advance(130)
		if !a.NeedsFreshPose() {
			t.Fatalf("missed rapid reversal at %.2f", axis)
		}
	}
}
