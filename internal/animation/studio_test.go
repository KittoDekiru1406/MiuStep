package animation

import (
	"bytes"
	"testing"
)

func TestLibrary(t *testing.T) {
	const n = 96
	for _, pet := range []Species{Bobtail, Shiba, Rabbit, Shorthair, Golden, Storm} {
		for _, action := range Actions {
			sample := sampler(pet, action)
			var initial []byte
			changed := false
			for i := 0; i < sampleCount(action); i++ {
				buf := make([]byte, n*n*4)
				c := sample(float64(i) / float64(sampleCount(action)))
				render(buf, n, c, 0)
				if i == 0 {
					initial = buf
				} else if !bytes.Equal(initial, buf) {
					changed = true
				}
				for k := 0; k < len(buf); k += 4 {
					if buf[k+3] < max(buf[k], buf[k+1], buf[k+2]) {
						t.Fatalf("alpha %s %s %d", pet, action, i)
					}
				}
				for j := 0; j < n; j++ {
					for _, idx := range []int{j, n*(n-1) + j, n * j, n*j + n - 1} {
						if buf[idx*4+3] != 0 {
							t.Fatalf("clipping %s %s %d", pet, action, i)
						}
					}
				}
			}
			if !changed {
				t.Fatalf("frozen %s %s", pet, action)
			}
		}
	}
}
func TestOptOut(t *testing.T) {
	var a Animator
	a.Configure(Behavior{Pet: Rabbit, NoRoll: true, NoTap: true, NoShake: true})
	m := Sample(400, 300, 1, 1, 0, 0, 800, 600, 1)
	for i := 0; i < 30; i++ {
		m.x = 800 - m.x + 22
		a.Update(m, 1./60, 96, "auto")
	}
	if a.c.tap != 0 || a.c.hold != 0 || a.c.spin != 0 || a.c.dizzy != 0 {
		t.Fatal(a.c)
	}
}

func TestDragApproachesTargetAboveAndBelow(t *testing.T) {
	for _, y := range []float64{100, 300, 540, 597} {
		for _, hz := range []float64{60, 120} {
			var a Animator
			m := Sample(400, y, 0, 0, 0, 0, 800, 600, 1)
			for i := 0; i < int(hz); i++ {
				a.Update(m, 1/hz, 96, "auto")
			}
			start := a.c.aimY
			m.buttons = 1
			a.Update(m, 1/hz, 96, "auto")
			m.x += 6
			for i := 0; i < int(hz); i++ {
				a.Update(m, 1/hz, 96, "auto")
			}
			// At the very last pixels the body must stay visible. Only the
			// paw can extend into the protected bottom margin.
			limit := start * start * .2
			if y == 597 {
				if a.c.y > 600-96*.39+.01 {
					t.Fatal("body left display")
				}
				limit = start*start + .001
			}
			if a.c.hold < .99 || a.c.aimY*start <= 0 || a.c.aimY*start >= limit {
				t.Fatalf("bad grip y=%v hz=%v from %v to %v", y, hz, start, a.c.aimY)
			}
			m.buttons = 0
			for i := 0; i < int(hz); i++ {
				a.Update(m, 1/hz, 96, "auto")
			}
			if a.c.hold > .01 || a.c.drag {
				t.Fatal("stuck")
			}
		}
	}
}
