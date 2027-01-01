// Package animation maps instantaneous input into a pose and premultiplied BGRA.
package animation

import "math"

type Animator struct {
	c        pose
	lastStep float64
}

func Sample(x, y float64, buttons int, wheel, left, top, right, bottom, scale float64) Input {
	return Input{x, y, buttons, wheel, left, top, right, bottom, scale}
}
func PaletteCount() int                        { return len(coats) }
func (a *Animator) Center() (float64, float64) { return a.c.x, a.c.y }
func (a *Animator) Update(m Input, dt, size float64, position string) (event string, idle float64) {
	// Once asleep a slow display clock can span several simulation steps.
	// Advance the breathing cycle without applying a new click retroactively.
	if a.c.t-a.c.last > 6.5 && dt > .05 && dt <= .35 && m.x == a.c.mx && m.y == a.c.my && m.buttons == 0 && m.wheel == 0 {
		a.c.t += dt - .05
		dt = .05
	}
	previous := a.c
	a.c.position = position
	a.c.step(m, dt, size)
	idle = a.c.t - a.c.last
	switch {
	case m.buttons != 0 && previous.button != m.buttons:
		event = "tap"
		if a.c.behavior.Pet == Storm && !a.c.behavior.NoTap {
			switch m.buttons {
			case 1:
				event = "axe"
			case 2:
				event = "hammer"
			default:
				event = "thunder"
			}
		} else if m.buttons == 4 || a.c.paired || a.c.wake > 0 && previous.wake == 0 {
			event = "meow"
		}
	case a.c.wake > 0 && previous.wake == 0:
		event = "meow"
	case a.c.dizzy > previous.dizzy:
		event = "rattle"
	case a.c.spin > previous.spin:
		event = "roll"
	case a.c.dragTime >= .32 && previous.dragTime < .32:
		event = "drag"
	case a.c.release > previous.release:
		event = "drop"
	case previous.t-previous.last < 6 && idle >= 6:
		event = "purr"
	case !a.c.behavior.Still && !a.c.drag && a.c.gait > .2 && a.c.spin == 0 && a.c.dizzy == 0 && a.c.t-a.lastStep > .42 && a.c.phase < previous.phase:
		a.lastStep = a.c.t
		event = "stride"
		if a.c.travel.run > .45 {
			event = "dash"
		}
	}
	return
}

// SleepFrames covers one complete 3-radian/s breathing cycle at the
// desktop's approximate four poses per second. Sample equal phases so
// the last-to-first interval matches every other interval. The live
// clock keeps advancing independently for input, sound and wake-up.
const SleepFrames = 8

func (a *Animator) DrawSleepFrame(buf []byte, n, palette int, start float64, index int) {
	pose := a.c
	pose.t = pose.last + start + float64(index)*tau/(3*SleepFrames)
	render(buf, n, pose, palette)
}

// QuietLeft is the only pose-dependent input to the static artwork.
func (a *Animator) QuietLeft() bool { return math.Signbit(a.c.offset) }
func (a *Animator) Draw(buf []byte, n, palette int, quiet bool) {
	pose := a.c
	if quiet {
		pose.orientation = facing(.32 * math.Copysign(1, pose.offset))
		pose.spin = 0
		pose.dizzy = 0
		pose.shiver = 0
		pose.gait = 0
		pose.phase = 0
		pose.hold, pose.release = 0, 0
		pose.tilt = 0
		pose.look = 0
		pose.settle = 0
		pose.tap, pose.impact = 0, 0
		pose.drag = false
		pose.t = 0
		pose.last = 0
		pose.wake = 0
		pose.blink = 0
		pose.resting = restPose{}
		pose.travel = travel{}
	}
	render(buf, n, pose, palette)
}

// NeedsFreshPose protects contact, roll and rapid turns from pose throttling.
// Dragging at a steady pace can reuse artwork after the initial reach.
func (a *Animator) NeedsFreshPose() bool {
	c := &a.c
	// At 30 poses/s a turn above 2π radians/s spans more than twelve
	// degrees per pose. Follow those turns at input rate in any direction.
	// Crossing the vertical axis on a gentle arc needs no extra burst.
	fastTurn := math.Abs(c.rotation) > tau || math.Abs(c.gaze) > tau
	return c.spin > 0 || c.dizzy > 0 || c.shiver > 0 || c.wake > 0 ||
		c.impact > 0 || c.release > 0 || (c.tap > 0 && !c.drag) ||
		(c.drag && c.dragTime < .16) || fastTurn
}
