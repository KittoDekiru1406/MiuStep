package animation

import "math"

// Compare fast and slow estimates of travel in logical points per second.
// They are deliberately independent of the overlay offset, user-selected
// cursor size, smoothing preference and screen edge corrections.
type travel struct {
	vx, vy, speed, momentum float64
	motionWeights
}

type motionWeights struct {
	stalk, run, brake, bank, push, follow float64
}

func approach(value, target, rate, dt float64) float64 {
	return value + (target-value)*-math.Expm1(-rate*dt)
}

func (c *pose) move(dx, dy, dt float64) {
	if c.behavior.Still {
		c.travel = travel{}
		c.gait = 0
		return
	}
	v := &c.travel
	// Limit the energy from a single large jump (e.g. changing displays).
	x, y := dx/dt, dy/dt
	if magnitude := math.Hypot(x, y); magnitude > 1900 {
		x, y = x*1900/magnitude, y*1900/magnitude
	}
	v.vx = approach(v.vx, x, 38, dt)
	v.vy = approach(v.vy, y, 38, dt)
	v.speed = math.Hypot(v.vx, v.vy)
	v.momentum = approach(v.momentum, v.speed, 9, dt)
	change := (v.speed - v.momentum) / 730
	v.push = approach(v.push, sat(change), 22, dt)
	v.brake = approach(v.brake, sat(-change)*ease((v.momentum-90)/240), 24, dt)
	v.stalk = approach(v.stalk, ease((v.speed-14)/65)*(1-ease((v.speed-135)/205)), 15, dt)
	v.run = approach(v.run, ease((v.speed-415)/650), 19, dt)
	v.bank = approach(v.bank, math.Tanh(c.rotation*.16)*ease((v.speed-45)/290), 15, dt)
	// A little residual movement stays in the ears and tail after stopping.
	v.follow = approach(v.follow, v.run+.38*v.push-.45*v.brake, 10, dt)

	// Preserve the foot cycle across all gait changes. Slow walking tracks
	// distance and fast movement adds suspension between footfalls.
	target := .3*ease((v.speed-12)/102) + .7*sat((v.speed-12)/620)
	c.gait = approach(c.gait, target, 21, dt)
	cadence := 1.06 + 2.23*c.gait + .85*v.run
	switch c.behavior.Pet {
	case Rabbit:
		cadence *= .78
	case Golden:
		cadence *= .93
	case Shiba:
		cadence *= 1.12
	}
	c.phase = math.Mod(c.phase+dt*tau*cadence*sat((v.speed-12)/124), tau)
}

// Shape a continuous spine from pelvis to shoulders. Work in 3D before
// projection so a turn towards the viewer foreshortens the stride too.
func (r *skeleton) bend(c pose) {
	w := c.travel.motionWeights
	wake := 1 - r.stretch
	free := (1 - r.tuck) * (1 - r.strike) * (1 - r.sit) * wake
	run := w.run * free * (1 - r.hold)
	if c.behavior.Pet.feline() {
		// Close up each pair at a brisk run, before the pointer reaches
		// maximum speed. Keep the same phase as the walking cycle.
		run = ease(w.run/.55) * free * (1 - r.hold)
	}
	pull := r.hold * free * (.16 + .84*w.run)
	bank := w.bank * free
	stop := w.brake * free
	push := w.push * free
	sneak := w.stalk * free * (1 - r.hold)
	r.run, r.pull, r.bank, r.brake, r.follow = run, pull, bank, stop, w.follow*free
	q := r.phase
	extend := math.Cos(q)
	flight := run * math.Pow(max(0, extend), 2)
	gather := run * (1 - extend) * .5
	if c.behavior.Pet == Rabbit {
		// The rabbit already has a paired hop and a shorter back.
		flight *= .4
		gather *= .65
	}
	r.arch = 4*gather + 1.5*stop
	length := 3.9*run*extend + 1.9*push + 3.8*pull - 3*stop
	// Belly and shoulders take the inside of the turn. The head tracks
	// the tangent, staying steadier than the body during each stride.
	hips := r.body.at(-1.6*bank, -4.6*flight-3*gather+5*stop+2*sneak-2*pull, -length*.58)
	chest := r.body.at(2.3*bank, 3.5*run-5*flight+6*sneak+3*pull+2*push+1.7*stop+1.7*run*math.Sin(q), length*.52)
	r.hip = r.hip.add(hips)
	r.shoulder = r.shoulder.add(chest)
	r.head.origin = r.head.origin.add(r.body.at(3.4*bank, .65*chest.y+4*run+1.5*pull+3*sneak-3.5*stop, .5*length+3*run+1.2*pull-2*stop))
	r.head = r.head.roll(-.19 * bank).pitch(.09*sneak - .11*stop + .052*run*math.Sin(q-.65))
	r.ground -= 3.4 * flight
	if c.release > 0 {
		// A short recoil when letting go. Only the rig reacts to release.
		u := 1 - c.release/.24
		rebound := math.Sin(tau*u) * math.Sin(math.Pi*u) * (1 - u) * free
		r.shoulder = r.shoulder.add(r.body.at(0, -4*rebound, -5*rebound))
		r.head.origin = r.head.origin.add(r.body.at(0, -6*rebound, -5*rebound))
	}
}
