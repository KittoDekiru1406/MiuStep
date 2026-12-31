package animation

import (
	"image"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestRollTrajectory(t *testing.T) {
	for _, hz := range []int{30, 60, 120, 144} {
		for _, dir := range []float64{-1, 1} {
			var a Animator
			m := Sample(500, 400, 0, dir, 0, 0, 1000, 800, 1)
			dt := 1 / float64(hz)
			angle := 0.
			for i := 0; i <= hz; i++ {
				a.Update(m, dt, 96, "auto")
				m.wheel = 0
				r := a.c.tumble()
				step := arc(r.angle-angle) * dir
				if step < -1e-8 || step > 12.1*dt {
					t.Fatal("discontinuous turn", hz, i, step)
				}
				angle = r.angle
			}
			if a.c.spin != 0 || a.c.queuedRoll != 0 {
				t.Fatal("roll did not stop")
			}
		}
	}
}

func TestRollSheet(t *testing.T) {
	if os.Getenv("MIU_ROLL") == "" {
		t.Skip()
	}
	const n = 158
	out := image.NewRGBA(image.Rect(0, 0, n*10, n*6))
	for i := 0; i < len(out.Pix); i += 4 {
		copy(out.Pix[i:], []byte{228, 228, 228, 255})
	}
	buf := make([]byte, n*n*4)
	for y, pet := range []Species{Bobtail, Golden, Golden, Rabbit, Golden, Golden} {
		for x, tick := range []int{0, 5, 9, 14, 19, 23, 28, 32, 39, 43} {
			c := example(pet, "roll", float64(tick)/60)
			if y == 3 {
				c.orientation = facing(.30)
				c.rollYaw = .30
			}
			var dots boneMap
			if y >= 4 {
				c = example(pet, "shake", .18+.66*float64(x)/9)
			}
			if y == 2 || y == 5 {
				renderFrame(buf, n, c, 0, &dots)
			} else {
				render(buf, n, c, 0)
			}
			composite(out, buf, n, x*n, y*n)
		}
	}
	os.MkdirAll("../../dist", 0755)
	f, err := os.Create("../../dist/roll.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}

func TestRigProjection(t *testing.T) {
	const n = 96
	buf := make([]byte, n*n*4)
	for _, pet := range []Species{Bobtail, Shorthair, Golden, Shiba, Rabbit} {
		for i := 0; i < 48; i++ {
			c := example(pet, "roll", float64(i)/60)
			c.rollYaw = math.Pi * float64(i%8) / 4
			c.orientation = facing(c.rollYaw)
			var b boneMap
			renderFrame(buf, n, c, 0, &b)
			if len(b) < 26 {
				t.Fatalf("missing joints %s %d", pet, len(b))
			}
			for j := 0; j < n; j++ {
				for _, k := range []int{j, n*(n-1) + j, n * j, n*j + n - 1} {
					if buf[k*4+3] > 0 {
						t.Fatalf("clipped %s %d %d", pet, i, k)
					}
				}
			}
		}
	}
}

func TestMotionCues(t *testing.T) {
	for _, mode := range []string{"active", "still", "disabled"} {
		var a Animator
		a.Configure(Behavior{Pet: Golden, Still: mode == "still", NoTap: mode == "disabled", NoRoll: mode == "disabled"})
		m := Sample(200, 180, 0, 1, 0, 0, 1400, 960, 1)
		counts := map[string]int{}
		for i := 0; i < 280; i++ {
			if i == 1 {
				m.wheel = 0
			}
			if i == 115 {
				m.buttons = 1
			}
			if i > 116 && i < 235 {
				m.x += 5
			}
			if i == 175 {
				m.wheel = 1
			}
			if i == 176 {
				m.wheel = 0
			}
			if i == 235 {
				m.buttons = 0
			}
			event, _ := a.Update(m, 1./120, 96, "auto")
			counts[event]++
			if i == 200 && mode == "active" && (a.c.hold < .99 || a.c.spin != 0) {
				t.Fatal("scroll stole drag")
			}
		}
		expected := 0
		if mode == "active" {
			expected = 1
		}
		if counts["tap"] != 1 || counts["roll"] != expected || counts["drag"] != expected || counts["drop"] != expected || a.c.release != 0 {
			t.Fatal(mode, counts)
		}
	}
}

func TestWheelBurst(t *testing.T) {
	var a Animator
	m := Sample(400, 260, 0, 1, 0, 0, 1024, 768, 1)
	rolls := 0
	for i := 0; i < 300; i++ {
		if i == 74 {
			m.wheel = -1
		}
		if i == 93 {
			m.wheel = 0
		}
		event, _ := a.Update(m, 1./120, 96, "auto")
		if event == "roll" {
			rolls++
		}
	}
	if rolls != 2 || a.c.roll != -1 || a.c.spin != 0 {
		t.Fatalf("expected one reversal, got %d rolls ending %+v", rolls, a.c)
	}
}

func TestStudioAngles(t *testing.T) {
	for d := 1; d <= 8; d++ {
		c := example(Golden, "roll", .33)
		view := View{Direction: d, Bones: true}
		view.orient(&c, "roll")
		want := arc(math.Pi - float64(d-1)*math.Pi/4)
		if math.Abs(arc(c.body-want)) > 1e-7 || math.Abs(arc(c.body-c.rollYaw)) > 1e-7 {
			t.Fatal(d, c.body, c.rollYaw)
		}
	}
}
