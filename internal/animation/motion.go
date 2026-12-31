package animation

import "math"

const tau = 2 * math.Pi

func sat(x float64) float64  { return min(1, max(0, x)) }
func ease(x float64) float64 { x = sat(x); return x * x * (3 - 2*x) }

type Input struct {
	x, y                     float64
	buttons                  int
	wheel                    float64
	left, top, right, bottom float64
	scale                    float64
}
type pose struct {
	dragTime, release  float64
	directed           bool
	rollYaw, cameraYaw float64
	queuedRoll         int
	travel             travel
	resting            restPose
	orientation
	edge                                                                      int
	behavior                                                                  Behavior
	aimX, aimY, hold, look, tilt, settle                                      float64
	above                                                                     bool
	position                                                                  string
	impact, lastPress                                                         float64
	paired, canPair                                                           bool
	pressX, pressY, hitX, hitY                                                float64
	offset, shiver, reverse, vertical, horizontal                             float64
	t, x, y, mx, my, last, phase, gait, blink, tap, spin, dizzy, turnAt, wake float64
	dir, turns, button, paw, roll                                             int
	started, drag                                                             bool
}

// Contact starts about 70 ms after mouse-down. Even a one-frame tap
// completes the downstroke, while a stationary press stays planted.
const tapDuration = .31

type footfall struct{ lift, press, rebound float64 }

func (c pose) reach() float64 {
	if c.drag || c.spin > 0 || c.dizzy > 0 {
		return 0
	}
	return ease((tapDuration-c.tap)/contactTime) * ease(c.tap/.166) * (1 - c.hold)
}

func (c pose) stamp() footfall {
	t := tapDuration - c.tap
	if c.behavior.Pet.feline() {
		// Wind up, strike, then spring back once. A held button stops
		// at 120 ms, before the release part of the curve.
		return footfall{
			lift:    ease(t/.033) * (1 - ease((t-.033)/(contactTime-.033))),
			press:   ease((t-.033)/(contactTime-.033)) * ease(c.tap/.166),
			rebound: ease((t-.144)/.062) * ease(c.tap/.104),
		}
	}
	return footfall{
		lift:  ease(t/.028) * (1 - ease((t-.028)/.042)),
		press: ease((t-.03)/.04) * (1 - ease((t-.144)/.166)),
	}
}

func (c *pose) buttons(m Input, dt float64) {
	c.tap = max(0, c.tap-dt)
	c.impact = max(0, c.impact-dt)
	if m.buttons != 0 && c.button != m.buttons {
		c.paired = c.canPair && c.button == 0 && c.paw == m.buttons && c.t-c.lastPress <= .36 &&
			math.Hypot(m.x-c.pressX, m.y-c.pressY) <= 4*m.scale
		c.canPair = !c.paired
		c.lastPress = c.t
		c.impact = contactTime + impactTime
		c.tap = tapDuration
		c.paw = m.buttons
		c.pressX, c.pressY = m.x, m.y
		c.drag = false
	}
	c.button = m.buttons
	if c.behavior.NoImpact {
		c.impact = 0
	}
	if c.behavior.NoTap || c.behavior.Still {
		c.impact, c.paired, c.canPair = 0, false, false
		c.tap, c.hold, c.drag = 0, 0, false
		return
	}
	if c.button == 0 {
		c.drag = false
	} else if math.Hypot(m.x-c.pressX, m.y-c.pressY) > 3*m.scale {
		c.drag = true
		c.impact, c.canPair = 0, false
	}
	if c.button != 0 && !c.drag {
		c.tap = max(c.tap, tapDuration-.12)
	}
	if c.tap > 0 {
		c.wake = max(0, c.wake-dt*8)
	}
	target := 0.
	if c.drag {
		target = 1
	}
	c.hold += (target - c.hold) * (-math.Expm1(-dt * 26))
}

