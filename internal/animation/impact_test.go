package animation

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

func TestImpactTiming(t *testing.T) {
	for _, hz := range []int{60, 120} {
		for _, button := range []int{1, 2, 4} {
			for _, hold := range []bool{false, true} {
				var a Animator
				m := Sample(500, 300, button, 0, 0, 0, 1200, 800, 1)
				visible := 0
				for i := 0; i <= hz; i++ {
					if !hold && i > 0 {
						m.buttons = 0
					}
					a.Update(m, 1/float64(hz), 96, "auto")
					s := float64(i) / float64(hz)
					if a.c.showImpact() {
						if s < .069 || s > .361 || a.c.paw != button {
							t.Fatal("impact outside contact", s, button)
						}
						visible++
					}
				}
				if visible < hz/4 || visible > hz/3 || a.c.showImpact() {
					t.Fatal(hz, hold, visible)
				}
				if hold && a.c.stamp().press != 1 {
					t.Fatal("accent ended the hold")
				}
			}
		}
	}
}

func TestImpactOptOutAndMarker(t *testing.T) {
	const n = 128
	a, b := make([]byte, 4*n*n), make([]byte, 4*n*n)
	for _, action := range []string{"tap", "right", "middle", "double"} {
		for _, pet := range []Species{Bobtail, Golden, Shiba, Shorthair, Rabbit} {
			c := example(pet, action, .135)
			c.started = true
			c.settle = 1
			c.aimX, c.aimY = 0, 43
			render(a, n, c, 0)
			c.behavior.NoImpact = true
			render(b, n, c, 0)
			changed := 0
			for i := 0; i < n*n; i++ {
				if !bytes.Equal(a[i*4:i*4+4], b[i*4:i*4+4]) {
					x, y := i%n-64, i/n-107
					if x*x+y*y < 144 || b[i*4+3] == 255 {
						t.Fatal("painted over pointer or pet", pet, action)
					}
					changed++
				}
			}
			if changed < 10 {
				t.Fatal("missing rays", pet, action, changed)
			}
			c.behavior.NoImpact = false
			c.impact = 0
			render(a, n, c, 0)
			if !bytes.Equal(a, b) {
				t.Fatal("effect toggle changed pose")
			}
		}
	}
}

func TestImpactPairAndCancel(t *testing.T) {
	for _, mode := range []string{"double", "far", "late", "drag", "other", "off", "still", "noTap"} {
		var a Animator
		m := Sample(500, 300, 1, 0, 0, 0, 1200, 800, 1)
		step := func(frames int) {
			for i := 0; i < frames; i++ {
				a.Update(m, 1./60, 96, "auto")
			}
		}
		step(1)
		if mode == "drag" {
			m.x += 5
			step(6)
			if a.c.showImpact() {
				t.Fatal("drag")
			}
			m.x -= 5
		}
		m.buttons = 0
		step(9)
		m.buttons = 1
		switch mode {
		case "late":
			m.buttons = 0
			step(18)
			m.buttons = 1
		case "far":
			m.x += 9
		case "other":
			m.buttons = 2
		case "off":
			a.Configure(Behavior{NoImpact: true})
		case "still":
			a.Configure(Behavior{Still: true})
		case "noTap":
			a.Configure(Behavior{NoTap: true})
		}
		step(8)
		if mode == "off" || mode == "still" || mode == "noTap" {
			if a.c.showImpact() || mode == "off" && a.c.stamp().press < .99 {
				t.Fatal(mode)
			}
		} else if a.c.paired != (mode == "double") || !a.c.showImpact() {
			t.Fatal(mode, a.c.paired)
		}
	}
}

func TestLiveRestSequence(t *testing.T) {
	var a Animator
	m := Sample(500, 300, 0, 0, 0, 0, 1200, 800, 1)
	var peak restPose
	for i := 0; i < 420; i++ {
		a.Update(m, 1./60, 96, "auto")
		r := a.c.resting
		peak.tilt = max(peak.tilt, r.tilt)
		peak.doze = max(peak.doze, r.doze)
		peak.lie = max(peak.lie, r.lie)
	}
	if peak.tilt < .95 || peak.doze < .95 || peak.lie < .95 {
		t.Fatal(peak)
	}
	m.x += 4
	for i := 0; i < 61; i++ {
		a.Update(m, 1./60, 96, "auto")
		r := a.c.resting
		peak.voice = max(peak.voice, r.voice)
		peak.stretch = max(peak.stretch, r.stretch)
	}
	if peak.voice < .95 || peak.stretch < .95 || a.c.resting.stretch > .01 {
		t.Fatal(peak)
	}
}

func TestImpactSheet(t *testing.T) {
	if os.Getenv("MIU_IMPACT") == "" {
		t.Skip()
	}
	const n = 208
	out := image.NewRGBA(image.Rect(0, 0, n*6, n*4))
	for i := 0; i < len(out.Pix); i += 4 {
		col := []byte{245, 244, 241, 255}
		if (i/out.Stride/n)%2 == 1 {
			col = []byte{44, 43, 49, 255}
		}
		copy(out.Pix[i:], col)
	}
	buf := make([]byte, n*n*4)
	for j, pet := range []Species{Bobtail, Golden, Bobtail, Golden} {
		for i, u := range []float64{.028, .086, .135, .185, .236, .36} {
			act := "tap"
			if j >= 2 {
				act = []string{"double", "tilt", "doze", "lie", "stretch", "voice"}[i]
				u = []float64{.37, .44, .77, .87, .5, .41}[i]
			}
			render(buf, n, example(pet, act, u), 0)
			composite(out, buf, n, i*n, j*n)
		}
	}
	if err := os.MkdirAll("../../dist", 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create("../../dist/impact.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}
