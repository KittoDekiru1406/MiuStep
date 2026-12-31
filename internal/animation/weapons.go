package animation

import "math"

// The crescent blade is an extruded curved strip. Both cheeks taper into a
// common cutting edge. All faces share the character's depth buffer.
func (s *scene) facet(a, b, c vec, metal paint) {
	a, b, c = s.cameraPoint(a), s.cameraPoint(b), s.cameraPoint(c)
	u, v := b.sub(a), c.sub(a)
	n := u.cross(v)
	if math.Abs(n.z) < 1e-7 {
		return
	}
	light := n.unit().dot(vec{-.39, -.68, .62}) * math.Copysign(1, n.z)
	t, half := s.scale, float64(s.size)/2-.5
	x0, x1 := max(0, int(half+min(a.x, b.x, c.x)*t)), min(s.size, int(half+max(a.x, b.x, c.x)*t)+1)
	y0, y1 := max(0, int(half+min(a.y, b.y, c.y)*t)), min(s.size, int(half+max(a.y, b.y, c.y)*t)+1)
	for j := y0; j < y1; j++ {
		y := (float64(j)-half)/t - a.y
		row := s.skin[j*s.size : (j+1)*s.size]
		for i := x0; i < x1; i++ {
			x := (float64(i)-half)/t - a.x
			r, q := (x*v.y-y*v.x)/n.z, (y*u.x-x*u.y)/n.z
			if r < -1e-7 || q < -1e-7 || r+q > 1.0000001 {
				continue
			}
			z := a.z + r*u.z + q*v.z
			if row[i].alpha == 0 || z > float64(row[i].z) {
				row[i].merge(z, 0, 0, light, 1, metal)
			}
		}
	}
}
func (s *scene) blade(a axes, metal paint) {
	// Across the blade, the inner section is heavy, the cutting edge is thin.
	for _, face := range []float64{-1, 1} {
		var prev [4]vec
		for i := 0; i <= 16; i++ {
			t := float64(i)/8 - 1
			bulge := 1 - t*t
			nodes := [4]vec{
				a.at(-1, face*2.5, t*3.8),
				a.at(-5-2*bulge, face*2.6, t*6.5),
				a.at(-10-4.6*bulge, face*1.85, t*12),
				a.at(-11-6.2*bulge, 0, t*15.6),
			}
			if i > 0 {
				for k, col := range [...]paint{brass, metal, paint{0xfffee6, 0x8c9eb8}} {
					s.facet(prev[k], prev[k+1], nodes[k], col)
					s.facet(nodes[k], prev[k+1], nodes[k+1], col)
				}
			}
			if i == 0 || i == 16 {
				for k := 0; k < 3; k++ {
					x, y := nodes[k], nodes[k+1]
					mid := x.sub(a.down.mul(x.sub(a.origin).dot(a.down)))
					other := y.sub(a.down.mul(y.sub(a.origin).dot(a.down)))
					s.facet(mid, x, y, steel)
					s.facet(mid, other, y, steel)
				}
			}
			prev = nodes
		}
	}
}

func (s *scene) axe(a axes, armor paint) {
	s.sweep(a.at(0, 0, -10), a.at(0, 0, 23), 1.8, 2.35, paint{0x905137, 0x291825}, 0)
	for _, z := range []float64{-10, -7, 8, 11, 22} {
		s.sweep(a.at(0, 0, z), a.at(0, 0, z+1), 2.45, 2.45, brass, 0)
	}
	a.origin = a.at(0, 0, 18)
	s.blade(a, paint{0x9baac2, 0x29314c})
	s.block(a, 4, 3.7, 4.5, armor)
	s.ball(a, 0, -3.5, 0, 2.3, .95, 2.3, arcLight, 0)
	s.ball(a, 0, 3.5, 0, 2.3, .95, 2.3, arcLight, 0)
	a.origin = a.at(5, 0, 0)
	s.block(a, 2, 3.2, 3.9, brass)
}

// The shaft pitches with the arm. Turn the wrist around the shaft so
// the cutting edge leads the swing and meets the ground before the poll.
func axeGrip(body axes, down, lift, step, nap float64) axes {
	swing := mix(-1.09+.10*step-.30*lift+.12*nap, .31, down)
	wrist := mix(.40+.22*lift, 1.15, down)
	return body.roll(mix(-.42-.09*lift, -.12, down)).pitch(swing).roll(-wrist)
}

// The axe makes a diagonal cut. The hammer rises from a low guard and
// descends almost vertically. The two hands keep their grip through each arc.
func (s *scene) weapon(body axes, hand vec, side, down, lift, step, nap float64, armor paint) vec {
	a := body
	if side < 0 {
		a = axeGrip(body, down, lift, step, nap)
		a.origin = hand
		s.axe(a, armor)
		return a.at(-17.2, 0, 18)
	}
	a = a.roll(-.86 + .47*down).pitch(.72 + .13*step - 1.61*lift + .30*down - .18*nap)
	a.origin = hand
	s.hammer(a, armor)
	return a.at(0, 0, 26)
}
