package animation

import "math"

var heroMetals = [...]paint{{0x578bee, 0x101643}, {0xfaaa30, 0x602318}, {0x33d5bc, 0x0a3948}}

// The split mantle rises behind the shoulders at running speed.
func heroMantle(s *scene, h axes, c pose) {
	for _, side := range []float64{-1, 1} {
		cloth := h.pitch(.16 + c.gait*.45 + .05*math.Sin(c.t*3+side)).roll(side * .12)
		cloth.origin = h.at(side*7, -5, -6)
		s.ball(cloth, 0, 16, -4, 10, 21, 3, paint{0x424b8b, 0x13162d}, 2)
		s.sweep(cloth.at(side*6, 8, -6), cloth.at(side*6, 31, -5), 1.4, .95, brass, 0)
	}
}
func heroHead(s *scene, h axes, armor paint, blink float64) {
	s.ball(h, 0, 0, 0, 19, 18, 16, armor, 2)
	s.ball(h, 0, 2, 5, 17.5, 13.5, 13, suit, 0)
	s.ball(h, 0, -11, 0, 3, 9, 14, brass, 0)
	for _, side := range []float64{-1, 1} {
		s.sweep(h.at(side*15, -3, 1), h.at(side*22, -21, -3), 5, 1, brass, 0)
		s.ball(h, side*16, 2, 1, 5, 8, 8, steel, 0)
		s.sweep(h.at(side*3, 1, 17), h.at(side*12, -3, 14), 2.6*(1-.94*blink), 1.35*(1-.94*blink), arcLight, 0)
		s.sweep(h.at(side*2, 12, 13), h.at(side*13, 6, 13), 3, 2.3, armor, 0)
	}
}
