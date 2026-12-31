package animation

import "math"

// Yaw is measured in the ground plane. Zero approaches the viewer, positive
// angles turn toward the right. No sprite reflection or direction buckets.
type orientation struct {
	body, head, trail                          float64
	rotation, gaze, sweep                      float64
	target, vx, vy, travelX, travelY, lastMove float64
}

func facing(yaw float64) orientation {
	return orientation{body: yaw, head: yaw, trail: yaw, target: yaw}
}
func arc(rad float64) float64 { return math.Remainder(rad, tau) }

// Integrate a critically damped angular spring in closed form. Retain
// angular velocity through the rear seam, and brake before reversing.
func steer(from, to float64, velocity *float64, rate, limit, dt float64) float64 {
	d := arc(to - from)
	if math.Abs(d) > math.Pi-.001 {
		sign := *velocity
		if math.Abs(sign) < .01 {
			sign = -from
		}
		d = math.Copysign(math.Abs(d), sign)
	}
	e := math.Exp(-rate * dt)
	v := *velocity - rate*d
	step := d + (v*dt-d)*e
	*velocity = max(-limit, min(limit, (*velocity-v*rate*dt)*e))
	return arc(from + max(-limit*dt, min(limit*dt, step)))
}

func (o *orientation) track(dx, dy, dt, t, side float64, still bool) {
	// Integrate subpixel steps as well as fast sweeps. A one-pixel wobble at
	// rest must not send the animal into a half turn.
	if t-o.lastMove > .115 {
		o.vx, o.vy, o.travelX, o.travelY = 0, 0, 0, 0
	}
	decay := math.Exp(-dt * 35)
	o.vx, o.vy = o.vx*decay+dx, o.vy*decay+dy
	o.travelX += dx
	o.travelY += dy
	if dx != 0 || dy != 0 {
		o.lastMove = t
		// Once moving, keep sampling the tangent of slow, tight arcs.
		// Maintain the displacement gate for a hand trembling at rest.
		speed := math.Hypot(o.vx, o.vy)
		if speed >= 1.6 || math.Hypot(o.travelX, o.travelY) >= 2 || speed > .26 && math.Abs(o.rotation) > .6 {
			o.target = math.Atan2(o.vx, o.vy)
			o.travelX, o.travelY = 0, 0
		}
	}
	if still {
		*o = facing(side * .37)
		return
	}
	if t-o.lastMove > .26 {
		o.target = side * 1.18
	}
	// Drive both from the same target. The neck can lead a turn without
	// unwinding separately from the chest on a sudden reversal.
	o.body = steer(o.body, o.target, &o.rotation, 26, 15, dt)
	rest := ease((t - o.lastMove - .48) / .48)
	lead := .52 * math.Tanh(arc(o.target-o.body)*.86)
	aim := mix(lead, -side*1.09, rest)
	o.head = steer(o.head, o.body+aim, &o.gaze, 53, 18, dt)
	o.trail = steer(o.trail, o.body, &o.sweep, 28, 16, dt)
}
