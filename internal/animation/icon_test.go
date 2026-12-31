package animation

import (
	"image"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestIcon(t *testing.T) {
	if os.Getenv("MIU_ICON") == "" {
		t.Skip()
	}
	const n = 1024
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx := max(0, math.Abs(float64(x)-512)-247)
			dy := max(0, math.Abs(float64(y)-512)-247)
			if dx*dx+dy*dy < 190*190 {
				i := (y*n + x) * 4
				copy(out.Pix[i:], []byte{255, byte(214 - y*59/n), byte(118 + y*12/n), 255})
			}
		}
	}
	p := make([]byte, 4*n*n)
	render(p, n, pose{t: 3, orientation: facing(1.27), paw: 1, tap: .17, last: 3}, 0)
	composite(out, p, n, 0, 0)
	f, err := os.Create("../../dist/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}
