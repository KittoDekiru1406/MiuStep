package animation

import "math"

// Ink the eyelids and irises on the curved face. Using the skull's local
// coordinates keeps the far eye on the face even in a near-profile turn.
type expression struct {
	x, y, w, height, opening float64
	iris, brow               ink
	feline                   bool
}

func eyes(pet Species, f coat, blink float64) expression {
	e := expression{x: 7.75, y: 2.45, w: 5, height: 5.53, opening: 1 - blink, iris: f.iris, feline: pet.feline()}
	switch pet {
	case Shorthair:
		e.w, e.height = 4.8, 5.17
	case Golden:
		e.x, e.y, e.w, e.height = 10.35, -1, 4.57, 4.56
		e.iris, e.brow = 0x994619, f.iris
	case Shiba:
		e.x, e.y, e.w, e.height = 10.12, .6, 4.44, 4.26
		e.brow = 0xffedc4
	case Rabbit:
		e.x, e.y, e.w, e.height = 10.15, 3.05, 3.74, 4.95
	}
	return e
}

func tint(a, b ink, t float64) ink {
	return pigment(paint{a, b}, uint32(256*sat(t)))
}

// Reject body pixels before passing the complete expression to the painter.
func eyeRegion(h vec) bool {
	return h.z >= 10.2 && h.z <= 19.7 && h.y >= -11 && h.y <= 11
}

func (e expression) paint(h vec, base ink) ink {
	x := math.Abs(h.x)
	dx := (x-e.x)*.81 - .43*(h.z-16.25)
	if math.Abs(dx) > e.w+2 {
		return base
	}
	dy := h.y - e.y
	u := dx / e.w
	if e.brow != 0 && dy < -e.height {
		// Raised outer tips and a shallow arch give a relaxed expression.
		v := (dy + e.height + 2.48 - 1.37*u*u - .48*u) / 1.24
		return tint(base, e.brow, .89*sat(2.6*(1-v*v-1.18*u*u)))
	}
	if e.opening < .34 {
		v := dy - .88 + 1.75*u*u
		line := ink(0x281520)
		if base&255 < 90 && (base>>16)&255 < 90 {
			line = e.iris
		}
		closed := tint(base, line, 1.4-v*v-1.65*u*u)
		if e.opening <= .1 {
			return closed
		}
		return tint(closed, e.openEye(h, base, u, dy), ease((e.opening-.1)/.24))
	}
	return e.openEye(h, base, u, dy)
}

func (e expression) openEye(h vec, base ink, u, dy float64) ink {
	// Compress glints and pupils along with the lid during a blink.
	v := (dy - .25*u) / (e.height * e.opening)
	d := u*u + v*v
	if d > 1.55 {
		return base
	}
	shadow := sat(2.1 * (1.55 - d))
	base = tint(base, 0x442027, .22*shadow)
	if d > 1.09 {
		return base
	}
	px, py := u+.095, v+.1
	amber := tint(0x351827, e.iris, 1.29+v)
	color := tint(0x261521, amber, min(1, (1-d)*5))
	if h.x < 0 {
		u = -u
	}
	glint := (u+.29)*(u+.29) + (v+.37)*(v+.37)
	if e.feline {
		// A round, centred pupil with a narrow iris and one soft catchlight.
		color = tint(color, 0x181319, (.635-d)*9)
		color = tint(color, white, (.052-glint)*16)
	} else {
		color = tint(color, 0x160f1e, (.565-px*px-py*py*.83)*8)
		spark := (u-.32)*(u-.32) + (v-.41)*(v-.41)
		color = tint(color, 0xffe3b2, (.027-spark)*37)
		color = tint(color, white, (.13-glint)*16)
	}
	return tint(base, color, sat((1.09-d)*5.4)*sat((19.7-h.z)/1.35))
}
