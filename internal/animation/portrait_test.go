package animation

import (
	"image"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestPortrait(t *testing.T) {
	if os.Getenv("MIU_PORTRAIT") == "" {
		t.Skip()
	}
	const n = 320
	out := image.NewRGBA(image.Rect(0, 0, n*4, n*2))
	for i := 0; i < len(out.Pix); i += 4 {
		copy(out.Pix[i:], []byte{235, 235, 235, 255})
	}
	b := make([]byte, n*n*4)
	for i := 0; i < 8; i++ {
		c := example(Golden, "walk", .14+float64(i)*.036)
		c.orientation = facing(float64(i-1) * math.Pi / 6)
		if i == 0 {
			c = example(Golden, "idle", .1)
		}
		render(b, n, c, 0)
		composite(out, b, n, (i%4)*n, (i/4)*n)
	}
	if err := os.MkdirAll("../../dist", 0755); err != nil {
		t.Fatal(err)
	}
	f, e := os.Create("../../dist/golden-portrait.png")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e = png.Encode(f, out); e != nil {
		t.Fatal(e)
	}
}

// A single contact sheet for inspecting silhouettes at cursor size alongside
// the same characters in the large settings preview.
func TestLineup(t *testing.T) {
	if os.Getenv("MIU_LINEUP") == "" {
		t.Skip()
	}
	const n = 240
	out := image.NewRGBA(image.Rect(0, 0, n*5, n*3+96))
	for i := 0; i < len(out.Pix); i += 4 {
		color := []byte{241, 239, 235, 255}
		if i >= 4*5*n*n*2 {
			color = []byte{39, 38, 48, 255}
		}
		copy(out.Pix[i:], color)
	}
	for i, pet := range []Species{Bobtail, Golden, Shorthair, Shiba, Rabbit} {
		for j, action := range []string{"idle", "walk", "sleep", "idle", "walk"} {
			c := example(pet, action, .12)
			if j == 1 {
				c.orientation = facing(.79)
			}
			size, x, y := n, i*n, j*n
			if j >= 3 {
				size, x, y = 96, i*n+24+(j-3)*96, 3*n
			}
			b := make([]byte, size*size*4)
			render(b, size, c, 0)
			composite(out, b, size, x, y)
		}
	}
	if err := os.MkdirAll("../../dist", 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create("../../dist/lineup.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}

// Changing eyelids must not change the silhouette, paint the back of a
// turned head or disappear entirely when downsampled to desktop sizes.
func TestBlinkOnSkull(t *testing.T) {
	for _, pet := range []Species{Bobtail, Golden, Shorthair, Shiba, Rabbit} {
		for _, size := range []int{64, 96, 192} {
			for _, yaw := range []float64{0, math.Pi} {
				c := example(pet, "walk", .1)
				c.orientation = facing(yaw)
				a, b := make([]byte, size*size*4), make([]byte, size*size*4)
				render(a, size, c, 0)
				c.blink = 1
				render(b, size, c, 0)
				changed := 0
				for i := 0; i < len(a); i += 4 {
					if a[i+3] != b[i+3] {
						t.Fatalf("%s: blinking changed alpha at %d", pet, i/4)
					}
					if a[i] != b[i] || a[i+1] != b[i+1] || a[i+2] != b[i+2] {
						changed++
					}
				}
				if yaw == 0 && changed < 10 || yaw == math.Pi && changed != 0 {
					t.Fatalf("%s at %d px, yaw %g, %d changed pixels", pet, size, yaw, changed)
				}
			}
		}
	}
}
