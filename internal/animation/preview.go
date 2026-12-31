package animation

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
)

func Preview(path string) {
	const n = 186
	out := image.NewRGBA(image.Rect(0, 0, n*6, n*6))
	for y, pet := range []Species{Bobtail, Shiba, Rabbit, Shorthair, Golden, Storm} {
		for x, act := range []string{"idle", "run", "tap", "roll", "shake", "sleep"} {
			buf := make([]byte, n*n*4)
			render(buf, n, example(pet, act, []float64{.1, .19, .1, .22, .4, .2}[x]), 0)
			composite(out, buf, n, x*n, y*n)
		}
	}
	f, e := os.Create(path)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	if e = png.Encode(f, out); e != nil {
		panic(e)
	}
}
func composite(out *image.RGBA, buf []byte, n, x, y int) {
	// The transparent padding can cross a screen edge while the pet stays visible.
	for j := max(0, -y); j < min(n, out.Rect.Dy()-y); j++ {
		for i := max(0, -x); i < min(n, out.Rect.Dx()-x); i++ {
			ix := 4 * (j*n + i)
			ox := (j+y)*out.Stride + (i+x)*4
			a := int(255 - buf[ix+3])
			for k := 0; k < 3; k++ {
				out.Pix[ox+k] = byte(int(buf[ix+2-k]) + (int(out.Pix[ox+k])*a+127)/255)
			}
			out.Pix[ox+3] = byte(int(buf[ix+3]) + (int(out.Pix[ox+3])*a+127)/255)
		}
	}
}

// Demo compares the same circular input across the five pets, then
// zooms in on left, right and middle button contacts at normal speed.
func Demo() {
	const w, h = 960, 480
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	buf := make([]byte, 384*384*4)
	pets := []Species{Bobtail, Golden, Shorthair, Shiba, Rabbit}
	actors := make([]Animator, len(pets))
	for i, pet := range pets {
		actors[i].Configure(Behavior{Pet: pet})
	}
	for frame := -30; frame < 840; frame++ {
		n, count := 192, len(pets)
		if frame >= 270 {
			n, count = 384, 2
		}
		// A second, closer orbit shows the neck, shoulders and feet together.
		angle := float64(min(frame, 269)) * tau / 240
		angle += float64(max(0, min(180, frame-269))) * tau / 180
		tapFrame := frame - 180
		button := 0
		switch {
		case tapFrame >= 348 && tapFrame < 352:
			button = 1
		case tapFrame >= 411 && tapFrame < 434:
			button = 2
		case tapFrame >= 490 && tapFrame < 526:
			button = 4
		case tapFrame >= 580 && tapFrame < 584 || tapFrame >= 594 && tapFrame < 598:
			button = 1
		}
		input := Sample(800-200*math.Cos(angle), 550+200*math.Sin(angle), button, 0, 0, 0, 1600, 1200, 1)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				v := byte(244 - y/45)
				if x%(w/count) == 0 {
					v = 215
				}
				if x%16 == 0 && y%16 == 0 {
					v -= 12
				}
				i := y*out.Stride + x*4
				copy(out.Pix[i:], []byte{v + 4, v + 2, v - 4, 255})
			}
		}
		for i := 0; i < count; i++ {
			a := &actors[i]
			a.Update(input, 1./60, 96, "auto")
			if frame < 0 {
				continue
			}
			a.Draw(buf[:4*n*n], n, 0, false)
			x, y := (2*i+1)*w/(2*count), h/2
			for j := -n / 20; j <= n/20; j++ {
				for k := -n / 3; k <= n/3; k++ {
					v := float64(k*k*9+j*j*400) / float64(n*n)
					if v < 1 {
						off := (y+n*31/100+j)*out.Stride + (x+k)*4
						for l := 0; l < 3; l++ {
							out.Pix[off+l] -= byte((1 - v) * 26)
						}
					}
				}
			}
			composite(out, buf, n, x-n/2, y-n/2)
		}
		if frame >= 0 {
			if _, err := os.Stdout.Write(out.Pix); err != nil {
				panic(fmt.Sprint(err))
			}
		}
	}
}

