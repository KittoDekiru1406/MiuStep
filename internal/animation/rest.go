package animation

import "math"

// Gesture weights are shared by the live cursor and the motion library.
// Each pause follows one quiet sequence rather than repeating indefinitely.
type restPose struct {
	tilt, doze, lie, stretch, voice float64
}

func resting(idle float64) restPose {
	return restPose{
		tilt: ease((idle-1.26)/.34) * (1 - ease((idle-1.99)/.53)),
		doze: ease((idle - 3.25) / .82),
		lie:  ease((idle - 4.14) / 1.04),
	}
}

func waking(left float64) restPose {
	u := sat(1 - left/.6)
	arch := math.Sin(math.Pi * u)
	return restPose{
		stretch: arch * arch,
		voice:   ease((u-.1)/.22) * (1 - ease((u-.45)/.39)),
	}
}

func (c *pose) rest(dt float64) {
	if c.behavior.Still {
		c.resting = restPose{}
		return
	}
	if c.wake > 0 {
		// Preserve a partial crouch when the mouse moves just as sleep starts.
		prev := c.resting
		c.resting = waking(c.wake)
		decay := math.Exp(-16 * dt)
		c.resting.lie = prev.lie * decay
		c.resting.doze = prev.doze * decay
		return
	}
	// Ease out of an interrupted head tilt or crouch. A tap takes priority.
	target := resting(c.t - c.last)
	speed := 16.
	if c.tap > 0 {
		speed = 45
	}
	k := -math.Expm1(-dt * speed)
	c.resting.tilt = mix(c.resting.tilt, target.tilt, k)
	c.resting.doze = mix(c.resting.doze, target.doze, k)
	c.resting.lie = mix(c.resting.lie, target.lie, k)
	c.resting.stretch *= 1 - k
	c.resting.voice *= 1 - k
}
