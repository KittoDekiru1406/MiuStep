package animation

import "math"

// Wide forehead, rounded cheeks, folded ears and an open smiling jaw.
func (s *scene) golden(r skeleton, f coat, t float64) {
	h := r.head
	biscuit := paint{f.iris, pigment(f.fur, 117)}
	s.neckRuff(r, f, biscuit)
	s.ball(h, 0, -1, 0, 21.55, 18.8, 18.2, f.fur, 5)
	s.ball(h, 0, 5, 2, 21.3, 14.4, 15.65, f.fur, 6)
	// Two swept locks break the otherwise round outline of the crown.
	s.sweep(h.at(0, -14, 4), h.at(8.65, -20.8, 5), 5.2, .65, f.fur, 3.7)
	s.sweep(h.at(3, -13.65, 2), h.at(13.4, -18.4, 3.8), 5.5, .65, f.fur, 3.3)
	for _, d := range []float64{-1, 1} {
		a := h
		a.origin = h.at(18.35*d, -11.85, 1.35)
		flick := r.gait * math.Sin(2*r.phase-.77+.35*d)
		a = a.roll(-d * (.09 + .65*r.listen(t, d) + .035*math.Sin(3*t+d) + .13*flick)).pitch(-.06 + .44*r.curl - .21*r.gait - .39*r.follow - .19*r.pull + .16*r.run*math.Sin(r.phase-.65))
		r.joints.chain(earColor, h.origin, a.origin, a.at(3*d, 11, 4), a.at(4*d, 22, 6))
		// The darker, inward fold runs into the shadow below the cheek.
		fold := paint{pigment(f.fur, 175), f.ear}
		ear := paint{pigment(f.fur, 38), f.ear}
		s.ball(a, d, 13.8, 3, 8.55, 14.8, 9.6, fold, 2)
		s.ball(a, d*3.35, 11.1, 4.8, 9.25, 14.65, 8.8, ear, 3.2)
		s.muscle(a.at(1.6*d, 6, 8.55), a.at(5.4*d, 18.3, 9.15), 5.6, 5.8, ear, 3.4)
		s.sweep(a.at(4*d, 8, 5), a.at(11.25*d, 22.5, 6.8), 6.8, .63, ear, 2.6)
		s.sweep(a.at(5*d, 6, 3), a.at(14*d, 16.9, 6), 5.25, .77, ear, 2)
		s.sweep(a.at(-.7*d, 7, 8), a.at(-2.95*d, 23, 8.65), 4.1, .67, fold, 3.25)
	}
	jaw := r.pant(t)
	s.ball(h, 0, 11+3.45*jaw, 12.8, 10, 6.8, 9.2, f.fur, 4)
	s.ball(h, 0, 10.65+3*jaw, 18, 9.2, 1.5+4.9*jaw, 6.5, paint{0x652531, 0x260f1d}, 1)
	for _, d := range []float64{-1, 1} {
		s.sweep(h.at(5*d, 12.9, 19.9), h.at(11.35*d, 8.1, 16.5), 2.36, .6, solid(0x3c1621), 0)
	}
	if jaw > .01 {
		s.ball(h, 0, 14.6+jaw*2.2, 22.6, 4.1, jaw*(4.4+.46*math.Sin(6*t)), 2.85, paint{0xff9492, 0xd34360}, .5)
		s.sweep(h.at(0, 14, 25.3), h.at(0, 14+4*jaw, 25.5), .43, .1, solid(0xe25769), 0)
	}
	// Soft pale muzzle and a small crease separating the two jowls.
	s.ball(h, 0, 5.5, 16, 9.7, 6.8, 7.35, biscuit, 4.5)
	for _, d := range []float64{-1, 1} {
		s.ball(h, 4.65*d, 7.95, 18.5, 7, 5.95, 6.85, biscuit, 2.5)
	}
	nose := paint{0x57342b, 0x1b0e18}
	for _, side := range []float64{-1, 1} {
		for _, pt := range [][3]float64{{5.8, 9.15, 25.19}, {8, 8.3, 24.52}, {7.7, 10.35, 24.28}} {
			s.ball(h, side*pt[0], pt[1], pt[2], .54, .52, .43, solid(0xab5d2b), 0)
		}
	}
	s.ball(h, 0, 5.25, 24.2, 5.87, 3.91, 3.46, nose, 1.5)
	s.ball(h, 0, 6.8, 24.35, 4.44, 3.45, 3.17, nose, 1.8)
	s.ball(h, -.95, 3.78, 27.32, 2.36, .68, .48, solid(0xc0947e), 0)
}

func (s *scene) neckRuff(r skeleton, f coat, creamFur paint) {
	chest := r.head
	chest.origin = along(r.shoulder, r.head.origin, .17)
	chest.origin = chest.origin.sub(chest.forward.mul(9 * r.nap))
	chest.origin.y -= 3 * r.nap
	s.ball(chest, 0, 3, 1.8, 16.6, 18.8, 15.4, f.fur, 5)
	s.ball(chest, 0, 5, 10, 14.35, 13.8, 8.7, creamFur, 3)
	for _, d := range []float64{-1, 1} {
		// Alternate long and short locks so the ruff follows the chest.
		s.sweep(chest.at(10*d, 2, 4), chest.at(19*d, 12, 7), 7, 1.2, f.fur, 4)
		s.sweep(chest.at(8*d, 5, 7), chest.at(15.3*d, 18.8, 8), 7, 1.2, f.fur, 3)
		s.sweep(chest.at(7*d, 3, 12), chest.at(15*d, 11, 13), 6.5, .78, creamFur, 2)
		s.sweep(chest.at(6*d, 6, 12), chest.at(10.6*d, 18, 14), 6.25, .83, creamFur, 2)
	}
	s.sweep(chest.at(0, 8, 12), chest.at(-1.8, 23, 14), 7.35, 1.1, creamFur, 3)
}

// The band is painted in neck coordinates. Its centre sits just below the jaw.
func (r *skeleton) collar(q, neck vec, c paint) paint {
	if r.nap > .65 || q.y < 6 {
		return c
	}
	// The band curves up behind the neck instead of extending across
	// the back when the spine goes horizontal.
	rear := max(0, neck.z-q.z)
	level := .81*neck.y + .39*(q.z-neck.z) - .045*rear*rear
	d := math.Abs(q.y - level)
	rad := q.x*q.x + (q.z-neck.z)*(q.z-neck.z)
	visibility := sat((1250-rad)/180) * sat((q.y-6)/3) * sat((19-math.Abs(q.x))/2) * sat((22-q.z)/2) * (1 - ease(r.nap/.65))
	band := paint{0x6f3220, 0x331721}
	if q.z > 10 {
		dy := q.y - level - 3.1
		tag := q.x*q.x + dy*dy
		if tag < 20 {
			center := tint(0xffef9f, 0xc15c0d, .36+.074*dy+.052*q.x+.022*tag)
			medal := solid(tint(center, 0x9b4e20, (tag-12)*.3))
			c = blendPaint(c, band, visibility*sat(2.4-d))
			return blendPaint(c, medal, visibility*sat((20-tag)/6))
		}
	}
	if d > 2.4 {
		return c
	}
	return blendPaint(c, band, visibility*sat(2.4-d))
}
