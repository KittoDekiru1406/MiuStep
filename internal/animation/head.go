package animation

import "math"

// An ear listens briefly, followed by a smaller recoil. Offset the
// other ear instead of rocking both against the skull in phase.
func (r skeleton) listen(t, side float64) float64 {
	x := math.Sin(3*t + side*.94)
	return (1 - r.tuck) * (1 - r.gait) * (.24*ease((x-.92)/.08) - .055*ease((x-.74)/.18))
}
func (r skeleton) pant(t float64) float64 {
	return (1 - r.nap) * (1 - .55*r.curl) * (.84 + .12*math.Sin(6*t) + .13*r.gait*math.Sin(2*r.phase-.6) + .5*r.voice)
}

func (s *scene) face(r skeleton, pet Species, f coat, t float64) {
	h := r.head
	if pet == Golden {
		s.golden(r, f, t)
		return
	}
	rabbit, dog := pet == Rabbit, pet == Shiba
	width, cheekWidth, earX, flare := 21.2, 21.2, 13.4, .16
	if pet.feline() {
		width, cheekWidth, earX, flare = 18.9, 17.65, 10.7, .095
	}
	s.ball(h, 0, 0, 0, width, 18.5, 18.5, f.fur, 6)
	s.ball(h, 0, 5, 3, cheekWidth, 14.4, 16.1, f.fur, 6)
	for _, side := range []float64{-1, 1} {
		ear := f.fur
		if pet == Bobtail {
			ear = coal
			if side > 0 {
				ear = ginger
			}
		}
		a := h
		a.origin = h.at(earX*side, -10, -1)
		a = a.pitch(-.52*r.curl - .31*r.follow - .18*r.pull).roll(side * (flare + r.listen(t, side) + .06*math.Sin(3*t+side) + .09*r.gait*math.Sin(2*r.phase+side)))
		if rabbit {
			a = a.roll(side * (.265 + .45*r.nap + .255*side + .12*side*math.Sin(t*3))).pitch(-.19 - .44*r.gait)
			r.joints.chain(earColor, h.origin, a.origin, a.at(0, -13, 0), a.at(0, -26, 0))
			s.ball(a, 0, -13, 0, 6.8, 17, 4.9, ear, 3)
			s.ball(a, 0, -14, 3.45, 3.6, 13.6, 2, paint{0xffd8c3, f.ear}, 0)
		} else {
			height, base, tip := 15.2, 7.7, 1.48
			if pet == Shorthair {
				height = 16.35
			}
			if dog {
				height, base, tip = 13, 10, 1.85
			}
			r.joints.chain(earColor, h.origin, a.origin, a.at(0, -height, 0))
			// Calico patches already extend into the ear. A cream material
			// blend here would leave a light seam between two dark surfaces.
			seam := 3.5
			if pet == Bobtail {
				seam = 0
			}
			s.sweep(a.origin, a.at(0, -height, 0), base, tip, ear, seam)
			s.sweep(a.at(0, 0, .735*base), a.at(0, -height*.78, .35*base), .59*base, .07*base, paint{f.ear, pigment(ear, 200)}, .65)
		}
	}
	if dog {
		s.ball(h, 0, 9.25, 15, 12.4, 8.4, 8, cream, 3)
		for _, side := range []float64{-1, 1} {
			s.ball(h, side*8.7, 10.5, 11.3, 8.5, 7.4, 6.4, cream, 3)
		}
		s.ball(h, 0, 6, 22, 4, 2.9, 2.5, solid(dark), 0)
		jaw := r.pant(t)
		s.ball(h, 0, 11.5+.8*jaw, 20, 6.3, .65+2.5*jaw, 2.8, solid(dark), .5)
		if r.nap < .98 {
			s.ball(h, 0, 12.7+1.9*jaw, 21, 3.23, 3.35*jaw, 2.1, paint{0xff9f96, 0xe84e6f}, 0)
		}
		return
	}
	cheek := cream
	if pet == Shorthair {
		cheek = f.fur
	}
	for _, d := range []float64{-1, 1} {
		s.ball(h, d*3.1, 10.4, 15.3, 5.7, 4.8, 4.2, cheek, 2)
	}
	if r.voice > .01 {
		v := r.voice
		s.ball(h, 0, 11.8+1.45*v, 19.3, 3.65*v, 4.65*v, 1.56*v, solid(0x421a29), 0)
		s.ball(h, 0, 12+3*v, 20.6, 2.15*v, 1.76*v, .63*v, solid(0xff858f), 0)
	}
	sniff := .16 * math.Sin(6*t) * (1 - r.nap)
	if rabbit {
		sniff *= 2.35
	}
	s.ball(h, 0, 8.35+sniff, 19.9, 2.45, 1.68, 1.63, paint{0xffaaa1, 0xba475a}, 0)
	for _, side := range []float64{-1, 1} {
		s.sweep(h.at(0, 11.1, 19.12), h.at(1.95*side, 12, 19.45), .58, .56, solid(0x602d35), 0)
		s.sweep(h.at(1.95*side, 12, 19.45), h.at(3.6*side, 11, 19.17), .56, .35, solid(0x602d35), 0)
	}
}
