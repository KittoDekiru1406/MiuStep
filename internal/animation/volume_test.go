package animation

import (
	"math"
	"slices"
	"strconv"
	"testing"
	"time"
)

// Compare the trimmed raster loop against a full image in local ellipse
// coordinates, including narrow, diagonal limbs crossing image boundaries.
func TestEllipsoidScanlines(t *testing.T) {
	const n = 64
	s := scene{make([]surface, n*n), n, 1, 1.25, basis(0), make([]span, n)}
	for _, shape := range []vec{{30, .1, 0}, {1, 22, 0}, {13, 13, 0}, {7, 15, 0}} {
		for _, center := range []vec{{}, {-24.7, 19, 0}, {28, -27.1, 0}} {
			for i := 0; i < 24; i++ {
				clear(s.skin)
				clear(s.spans)
				a := basis(0).roll(float64(i) * math.Pi / 24)
				a.origin = center
				s.ball(a, 0, 0, 0, shape.x, shape.y, 2, solid(gold), 0)
				for index, pixel := range s.skin {
					x, y := index%n, index/n
					local := a.local(vec{float64(2*x + 1 - n), float64(2*y + 1 - n), 0}.mul(.5 / s.scale))
					u, v := local.x/shape.x, local.y/shape.y
					r2 := u*u + v*v
					if math.Abs(r2-1) > 1e-8 && (pixel.alpha > 0) != (r2 < 1) {
						t.Fatalf("shape %v at %v, angle %d, pixel (%d,%d), r²=%g alpha=%g", shape, center, i, x, y, r2, pixel.alpha)
					}
				}
			}
		}
	}
}

// Geometry in the rear must not paint through a foreground surface,
// even when the drawing order changes.
func TestDepthOrder(t *testing.T) {
	for _, sign := range []float64{-1, 1} {
		s := scene{make([]surface, 33*33), 33, 1, 1, basis(0), make([]span, 33)}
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
			s := scene{make([]surface, 64*64), 64, 1, 1, basis(-yaw * float64(1-j)), make([]span, 64)}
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
			s := scene{make([]surface, 64*64), 64, 1, 1, view, make([]span, 64)}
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

func TestOutlineClipsAtRowEdges(t *testing.T) {
	const n = 192
	pixels := make([]byte, n*n*4)
	p := canvas{pix: pixels, n: n, z: n / 128., scratch: &scratch{mask: make([]byte, n*n), inkRows: make([]span, n)}}
	for _, side := range []int{1, n - 2} {
		clear(pixels)
		pixels[4*((n/2)*n+side)+3] = 255
		p.inkRows[n/2] = span{side, side + 1}
		p.outline()
		if pixels[4*((n/2)*n+side+1)+3] == 0 {
			t.Fatal("missing rim", side)
		}
		for k := 0; k < n*n; k++ {
			if (side == 1 && k%n > n/2 || side == n-2 && k%n < n/2) && pixels[4*k+3] != 0 {
				t.Fatal("rim wrapped to opposite edge", side, k)
			}
		}
	}
}

// Exercise the same deterministic sequence across platforms. Include all
// three sampling grids, the largest Retina size and all built-in characters.
func BenchmarkCursor(b *testing.B) {
	for _, n := range []int{96, 144, 192, 368} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var poses [120]pose
			for i := range poses {
				pet := [...]Species{Bobtail, Shorthair, Shiba, Golden, Rabbit, Storm}[i%6]
				action := [...]string{"turn", "run", "tap", "roll", "sleep"}[(i/6)%5]
				poses[i] = example(pet, action, (float64(i)+.5)/120)
			}
			pixels := make([]byte, 4*n*n)
			render(pixels, n, poses[0], 0)
			costs := make([]time.Duration, min(b.N, 10000))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				start := time.Now()
				render(pixels, n, poses[i%len(poses)], 0)
				if i < len(costs) {
					costs[i] = time.Since(start)
				}
			}
			b.StopTimer()
			slices.Sort(costs)
			b.ReportMetric(float64(costs[(len(costs)*95-1)/100].Nanoseconds())/1e6, "ms/p95")
		})
	}
}

// A portrait, an antialiased cursor and an animation cell can use different
// strides in the same backing store. Clear depth and rim coverage before
// the stride changes, including flat weapon faces and sleep decorations.
func TestScratchReuseAcrossSizes(t *testing.T) {
	var shared scratch
	for _, tc := range []struct {
		n      int
		pet    Species
		action string
	}{
		{384, Storm, "middle"}, {65, Bobtail, "sleep"}, {144, Golden, "roll"},
		{192, Rabbit, "shake"}, {96, Shorthair, "tap"}, {368, Shiba, "turn"},
	} {
		pose := example(tc.pet, tc.action, .35)
		got := make([]byte, 4*tc.n*tc.n)
		shared.render(got, tc.n, pose, 0, nil)
		want := make([]byte, len(got))
		new(scratch).render(want, tc.n, pose, 0, nil)
		if !slices.Equal(got, want) {
			t.Fatalf("stale pixels at %d px (%s)", tc.n, tc.pet)
		}
		for i, p := range shared.skin {
			if p != (surface{}) {
				t.Fatalf("uncleared surface at index %d (%s)", i, tc.pet)
			}
		}
		for i, m := range shared.mask {
			if m != 0 {
				t.Fatalf("uncleared rim at index %d (%s)", i, tc.pet)
			}
		}
	}
}

func TestLocalScanPlane(t *testing.T) {
	for i := 0; i < 72; i++ {
		angle := float64(i) * tau / 72
		camera := basis(angle).pitch(-.225).roll(angle * .75)
		camera.origin = vec{3, 1, -5}
		head := basis(-angle * .3).pitch(.15).roll(-angle)
		head.origin = vec{8, 7, 14}
		plane := camera.relativeTo(head)
		for _, p := range []vec{{}, {-21.5, 13, 2.25}, {14, 3.77, -5.8}, {7, -24, .5}} {
			row := plane.atRow(p.y)
			got := row.sample(p.x, p.z)
			want := head.local(camera.at(p.x, p.y, p.z))
			diff := got.sub(want)
			if diff.dot(diff) > 1e-24 {
				t.Fatalf("at %v, angle %.4f: got %v want %v", p, angle, got, want)
			}
		}
	}
}

func TestSurfaceReplacement(t *testing.T) {
	for _, alpha := range []float32{0, .35, 1} {
		for _, opacity := range []float64{.07, .87, 1} {
			for _, blend := range []float64{0, 1, 3} {
				for _, diff := range []float64{-.1, 0, .5, 1, 2.99, 3, 5} {
					want := surface{4, .3, alpha, cream}
					got := want
					want.merge(4+diff, diff, blend, -.4, opacity, ginger)
					if got.replace(4+diff, diff, blend, -.4, opacity, ginger) && got != want {
						t.Fatalf("alpha %.2f opacity %.2f blend %g diff %g: got %+v want %+v", alpha, opacity, blend, diff, got, want)
					}
				}
			}
		}
	}
}
