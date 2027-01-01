package animation

import "math"

var (
	steel    = paint{0xe1f5ff, 0x34456a}
	suit     = paint{0x364057, 0x0e1020}
	brass    = paint{0xffda70, 0x994214}
	arcLight = paint{0xfffee8, 0xffbd46}
)

// A hammer is a solid object. Project its three visible planes through the
// same depth buffer as the wielder, even during a roll or an orbit.
func (s *scene) block(a axes, w, h, d float64, col paint) {
	cam := s.cam
	cam.origin = vec{}
	v := [3]vec{cam.local(a.right.mul(w)), cam.local(a.down.mul(h)), cam.local(a.forward.mul(d))}
	for k, n := range v {
		if n.z < 0 {
			n = n.mul(-1)
		}
		if n.z < 1e-6 {
			continue
		}
		center := s.cameraPoint(a.origin).add(n)
		u, b := v[(k+1)%3], v[(k+2)%3]
		det := u.x*b.y - u.y*b.x
		light := n.unit().dot(vec{-.39, -.68, .62})
		t, half := s.scale, float64(s.size)/2-.5
		x, y := half+t*center.x, half+t*center.y
		dx, dy := t*(math.Abs(u.x)+math.Abs(b.x)), t*(math.Abs(u.y)+math.Abs(b.y))
		x0, x1 := max(0, int(x-dx)), min(s.size, int(x+dx)+1)
		for j := max(0, int(y-dy)); j < min(s.size, int(y+dy)+1); j++ {
			row := s.scanline(j, x0, x1)
			for i := x0; i < x1; i++ {
				px, py := (float64(i)-x)/t, (float64(j)-y)/t
				r, q := (px*b.y-py*b.x)/det, (py*u.x-px*u.y)/det
				if math.Abs(r) > 1 || math.Abs(q) > 1 {
					continue
				}
				z := center.z + u.z*r + b.z*q
				prev := &row[i]
				if prev.alpha == 0 || z > float64(prev.z) {
					prev.merge(z, 0, 0, light, 1, col)
				}
			}
		}
	}
}

func (s *scene) hammer(a axes, armor paint) {
	s.sweep(a.at(0, 0, -4), a.at(0, 0, 21), 2, 2.2, brass, 0)
	s.sweep(a.at(0, 0, 2), a.at(0, 0, 12), 2.2, 2.2, suit, 0)
	s.ball(a, 0, 0, -5, 3, 3, 3, steel, 0)
	a.origin = a.at(0, 0, 19)
	s.block(a, 10, 6.5, 6.6, steel)
	s.block(a, 7.3, 6.9, 7, armor)
	s.block(a, 5.8, 7, 7.1, brass)
	s.block(a, 4.9, 7.1, 7.2, suit)
	s.ball(a, 0, 0, 7.3, 3.1, 3.1, .7, arcLight, 0)
}