// FollowDemo plays a synthetic path through the desktop input pipeline.
// The marker is drawn at the input point, independently of the animated pose.
func FollowDemo(pet Species) {
	const w, h, n = 960, 480, 304
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := image.NewRGBA(out.Rect)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			k := y*bg.Stride + 4*x
			v := byte(242 - y/68)
			if x%18 == 0 && y%18 == 0 {
				v -= 14
			}
			copy(bg.Pix[k:], []byte{v, v, v, 255})
		}
	}
	buf := make([]byte, n*n*4)
	var a Animator
	a.Configure(Behavior{Pet: pet})
	for i := -120; i < 780; i++ {
		t := float64(i) / 60
		x := 432 + 310*ease((t-.5)/1.25) - 430*ease((t-2.64)/1.1) + 220*ease((t-5.1)/.48)
		y := 304 - 64*ease((t-.5)/1.1) + 62*ease((t-2.6)/1.1)
		if t >= 4.5 && t < 5.1 {
			x += 50 * math.Sin((t-4.5)*tau*5)
		}
		if t > 11.9 {
			x += 195 * ease((t-11.9)/.8)
		}
		button, wheel := 0, 0.
		if i >= 113 && i < 117 || i >= 150 && i < 220 {
			button = 1
		}
		if i == 238 {
			wheel = 1
		}
		a.Update(Sample(x, y, button, wheel, 0, 0, w, h, 1), 1./60, n, "auto")
		if i < 0 {
			continue
		}
		a.Draw(buf, n, 0, false)
		cx, cy := a.Center()
		copy(out.Pix, bg.Pix)
		composite(out, buf, n, int(cx)-n/2, int(cy)-n/2)
		demoMarker(out, x, y, button)
		if _, err := os.Stdout.Write(out.Pix); err != nil {
			panic(err)
		}
	}
}

func demoMarker(out *image.RGBA, x, y float64, button int) {
	for j := -12; j <= 12; j++ {
		for k := -12; k <= 12; k++ {
			d := math.Hypot(float64(k), float64(j))
			if d > 11 {
				continue
			}
			col := dark
			if d < 9 {
				col = white
			}
			if d < 6 {
				col = gold
				if button != 0 {
					col = dark
				}
			}
			off := (int(y)+j)*out.Stride + (int(x)+k)*4
			copy(out.Pix[off:], []byte{byte(col >> 16), byte(col >> 8), byte(col), 255})
		}
	}
}

// SpeedDemo shows one trace in real time, then the same frames at half speed.
func SpeedDemo() {
	const w, h, n = 960, 480, 158
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := image.NewRGBA(out.Rect)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := byte(242)
			if y >= h/2 {
				v = 48
			}
			if x%20 == 0 && y%20 == 0 {
				v -= 14
			}
			copy(bg.Pix[y*bg.Stride+x*4:], []byte{v, v, v, 255})
		}
	}
	traces := [][4 * paceHz]pose{paceTrace(Bobtail), paceTrace(Golden)}
	buf := make([]byte, n*n*4)
	for _, stride := range []int{2, 1} {
		for i := 0; i < len(traces[0]); i += stride {
			copy(out.Pix, bg.Pix)
			m := paceInput(float64(i) / paceHz)
			for row := range traces {
				c := traces[row][i]
				render(buf, n, c, 0)
				offset := row * h / 2
				composite(out, buf, n, int(math.Round(c.x))-n/2, offset+int(math.Round(c.y))-n/2)
				demoMarker(out, m.x, m.y+float64(offset), m.buttons)
			}
			if _, err := os.Stdout.Write(out.Pix); err != nil {
				panic(err)
			}
		}
	}
}

// RollDemo compares the rendered silhouette with the very same joint
// positions. The second pass faces the camera and the last rolls backwards.
func RollDemo() {
	const n = 320
	out := image.NewRGBA(image.Rect(0, 0, 4*n, n))
	buf := make([]byte, 4*n*n)
	for pass, yaw := range []float64{1.25, .24, -1.3} {
		stride := 1
		if pass == 0 {
			stride = 2
		}
		for i := 0; i < 240; i += stride {
			for y := 0; y < n; y++ {
				for x := 0; x < n*4; x++ {
					gray := byte(238)
					if x/n%2 == 1 {
						gray = 48
					}
					if (x%16 == 0 && y%16 == 0) || x%n == 0 {
						gray -= 14
					}
					copy(out.Pix[y*out.Stride+x*4:], []byte{gray, gray, gray, 255})
				}
			}
			for j, pet := range []Species{Bobtail, Golden} {
				c := example(pet, "roll", float64(i%120)/120)
				c.orientation = facing(yaw)
				c.rollYaw = yaw
				if pass == 2 {
					c.roll = -1
				}
				render(buf, n, c, 0)
				composite(out, buf, n, 2*j*n, 0)
				var joints boneMap
				renderFrame(buf, n, c, 0, &joints)
				composite(out, buf, n, (2*j+1)*n, 0)
			}
			if _, err := os.Stdout.Write(out.Pix); err != nil {
				panic(err)
			}
		}
	}
}
