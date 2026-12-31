package animation

import "math"

// Each point comes from the projected grip, including while orbiting.
// The first instant of contact stays attached to the weapon. The shock
// fades as the arm returns to guard.
func (p canvas) stormEffects(c pose, tips [2]vec) {
	if c.behavior.NoImpact || c.behavior.NoTap || c.behavior.Still || c.drag || c.hold >= .1 || c.spin > 0 || c.dizzy > 0 {
		return
	}
	if c.impact > impactTime {
		for i, v := range tips {
			if !c.hits(float64(2*i - 1)) {
				continue
			}
			p.opacity = ease((contactTime + impactTime - c.impact) / .034)
			p.arc(v.add(vec{-7, 0, 0}), v.add(vec{6, -4, 0}), c.t, 1)
		}
	}
	if !c.showImpact() {
		return
	}
	u := 1 - c.impact/impactTime
	strength := ease(u/.06) * (1 - ease((u-.22)/.78))
	p.opacity = strength
	for i, v := range tips {
		side := float64(i*2 - 1)
		if !c.hits(side) {
			continue
		}
		if side < 0 {
			// Edge tracer, tapering towards the top of the diagonal slash.
			x := max(-56., v.x-22-10*u)
			for k, col := range []ink{0xf98d13, 0xffe170, white} {
				p.limb(solid(col), x, v.y-57+36*u, x-2, v.y-8, v.x, v.y, .08, (3.1-float64(k)*1.2)*strength)
			}
		} else {
			// An overhead discharge follows the hammer even in a side view.
			a := vec{min(51., v.x+17), -56, 0}
			b := along(a, v, .59).add(vec{11, 0, 0})
			p.arc(a, b, u, 1.13)
			p.arc(b, v.add(vec{6, -6, 0}), u+.19, 1.02)
			p.arc(along(a, b, .42), b.add(vec{9, -5, 0}), u, .58)
		}
		p.opacity = .79 * strength
		p.lightning(v, side, u)
		p.opacity = strength
		p.shock(v, u)
	}
	if c.paw >= 3 {
		p.arc(tips[0], tips[1], u+.58, 1.07)
	}
}

func (p canvas) arc(a, b vec, t, w float64) {
	// Fixed branch positions. Vary the bends smoothly instead of using
	// fresh random coordinates at each frame.
	var path [9]vec
	path[0], path[8] = a, b
	axis := vec{a.y - b.y, b.x - a.x, 0}.unit()
	for i := 1; i < 8; i++ {
		k := float64(i)
		path[i] = along(a, b, k/8).add(axis.mul(w * (3.9*math.Sin(k*8.9+t*6) + 1.5*math.Cos(k*3-t*11))))
	}
	for j, col := range []ink{0xfa7b14, 0xffda50, white} {
		width := w * []float64{1.66, 1.04, .48}[j]
		for i := 1; i < len(path); i++ {
			x, y := path[i-1], path[i]
			p.limb(solid(col), x.x, x.y, (x.x+y.x)*.5, (x.y+y.y)*.5, y.x, y.y, width, width)
		}
	}
}

func (p canvas) shock(v vec, u float64) {
	r := 6 + 22*(1-(1-u)*(1-u))
	for _, side := range []float64{-1, 1} {
		y := v.y + side*.54*r
		left, right := max(-58., v.x-r), min(58., v.x+r)
		p.limb(solid(0xffbe32), left, v.y, v.x, y, right, v.y, .84, .84)
		p.limb(solid(white), left, v.y, v.x, y, right, v.y, .37, .37)
	}
}

func (p canvas) lightning(v vec, side, u float64) {
	power := ease(u/.065) * (1 - ease((u-.38)/.62))
	if power < .01 {
		return
	}
	clamp := func(x float64) float64 { return max(-57, min(57, x)) }
	for _, stroke := range []struct {
		col   ink
		width float64
	}{{0xff8011, 1.62}, {0xffdc48, 1.14}, {white, .56}} {
		for ray := 0; ray < 5; ray++ {
			sn, cs := math.Sincos(-2.94 + float64(ray)*.84)
			x, y := v.x+side*6*cs, v.y+6*sn
			for k := 2; k <= 5; k++ {
				r := float64(k) * (5 + 2*u)
				zig := math.Sin(float64(k*17+ray)*2+u*5) * (3.1 + math.Sin(float64(k+ray)))
				a, b := clamp(v.x+side*(r*cs+zig*sn)), clamp(v.y+min(17., r*sn-zig*cs))
				w := stroke.width * power
				p.limb(solid(stroke.col), x, y, (x+a)/2, (y+b)/2, a, b, w*(1.2-r/38), w*(1-r/38))
				if k == 3 || k == 2 && ray%2 == 1 {
					ex, ey := clamp(a+side*(6*cs+6*sn)), clamp(b+6*sn-6*cs)
					p.limb(solid(stroke.col), a, b, (ex+a)*.5+1, (ey+b)*.5, ex, ey, w*.52, w*.07)
				}
				x, y = a, b
			}
		}
	}
}
