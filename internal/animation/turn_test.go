package animation

import (
	"image"
	"image/png"
	"os"
	"testing"
)

func TestTurnSheet(t *testing.T) {
	if os.Getenv("MIU_TURN") == "" {
		t.Skip()
	}
	const n = 96
	out := image.NewRGBA(image.Rect(0, 0, 9*n, n*3))
	buf := make([]byte, 4*n*n)
	for y := 0; y < n*3; y++ {
		for x := 0; x < 9*n; x++ {
			v := byte(248)
			if y >= n {
				v = 34
			}
			if y >= 2*n {
				v = byte((x/6+y/4)%2*120 + 75)
			}
			copy(out.Pix[(y*n*9+x)*4:], []byte{v, v, v, 255})
		}
	}
	for i := 0; i < 9; i++ {
		render(buf, n, pose{orientation: facing(1.4 - float64(i)*.35), t: 1, gait: .72, phase: float64(i) * .23}, 0)
		for j := 0; j < 3; j++ {
			composite(out, buf, n, i*n, j*n)
		}
	}
	os.MkdirAll("../../dist", 0755)
	f, err := os.Create("../../dist/turn.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}
