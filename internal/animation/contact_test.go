package animation

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestDesktopContact(t *testing.T) {
	const n = 128
	var buf [4 * n * n]byte
	for _, pt := range [][2]float64{{400, 300}, {1, 1}, {799, 1}, {1, 599}, {799, 599}, {400, 1}, {400, 599}} {
		for _, button := range []int{1, 2, 4} {
			for _, hz := range []int{60, 120} {
				for _, size := range []float64{64, 96, 184, 368} {
					var a Animator
					m := Sample(pt[0], pt[1], 0, 0, 0, 0, 800, 600, 1)
					for i := 0; i < 2*hz; i++ {
						a.Update(m, 1./float64(hz), size, "auto")
					}
					m.buttons = button
					a.Update(m, 1./float64(hz), size, "auto")
					m.buttons = 0
					m.x += 1
					for i := 0; i < hz/10; i++ {
						a.Update(m, 1./float64(hz), size, "auto")
					}
					c := a.c
					if math.Abs(c.hitX-(pt[0]-c.x)*128/size) > .001 || math.Abs(c.hitY-(pt[1]-c.y)*128/size) > .001 || c.reach() < .99 {
						t.Fatal("missed short tap", pt, button, hz, size)
					}
					if size == 96 && hz == 60 {
						a.c.behavior.NoImpact = true
						a.Draw(buf[:], n, 0, false)
						x, y := int(64+c.hitX), int(64+c.hitY)
						if x < 0 || y < 0 || x >= n || y >= n || buf[(y*n+x)*4+3] < 100 {
							t.Errorf("paw missed hotspot %v button %v at %d,%d", pt, button, x, y)
						}
					}
				}
			}
		}
	}
}

func TestContactSheet(t *testing.T) {
	if os.Getenv("MIU_CONTACT") == "" {
		t.Skip()
	}
	const n = 176
	out := image.NewRGBA(image.Rect(0, 0, n*6, n*4))
	for i := 0; i < len(out.Pix); i += 4 {
		copy(out.Pix[i:], []byte{226, 229, 234, 255})
	}
	buf := make([]byte, n*n*4)
	for row, pet := range []Species{Bobtail, Shorthair, Bobtail, Bobtail} {
		for col, frame := range []int{0, 2, 5, 7, 11, 20} {
			var a Animator
			a.Configure(Behavior{Pet: pet})
			m := Sample(400, 300, 0, 0, 0, 0, 800, 600, 1)
			if row == 2 {
				m.x = 1
			}
			if row == 3 {
				m.y = 1
			}
			for i := 0; i < 120; i++ {
				a.Update(m, 1./60, n, "auto")
			}
			m.buttons = 1
			if row == 1 {
				m.buttons = 2
			}
			for i := 0; i <= frame; i++ {
				a.Update(m, 1./60, n, "auto")
				m.buttons = 0
			}
			a.Draw(buf, n, 0, false)
			composite(out, buf, n, col*n, row*n)
			x, y := a.Center()
			for i := -3; i <= 3; i++ {
				for j := -3; j <= 3; j++ {
					if i*i+j*j <= 9 {
						out.SetRGBA(col*n+n/2+int(math.Round(m.x-x))+i, row*n+n/2+int(math.Round(m.y-y))+j, color.RGBA{240, 40, 45, 255})
					}
				}
			}
		}
	}
	f, err := os.Create("../../dist/contact.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}

// Measure the same ankle joints as the motion inspector, including the
// final screen-space correction on a desktop click.
func catAnkles(t *testing.T, c pose) [4]vec {
	t.Helper()
	var joints boneMap
	const n = 64
	renderFrame(make([]byte, 4*n*n), n, c, 0, &joints)
	var legs []bone
	for _, b := range joints {
		if b.color == leftColor || b.color == rightColor {
			legs = append(legs, b)
		}
	}
	if len(legs) != 16 {
		t.Fatalf("expected four leg chains, got %d segments", len(legs))
	}
	return [4]vec{legs[3].from, legs[7].from, legs[11].from, legs[15].from}
}

func TestCatSwat(t *testing.T) {
	for _, pet := range []Species{Bobtail, Shorthair} {
		for _, action := range []string{"tap", "right", "middle"} {
			for _, desktop := range []bool{false, true} {
				ankles := func(seconds float64) [4]vec {
					c := example(pet, action, seconds)
					c.started, c.settle = desktop, 1
					c.hitX, c.hitY = 35, 42
					p := catAnkles(t, c)
					if desktop {
						camera := basis(0).pitch(-.225)
						for i := range p {
							p[i] = camera.local(p[i])
						}
					}
					return p
				}
				start, raised := ankles(0), ankles(2./60)
				down, spring, end := ankles(.1), ankles(.206), ankles(tapDuration)
				for i := 2; i < 4; i++ {
					if action == "tap" && i == 3 || action == "right" && i == 2 {
						if math.Abs(raised[i].y-start[i].y) > 1 {
							t.Fatal("support paw left the ground", pet, action, desktop)
						}
						continue
					}
					if start[i].y-raised[i].y < 19 || down[i].y-spring[i].y < 10 ||
						end[i].y-spring[i].y < 5 || math.Abs(end[i].y-start[i].y) > .01 {
						t.Fatal("missing windup or recovery", pet, action, desktop, start[i], raised[i], down[i], spring[i], end[i])
					}
				}
			}
		}
	}
}
