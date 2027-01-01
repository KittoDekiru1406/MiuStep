package animation

import "math"

const modelScale = .96

func mix(a, b, t float64) float64 { return a + (b-a)*t }

func render(buf []byte, n int, c pose, palette int) {
	renderFrame(buf, n, c, palette, nil)
}

func renderFrame(buf []byte, n int, c pose, palette int, joints *boneMap) {
	mem := pool.Get().(*scratch)
	defer pool.Put(mem)
	mem.render(buf, n, c, palette, joints)
}

func (mem *scratch) render(buf []byte, n int, c pose, palette int, joints *boneMap) {
	clear(buf)
	aa := 1
	if n <= 96 {
		aa = 3
	} else if n <= 160 {
		aa = 2
	}
	pixels := n * n * aa * aa
	if len(mem.skin) < pixels {
		mem.skin = make([]surface, pixels)
	}
	if len(mem.mask) < n*n {
		mem.inkRows = make([]span, n)
		mem.mask = make([]byte, n*n)
		mem.coverage = make([]float64, n)
		mem.rows = make([]row, n*samples)
	}
	if len(mem.spans) < n*aa {
		mem.spans = make([]span, n*aa)
	}
	clear(mem.inkRows[:n])
	t, g, q := c.t, c.gait, c.phase
	idle := t - c.last
	sit := c.settle
	if !c.started {
		sit = ease((idle - 1.2) / .55)
	}
	nap := ease((idle - 5.2) / .9)
	if c.wake > 0 {
		nap = ease(c.wake / .6)
		sit = nap
	}
	rest := c.resting
	down := nap + .65*rest.lie*(1-nap)
	stretch := rest.stretch
	doze := rest.doze * (1 - down)
	sit *= 1 - .68*stretch
	press := c.stamp()
	hold := c.hold
	strike := press.press * (1 - hold)
	compress := strike*6 - press.lift*1.85
	if c.behavior.Pet.feline() {
		compress -= (2.1*press.lift + 5.2*press.rebound) * (1 - hold)
	}
	if c.paired {
		compress += 1.85*strike - 1.6*press.lift
	}
	roll := c.tumble()
	tuck := roll.tuck
	flop := c.stumble()
	g *= 1 - max(tuck, flop, nap)
	g *= 1 - .7*strike
	sit *= 1 - max(hold, tuck, flop)
	angle := c.shiver*.14*math.Sin(t*39) + c.tilt*.10*math.Sin(c.body)*(1-tuck)
	z := float64(n) / 128
	r := z * (1 - .035*tuck - .08*flop)
	sn, cs := math.Sincos(angle)
	p := canvas{buf, n, z, cs * r, sn * r, 1, 64 * z, (64 + 3*flop) * z, 1, mem}
	pet := c.behavior.Pet
	if pet == "" {
		pet = Bobtail
	}
	f := pet.colors(palette)
	breath := math.Sin(t * 3)
	bounce := g * (1.8*math.Cos(q*2) - .8)
	hop := 0.
	if pet == Rabbit {
		hop = g * max(0, math.Sin(q))
		bounce = 1.5*g - 9*hop
	}
	// One orthographic camera handles yaw, pitch, roll and depth sorting.
	camera := roll.camera(basis(-c.cameraYaw).pitch(-.225).roll(-angle))
	if flop > 0 {
		tip := somersault{axis: c.body - math.Pi/2, angle: flop * (2.78 + .1*math.Sin(17*t))}
		camera = tip.camera(camera)
		camera.origin = camera.down.mul(-3 * flop)
	}
	scale := r * modelScale
	world := scene{mem.skin[:pixels], n * aa, aa, scale * float64(aa), camera, mem.spans[:n*aa]}
	if pet == Storm {
		world.storm(p, c, palette, joints, scale, g, sit, down, tuck)
		return
	}
	compact := max(down, tuck)
	body := basis(c.body)
	yaw := c.head
	if !c.started && !c.directed {
		yaw += arc(.09*math.Sin(c.body)-yaw) * sit
	}
	sway := g * math.Sin(q)
	slow := c.travel.stalk * g * (1 - tuck)
	sway += 2.15 * slow * math.Sin(q-.47)
	hip := body.at(-sway, 7+bounce+sit*12+down*3-4*stretch+breath*.5-9*tuck-5*flop, -16+6*sit+6*tuck-8*down)
	shoulder := body.at(sway, 3+bounce*.8-8*sit+20*down+4*hold+10*stretch+5*doze+compress, 13-7*sit-6*tuck+4*down+3*stretch)
	head := basis(yaw).pitch(-.15 + .06*c.look + .08*strike + .09*down - .24*rest.voice + .10*stretch).roll(.045*math.Sin(3*t)*sit + .03*g*math.Sin(q) + math.Copysign(.285, c.body)*rest.tilt)
	head.origin = shoulder.add(head.forward.mul(6 + 3*down))
	head.origin.y = -13 + bounce*.60 - 7*sit + 33*down + breath*.65 + 4*hold + compress*.9 + 6*tuck + 7*doze + 9*stretch - 2*rest.voice
	if pet == Golden {
		head.origin.y -= 10.5 * (1 - compact)
		head = head.pitch(.007)
		shoulder.y -= 1.5 * (1 - compact)
	} else if pet == Rabbit {
		head.origin.y = max(-13, head.origin.y+3)
		hip = hip.add(body.forward.mul(5))
	}
	rig := skeleton{
		joints: joints, body: body, head: head, hip: hip, shoulder: shoulder,
		sit: sit, nap: down, tuck: compact, doze: doze, stretch: stretch,
		hold: hold, strike: strike, phase: q, gait: g, voice: rest.voice,
		ground: 32 - 9*hop - 15*tuck - 7*flop,
	}
	rig.hip.y += 1.6 * slow * math.Sin(2*q-.55)
	rig.shoulder.y -= 1.6 * slow * math.Sin(2*q)
	rig.head.origin = rig.head.origin.add(body.right.mul(-.48 * sway))
	rig.bend(c)
	roll.shape(&rig)
	if flop > 0 {
		rig.head = rig.head.pitch(.29 * flop)
		rig.head.origin.y += 6 * flop
		rig.arch += 3 * flop
		rig.ground -= 4 * flop
	}
	if c.started && c.reach() > 0 {
		// Lead with the chest, with less motion at the hips. The paw
		// solves the remaining distance in the same camera as the body.
		lean := world.cam.right.mul(max(-12., min(12., c.hitX*.34)) * c.reach())
		rig.shoulder = rig.shoulder.add(lean)
		// Keep the raised paw beside the face at the top of a display.
		rig.head.origin = rig.head.origin.add(lean.mul(.72 * ease((c.hitY+12)/24)))
		rig.hip = rig.hip.add(lean.mul(.22))
	}
	world.torso(rig, f, pet)
	feet := world.legs(rig, c, f)
	world.tail(rig, c, f)
	world.face(rig, pet, f, t)
	world.resolve(p, rig, f, pet, eyes(pet, f, max(c.blink, .78*roll.flight, .93*rest.doze, .42*stretch, nap)))
	if nap > .75 {
		anchor := world.cameraPoint(rig.head.origin)
		hx, hy := anchor.x, anchor.y
		for i := 0.; i < 2; i++ {
			x, y := min(43., hx+24)+8*i, hy-28-11*i+2*math.Sin(t*3-i)
			for _, dy := range []float64{0, 6} {
				p.limb(solid(coal.light), x, y+dy, x+3, y+dy, x+6, y+dy, 1, 1)
			}
			p.limb(solid(coal.light), x, y+6, x+3, y+3, x+6, y, 1, 1)
		}
	}
	if flop > .45 {
		// Stars hover above the projected head and never rotate with it.
		anchor := world.cameraPoint(rig.head.origin)
		mark := p
		mark.a, mark.b, mark.oy = scale, 0, float64(n)/2
		weight := ease((flop - .45) / .45)
		for i := 0.; i < 3; i++ {
			a := t*5 + tau*i/3
			x := max(-38., min(38., anchor.x)) + 14*math.Cos(a)
			y := max(-45., min(-15., anchor.y-30)) + 5*math.Sin(a)
			mark.oval(solid(gold), x, y, 1.3*weight, 3.7*weight)
			mark.oval(solid(gold), x, y, 3.7*weight, 1.3*weight)
		}
	}
	p.outline()
	p.impactAt(c, feet, scale)
	if joints != nil {
		joints.draw(p, world, scale)
	}
}
