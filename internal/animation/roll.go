package animation

import "math"

// A wheel impulse starts one somersault. Remember the last direction only
// near landing, so a trackpad fling never leaves a queue of stale rolls.
const rollDuration = .8

func (c *pose) wheelStep(m Input, dt float64) {
	if c.behavior.NoRoll || c.behavior.Still {
		c.spin, c.queuedRoll = 0, 0
		return
	}
	c.spin = max(0, c.spin-dt)
	if m.buttons != 0 || c.dizzy > 0 {
		c.queuedRoll = 0
		return
	}
	if m.wheel != 0 && c.spin < .18 {
		c.queuedRoll = 1
		if m.wheel < 0 {
			c.queuedRoll = -1
		}
	}
	if c.spin == 0 && c.queuedRoll != 0 {
		c.spin, c.roll, c.queuedRoll = rollDuration, c.queuedRoll, 0
		c.rollYaw = c.body
	}
}

type somersault struct {
	angle, tuck, dip, curl, land, flight, axis float64
}

func (c pose) tumble() somersault {
	if c.spin <= 0 {
		return somersault{}
	}
	u := sat(1 - c.spin/rollDuration)
	// Ease into and out of a constant-speed middle. This limits the peak
	// displacement at 60 Hz without holding the body still at the apex.
	const ramp = .20
	v := sat((u - .065) / .82)
	turn := (v - ramp*.5) / (1 - ramp)
	if v < ramp {
		turn = v * v / (2 * ramp * (1 - ramp))
	}
	if v > 1-ramp {
		turn = 1 - (1-v)*(1-v)/(2*ramp*(1-ramp))
	}
	pulse := func(start, peak, end float64) float64 {
		return ease((u-start)/(peak-start)) * (1 - ease((u-peak)/(end-peak)))
	}
	return somersault{
		axis: c.rollYaw, angle: tau * turn * float64(c.roll),
		tuck: ease((u-.06)/.22) * (1 - ease((u-.65)/.23)),
		dip:  pulse(0, .105, .23), curl: ease(u/.23) * (1 - ease((u-.58)/.25)),
		land: pulse(.76, .885, 1), flight: pulse(.12, .465, .855),
	}
}

// Rotate the camera basis about the launch axis. Every shaded surface
// and every debug joint shares the transform, including depth occlusion.
func (m somersault) camera(cam axes) axes {
	if m.angle == 0 {
		return cam
	}
	axis := basis(m.axis).right
	sn, cs := math.Sincos(m.angle)
	rotate := func(v vec) vec {
		return v.mul(cs).add(axis.cross(v).mul(sn)).add(axis.mul(axis.dot(v) * (1 - cs)))
	}
	cam.right, cam.down, cam.forward = rotate(cam.right), rotate(cam.down), rotate(cam.forward)
	cam.origin = cam.down.mul(-3*m.flight - 4*m.tuck)
	return cam
}

func (m somersault) shape(r *skeleton) {
	if m == (somersault{}) {
		return
	}
	r.curl = m.curl
	r.arch += 4 * m.tuck
	r.hip = r.hip.add(r.body.at(0, 4*m.dip+5*m.land+2*m.tuck, -2*m.tuck))
	r.shoulder = r.shoulder.add(r.body.at(0, 8*m.dip+7*m.land-5*m.tuck, m.tuck))
	r.head.origin = r.head.origin.add(r.body.at(0, 7*m.dip+7*m.land+3*m.curl, -m.curl))
	r.head = r.head.pitch(.55*m.curl + .13*m.dip - .12*m.land)
}

// A horizontal shake turns around the up axis first. The neck leads and
// the tail catches up as the pet tips onto its back about its own spine.
func (c *pose) stumble() float64 {
	if c.dizzy <= 0 {
		return 0
	}
	t := 1.35 - c.dizzy
	c.body = arc(c.body + tau*ease(t/.62))
	c.head = arc(c.head + tau*ease(t/.58))
	c.trail = arc(c.trail + tau*ease(t/.67))
	return ease((t-.4)/.36) * ease(c.dizzy/.36)
}
