package animation

import "math"

// A strike can stay planted indefinitely. The accent runs on a separate,
// one-shot clock so holding a button never freezes the ripple on screen.
const (
	contactTime = .07
	impactTime  = .29
)

func (c pose) hits(side float64) bool {
	return c.paw >= 3 || c.paw == 1 && side < 0 || c.paw == 2 && side > 0
}

// Use the same camera as the feet. For a middle click the two contacts
// share a single ripple, halfway between the paws.
type contacts struct {
	x, y  float64
	count int
}

func (c *contacts) add(v vec) {
	c.x += v.x
	c.y += v.y
	c.count++
}

func (c pose) showImpact() bool {
	return c.impact > 0 && c.impact <= impactTime && !c.behavior.NoImpact && !c.behavior.Still && !c.behavior.NoTap &&
		!c.drag && c.hold < .1 && c.spin == 0 && c.dizzy == 0 && c.wake == 0
}

type ray struct{ x, y, inner, length float64 }

func (p canvas) impactAt(c pose, feet contacts, scale float64) {
	if feet.count == 0 || !c.showImpact() {
		return
	}
	u := 1 - c.impact/impactTime
	x0 := float64(p.n)/2 + feet.x*scale/float64(feet.count)
	y0 := float64(p.n)/2 + feet.y*scale/float64(feet.count)
	// Short ink strokes flare out first. A hollow oval follows and fades.
	flash := ease(u/.082) * (1 - ease((u-.24)/.32))
	wave := ease((u-.235)/.25) * (1 - ease((u-.49)/.51))
	remaining := 1 - sat((u-.235)/.765)
	width := mix(6, 21, 1-remaining*remaining)
	weight := sat((u - .25) / .18)
	size := 1.
	if c.paired || feet.count == 2 {
		size = 1.14
	}
	width *= size
	var rays [6]ray
	for i, a := range [...]float64{-.93, -.31, .31, math.Pi - .31, math.Pi + .31, math.Pi + .93} {
		sn, cs := math.Sincos(a)
		length := 4.7
		if i == 1 || i == 4 {
			length = 7.1
		}
		rays[i] = ray{cs, sn, (8.6 + 15*u) * size, length * flash * size}
	}
	// Stay behind the original silhouette and clear of the actual hotspot.
	// We do not need a separate window or any change to pointer hit testing.
	px, py := p.ox+c.aimX*p.z, p.oy+c.aimY*p.z
	pad := max(1., 3*p.z)
	left, right := max(int(pad), int(x0-33*p.z)), min(p.n-int(pad), int(x0+33*p.z)+1)
	top, bottom := max(int(pad), int(y0-27*p.z)), min(p.n-int(pad), int(y0+13*p.z)+1)
	for j := top; j < bottom; j++ {
		y := (float64(j) + .5 - y0) / p.z
		for i := left; i < right; i++ {
			at := 4 * (j*p.n + i)
			free := 255 - int(p.pix[at+3])
			if free == 0 {
				continue
			}
			if c.started {
				dx, dy := float64(i)-px, float64(j)-py
				if dx*dx+dy*dy < 144*p.z*p.z {
					continue
				}
			}
			x := (float64(i) + .5 - x0) / p.z
			// Approximate distance to the expanding ellipse in model units.
			d := math.Abs(math.Sqrt(x*x+10*y*y)-width) * .42
			outline := wave * sat(.5+(1.33-d)*p.z)
			core := wave * sat(.5+(.56-d)*p.z)
			if flash > 0 {
				nearest := 1e6
				for _, r := range rays {
					dist := r.inner + min(r.length, max(0, x*r.x+y*r.y-r.inner))
					dx, dy := x-r.x*dist, y-r.y*dist
					nearest = min(nearest, dx*dx+dy*dy)
				}
				d = math.Sqrt(nearest)
				outline = max(outline, flash*sat(.5+(2.02-d)*p.z))
				core = max(core, flash*sat(.5+(1.05-d)*p.z))
			}
			if outline == 0 {
				continue
			}
			a := int(float64(free)*outline + .5)
			if a == 0 {
				continue
			}
			col := tint(white, 0x432820, core/outline)
			if weight > 0 {
				halo := tint(0x976544, white, core/outline)
				col = tint(col, halo, weight)
			}
			for k := 0; k < 3; k++ {
				p.pix[at+k] += byte((a*int(byte(col>>(k*8))) + 127) / 255)
			}
			p.pix[at+3] += byte(a)
		}
	}
}