func (s *scene) storm(p canvas, c pose, palette int, joints *boneMap, scale, g, sit, nap, tuck float64) {
	armor := heroMetals[palette%len(heroMetals)]
	yaw := c.body
	if !c.started && !c.directed {
		yaw *= 1 - sit
	}
	axis := basis(yaw)
	strike := c.stamp()
	rest := c.resting
	torque := 0.
	if c.paw == 1 || c.paw == 2 {
		torque = (strike.press - .65*strike.lift) * (1 - c.hold)
		if c.paw == 1 {
			torque = -torque
		}
	}
	low := nap*14 + rest.doze*5 + strike.press*5 + 7*tuck
	swing := g * math.Sin(c.phase)
	bob := 1.8*g*math.Cos(2*c.phase) + .85*math.Sin(3*c.t)
	hip := axis.at(0, 12+low*.56+bob, 0)
	chest := axis.at(1.6*swing+2*torque, -6+low+bob, 3*g+4*strike.press+4*c.hold)
	torso := basis(yaw + .16*swing - .14*torque).roll(.08*swing + .09*c.travel.bank + .085*torque)
	torso.origin = chest
	head := basis(yaw + .12*swing).pitch(-.14 + .35*nap - .23*rest.voice + .14*strike.press).roll(.22*rest.tilt + .03*math.Sin(3*c.t))
	head.origin = torso.at(0, -24, 2+2*rest.stretch)
	if joints != nil {
		joints.chain(spineColor, hip, chest, head.origin, head.at(0, 0, 14))
	}
	heroMantle(s, torso, c)
	s.sweep(hip, chest, 10, 10, suit, 2)
	s.ball(torso, 0, 0, 0, 20, 14, 12, armor, 1)
	s.ball(torso, 0, 14, 0, 14, 4, 12, brass, 0)
	s.ball(torso, 0, 14, 11, 5, 4, 2, suit, 0)
	s.ball(torso, 0, 0, 10, 6, 7, 3, brass, 0)
	s.ball(torso, 0, 0, 11, 4, 5, 3, arcLight, 0)
	var impacts [2]vec
	for i, side := range [...]float64{-1, 1} {
		step := side * swing
		thigh := hip.add(axis.right.mul(8 * side))
		foot := axis.at(13*side, 36-11*g*max(0, -side*math.Cos(c.phase))-10*tuck, 2+14*step+8*nap)
		knee := along(thigh, foot, .5).add(axis.forward.mul(4 + 6*nap))
		s.sweep(thigh, knee, 7, 6, suit, 2)
		s.sweep(knee, foot, 7, 6, armor, 1)
		boot := axis
		boot.origin = foot
		s.ball(boot, 0, 2, 2, 7, 5, 10, suit, 1)
		s.ball(boot, 0, 1, 6, 7, 4, 7, steel, 0)
		down, lift := 0., 0.
		if c.hits(side) {
			down, lift = strike.press*(1-c.hold), strike.lift
		}
		shoulder := torso.at(17*side, -3, 0)
		elbow := torso.at(25*side, 6-6*lift, -3-5*step)
		hand := torso.at((25-7*down)*side, 17-14*lift-3*down-4*rest.stretch-6*c.hold, 9-5*step+4*down+2*c.hold)
		if side < 0 {
			// Plant the curved edge level with the boots, including on double hits.
			grip := axeGrip(axis, down, lift, step, nap)
			hand.y = mix(hand.y, 42-grip.at(-17.2, 0, 18).y, down)
			elbow = elbow.add(axis.forward.mul(7 * down))
		}
		s.sweep(shoulder, elbow, 8, 6, suit, 2)
		s.ball(torso, 18*side, -5, 0, 10, 8, 11, brass, 0)
		s.ball(torso, 18*side, -7, 0, 10.2, 7.4, 11.3, armor, 0)
		s.sweep(elbow, hand, 7.2, 6.1, steel, 1)
		s.sweep(along(elbow, hand, .62), along(elbow, hand, .72), 6.9, 6.8, brass, 0)
		tip := s.weapon(axis, hand, side, down, lift, step, nap, armor)
		grip := axis
		grip.origin = hand
		s.ball(grip, 0, 0, 0, 5.6, 5.8, 6, suit, 1)
		impacts[i] = s.cameraPoint(tip)
		if joints != nil {
			col := leftColor
			if side > 0 {
				col = rightColor
			}
			joints.chain(col, chest, shoulder, elbow, hand, tip)
			joints.chain(col, hip, thigh, knee, foot)
		}
	}
	heroHead(s, head, armor, max(nap, c.blink))
	s.resolve(p, skeleton{head: head}, coat{}, Storm, expression{})
	p.outline()
	p.a, p.b, p.oy = scale, 0, float64(p.n)/2
	p.stormEffects(c, impacts)
	if joints != nil {
		joints.draw(p, *s, scale)
	}
}