func (c *pose) step(m Input, dt float64, size float64) {
	dt = min(.05, max(.001, dt))
	c.t += dt
	if !c.started {
		c.started = true
		c.mx = m.x
		c.my = m.y
		c.dir = 1
		c.offset = 1
		c.orientation = facing(.32)
		c.x = m.x - size*.43
		c.y = m.y - size*.32
	}
	dx, dy := m.x-c.mx, m.y-c.my
	c.mx = m.x
	c.my = m.y
	delta := math.Hypot(dx, dy) / m.scale
	if delta > 0 || m.buttons != 0 || m.wheel != 0 {
		if c.t-c.last > 5.2 {
			c.wake = .6 * sat((c.t-c.last-5.2)/.9)
		}
		c.last = c.t
	}
	c.wake = max(0, c.wake-dt)
	c.dizzy = max(0, c.dizzy-dt)
	wasDragging := c.drag
	c.buttons(m, dt)
	c.release = max(0, c.release-dt)
	if c.drag {
		c.dragTime += dt
		c.release = 0
	} else {
		if wasDragging && c.button == 0 && c.dragTime > .08 {
			c.release = .24
		}
		c.dragTime = 0
	}
	if c.behavior.Still || c.behavior.NoTap || c.tap > 0 && c.button != 0 {
		c.release = 0
	}
	c.rest(dt)
	// Ignore hand jitter only in the gait and heading. Placement and the
	// separately drawn marker still receive the original coordinates.
	planted := c.button != 0 && !c.drag && c.tap > 0
	if planted {
		dx, dy = 0, 0
	}
	c.wheelStep(m, dt)
	if c.t-c.turnAt > .34 {
		c.turns = 0
	}
	// Accumulate slow travel, but ignore tiny reversals caused by hand tremor.
	c.vertical += math.Abs(dy) / m.scale
	c.horizontal += math.Abs(dx) / m.scale
	c.reverse = max(0, c.reverse-dx*float64(c.dir)/m.scale)
	if c.reverse >= 9 {
		c.reverse = 0
		// An arc reverses x too. A genuine shake stays in a horizontal band.
		if c.vertical > min(12, .55*c.horizontal) {
			c.turns = 0
		}
		c.vertical, c.horizontal = 0, 0
		c.turns++
		if c.turns >= 3 && !c.behavior.NoShake {
			c.shiver = 1
		}
		c.dir = -c.dir
		c.turnAt = c.t
		if c.turns >= 5 && c.dizzy == 0 && !c.behavior.NoShake {
			c.dizzy = 1.35
			c.turns = 0
		}
	}
	c.shiver = max(0, c.shiver-dt*2.4)
	if c.behavior.NoShake || c.dizzy > 0 {
		c.shiver = 0
	}
	if c.behavior.NoShake {
		c.dizzy = 0
	}
	// Keep the point free. Move inward near display edges.
	side := float64(c.dir)
	if c.position == "left" {
		side = 1
	} else if c.position == "right" {
		side = -1
	}
	if m.x < m.left+.83*size {
		c.edge = -1
	} else if m.x > m.right-.83*size {
		c.edge = 1
	} else if m.x > m.left+.94*size && m.x < m.right-.94*size {
		c.edge = 0
	}
	if c.edge != 0 {
		side = float64(c.edge)
	}
	// Keep the landing in the launch direction while the pointer rests.
	if c.spin > 0 || c.dizzy > 0 {
		c.lastMove = c.t
		c.last = c.t
	}
	c.track(dx/m.scale, dy/m.scale, dt, c.t, side, c.behavior.Still)
	// The side preference positions the overlay, never the animal's gaze.
	// Ease the offset through a turn to avoid an instantaneous lateral jump.
	offset := side
	if c.position != "right" && c.position != "left" && c.edge == 0 && !c.behavior.Still {
		// Avoid two full side swaps per revolution. The marker is independent.
		offset = mix(math.Sin(c.body), side, ease((c.t-c.lastMove-.28)/.4))
	}
	c.offset += (offset - c.offset) * (-math.Expm1(-dt * 16))
	// Settle within foreleg reach. While travelling, leave the normal
	// trailing distance and ease into the same stance on mouse-down.
	gapX := .43
	if c.behavior.Pet != Storm && !c.behavior.Still && !c.behavior.NoTap {
		gapX -= .155 * c.settle
	}
	tx := m.x - gapX*size*c.offset
	ty := m.y - size*.33
	// Hysteresis prevents flutter when hovering over the upper margin.
	if !c.above && ty > m.top+.5*size {
		c.above = true
	}
	if c.above && ty < m.top+.41*size {
		c.above = false
	}
	if !c.above {
		ty = m.y + size*.36
	}
	if !c.behavior.Still {
		tx += c.offset * size * .045 * c.hold
		ty += (m.y - ty) * .87 * c.hold
	}
	tx = max(m.left+size*.44, min(tx, m.right-size*.44))
	ty = max(m.top+size*.45, min(ty, m.bottom-size*.39))
	gap := math.Hypot(tx-c.x, ty-c.y)
	follow := 21. + float64(c.behavior.Pace)*6 + 18*sat(gap/size-1)
	k := 1 - math.Exp(-dt*follow)
	if gap > size*4 {
		k = 1
	}
	c.x += (tx - c.x) * k
	c.y += (ty - c.y) * k
	// A short tap can finish before contact. Use the original press point,
	// independent of the live pointer and never move the actual input.
	if c.tap > 0 && !c.drag && c.behavior.Pet != Storm {
		weight := c.reach()
		dx := max(-.275*size, min(.275*size, c.pressX-c.x))
		dy := max(-.145*size, min(.33*size, c.pressY-c.y))
		if dy < 0 && math.Abs(dx) < .275*size {
			// Keep room beside the muzzle for an upward swat.
			dx = math.Copysign(.275*size, c.offset)
		}
		// Avoid chasing a stale click across the display.
		if math.Hypot(c.pressX-m.x, c.pressY-m.y) < size*.5 {
			c.x = mix(c.x, c.pressX-dx, weight)
			c.y = mix(c.y, c.pressY-dy, weight)
		}
	}
	c.move(dx/m.scale, dy/m.scale, dt)
	c.hitX = 128 * (c.pressX - c.x) / size
	c.hitY = 128 * (c.pressY - c.y) / size
	c.aimX = 128 * (m.x - c.x) / size
	c.aimY = 128 * (m.y - c.y) / size
	c.look += (max(-1, min(1, c.aimY/42)) - c.look) * (1 - math.Exp(-dt*9))
	c.tilt += (max(-1, min(1, dy/(m.scale*dt*650))) - c.tilt) * (1 - math.Exp(-dt*12))
	c.settle += (ease((c.t-c.lastMove-.52)/.48)*(1-c.hold)*(1-ease(c.spin/.12)) - c.settle) * (1 - math.Exp(-dt*11))
	c.blink = 1 - ease(math.Abs(math.Mod(c.t+.9, 3.6)-1.75)/.105)
}
