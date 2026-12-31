package animation

import (
	"math"
	"testing"
)

// Geometry in the rear must not paint through a foreground surface,
// even when the drawing order changes.
func TestDepthOrder(t *testing.T) {
	for _, sign := range []float64{-1, 1} {
		s := scene{make([]surface, 33*33), 33, 1, 1, basis(0)}
		for _, z := range []float64{-sign * 8, sign * 8} {
			color := dark
			if z > 0 {
				color = gold
			}
			s.ball(basis(0), 0, 0, z, 6, 5, 4, solid(color), 0)
		}
		v := s.skin[16*33+16]
		if v.z != 12 || v.alpha != 1 || v.color.light != gold {
			t.Fatal(v)
		}
	}
}

// A rotation of the camera should be equivalent to the inverse rotation
// of the entire model, down to the projected depth and lighting.
func TestProjection(t *testing.T) {
	for i := 0; i < 72; i++ {
		yaw := float64(i) * tau / 72
		var reference []surface
		for j := 0; j < 2; j++ {
			a := basis(yaw * float64(j)).pitch(-.25)
			s := scene{make([]surface, 64*64), 64, 1, 1, basis(-yaw * float64(1-j))}
			s.ball(a, 3, 1, 4, 9, 8, 12, cream, 0)
			s.sweep(a.at(-5, 2, 3), a.at(-8, 16, -4), 5, 2, ginger, 3)
			if j == 0 {
				reference = s.skin
				continue
			}
			for k, v := range s.skin {
				w := reference[k]
				if math.Abs(float64(v.z-w.z)) > .001 || math.Abs(float64(v.light-w.light)) > .001 || v.color != w.color {
					t.Fatalf("different view at %d, pixel %d: %+v %+v", i, k, w, v)
				}
			}
		}
	}
}

func TestSmallOrbit(t *testing.T) {
	for _, hz := range []float64{60, 120} {
		var a Animator
		for i := 0; i < int(3*hz); i++ {
			angle := float64(i) * tau / (hz * .56)
			m := Sample(600-5.5*math.Cos(angle), 400+5.5*math.Sin(angle), 0, 0, 0, 0, 1200, 800, 1)
			a.Update(m, 1/hz, 96, "auto")
			if a.c.shiver > 0 || a.c.dizzy > 0 {
				t.Fatalf("tiny circle triggered shake at %.0f Hz", hz)
			}
		}
	}
}

func BenchmarkGoldenOrbit(b *testing.B) {
	const n = 192
	buf := make([]byte, n*n*4)
	for i := 0; i < b.N; i++ {
		render(buf, n, example(Golden, "turn", float64(i%120)/120), 0)
	}
}

// Hold the gait fixed so a sudden layer change cannot hide behind a step.
// Measure both total silhouette area and the colour change at each angle.
func TestOrbitSilhouette(t *testing.T) {
	const n = 96
	for _, pet := range []Species{Bobtail, Shorthair, Shiba, Rabbit, Golden} {
		buf, prev := make([]byte, 4*n*n), make([]byte, 4*n*n)
		var area, peak, total int
		for i := 0; i <= 180; i++ {
			c := example(pet, "walk", .23)
			c.orientation = facing(float64(i) * tau / 180)
			render(buf, n, c, 0)
			next, change := 0, 0
			for j, b := range buf {
				if j%4 == 3 {
					next += int(b)
				}
				change += int(math.Abs(float64(b) - float64(prev[j])))
			}
			if i > 0 {
				peak = max(peak, change)
				total += change
				if math.Abs(float64(area-next)) > float64(area)*.075 {
					t.Fatalf("%s sudden change in visible area at %d degrees", pet, i*2)
				}
			}
			area = next
			buf, prev = prev, buf
		}
		t.Logf("%s peak/mean pixel change %.2f", pet, float64(peak*180)/float64(total))
		if peak*180 > 3*total {
			t.Fatalf("%s visible jump", pet)
		}
	}
}

func TestDragReversal(t *testing.T) {
	for i := 0; i < 72; i++ {
		a := basis(tau * float64(i) / 72)
		anchor := a.at(8, 0, 15)
		planted := a.at(9, 30, 18)
		for j := -80.; j <= 80; j++ {
			target := anchor.add(a.forward.mul(j))
			foot := reachPaw(anchor, planted, target, a.forward, 1)
			v := foot.sub(anchor)
			if v.dot(v) > 34*34+.001 || j <= -10 && foot != planted || j == 22 && foot.sub(target).dot(foot.sub(target)) > .001 {
				t.Fatalf("heading %d target %g, paw %+v", i, j, foot)
			}
		}
	}
}

// Translating both the model and the camera must leave the projected shape
// unchanged. A radius is a direction, not a point in the translated frame.
func TestRollCameraTranslation(t *testing.T) {
	for _, angle := range []float64{0, .86, 1.5, 3.14, 4.8} {
		cam := somersault{angle: angle, axis: 1.16, flight: .75, tuck: .88}.camera(basis(0).pitch(-.225))
		var reference []surface
		for _, offset := range []vec{{}, {3, -7, 2}} {
			view := cam
			view.origin = view.origin.add(offset)
			a := basis(.13).pitch(.85)
			a.origin = offset
			s := scene{make([]surface, 64*64), 64, 1, 1, view}
			s.ball(a, 1, 3, 2, 9, 11, 14, cream, 0)
			if reference == nil {
				reference = s.skin
				continue
			}
			for k, v := range s.skin {
				w := reference[k]
				if math.Abs(float64(v.alpha-w.alpha)) > .001 || math.Abs(float64(v.z-w.z)) > .001 || math.Abs(float64(v.light-w.light)) > .001 {
					t.Fatal("deformed by translation", angle, k)
				}
			}
		}
	}
}
