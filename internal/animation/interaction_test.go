package animation

import (
	"image"
	"math"
	"testing"
)

// Desktop events can arrive during wake-up, a turn or another gesture.
// Exercise combinations that the isolated thumbnails never contain.
func TestOverlappingGestures(t *testing.T) {
	for _, pet := range []Species{Golden, Shorthair, Bobtail, Shiba, Rabbit} {
		var a Animator
		a.Configure(Behavior{Pet: pet})
		const n = 64
		buf := make([]byte, n*n*4)
		for i := 0; i < 540; i++ {
			f := float64(i)
			m := Sample(600+390*math.Sin(f*.079), 420+320*math.Cos(f*.08), 0, 0, 0, 0, 1200, 840, 1)
			if i%83 < 10 {
				m.buttons = 1 << (i / 83 % 3)
			}
			if i%115 == 9 {
				m.wheel = 1
			}
			if i%160 < 32 {
				m.x = 600 + 55*math.Sin(f*.9)
			}
			if i == 0 {
				a.Update(m, 1./60, n, "auto")
				a.c.last = -7
			}
			a.Update(m, 1./60, n, "auto")
			a.Draw(buf, n, 0, false)
			for j := 0; j < n; j++ {
				for _, k := range []int{j, n*(n-1) + j, n * j, n*j + n - 1} {
					if buf[4*k+3] > 0 {
						t.Errorf("clipped %s at %d edge %d", pet, i, k)
						goto next
					}
				}
			}
		}
	next:
	}
}

func TestOffscreenPadding(t *testing.T) {
	src := make([]byte, 4*4*4)
	for i := 0; i < len(src); i += 4 {
		src[i+2], src[i+3] = 255, 255
	}
	for _, offset := range []int{-2, 2} {
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		composite(dst, src, 4, offset, offset)
		red := 0
		for i := 0; i < len(dst.Pix); i += 4 {
			if dst.Pix[i] == 255 {
				red++
			}
		}
		if red != 4 {
			t.Fatal(red)
		}
	}
}
