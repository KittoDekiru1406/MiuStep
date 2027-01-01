package animation

import "math"

type skeleton struct {
	joints                                                                  *boneMap
	curl                                                                    float64
	run, pull, bank, brake, arch, follow                                    float64
	body, head                                                              axes
	hip, shoulder                                                           vec
	sit, nap, tuck, doze, stretch, hold, strike, phase, gait, ground, voice float64
}

func (r *scanPlane) calico(h vec, x, depth float64, base paint) paint {
	// The cream blaze tapers between the ears. Keep flank markings below
	// the shoulder even when the seated spine is nearly vertical.
	if h.dot(h) < 565 && h.y < 18 {
		side, shade := 1., ginger
		if h.x < 0 {
			side, shade = -1, coal
		}
		edge := 3.9 + .62*side + .017*(h.y+5)*(h.y+5)
		bottom := 5.4 - .7*side - .044*(h.x-side*11)*(h.x-side*11)
		weight := sat((math.Abs(h.x)-edge)*.75) * sat((bottom-h.y)*.69) * sat((h.z+7)*.25)
		return blendPaint(base, shade, weight)
	}
	// The flank markings depend on just the vertical and depth axes.
	y := r.origin.y + r.right.y*x + r.forward.y*depth
	if y < -17 || y > 10 {
		return base
	}
	z := r.origin.z + r.right.z*x + r.forward.z*depth
	spot := (y+5)*(y+5) + .86*(z+5)*(z+5)
	if spot >= 180 {
		return base
	}
	patch := blendPaint(ginger, coal, sat((spot-93+5*z-6*y)*.058))
	return blendPaint(base, patch, sat((180-spot)*.04))
}

func (s *scene) torso(r skeleton, f coat, pet Species) {
	hip, chest := r.hip, r.shoulder
	width, depth, neck := 15.2, 16.1, 12.6
	switch pet {
	case Golden:
		width, depth, neck = 14.4, 15.5, 12.9
	case Shiba:
		width, depth, neck = 14.6, 15.7, 12.3
	case Rabbit:
		width, depth, neck = 16, 14.6, 11.2
	case Shorthair:
		width, depth, neck = 14.1, 14.9, 12
	}
	middle := along(hip, chest, .48)
	middle.y -= 1.2 + r.arch
	if pet == Bobtail || pet == Shorthair {
		// A continuous lower belly and a soft taper into the haunches.
		middle.y += 1.4 * (1 - r.tuck)
		width += .7 * r.sit
		depth += .6 * r.sit
	}
	middle = middle.add(r.body.right.mul(2.2 * r.bank))
	r.joints.chain(spineColor, hip, middle, chest, along(chest, r.head.origin, .54), r.head.origin, r.head.at(0, 5, 16))
	spine := chest.sub(hip).unit()
	across := spine.cross(r.body.right).cross(spine).unit()
	s.ellipsoid(middle, across.mul(width), spine.cross(across).mul(depth), spine.mul(.5*math.Sqrt(chest.sub(hip).dot(chest.sub(hip)))+10), f.fur, 6)
	s.muscle(hip, chest, width-1, 9, f.fur, 5)
	// The neck flares into the chest and narrows under the jaw. Use
	// the shoulder as the common root even when the head turns away.
	s.sweep(chest, r.head.origin, neck+1, neck*.81, f.fur, 10)
	if pet == Shiba {
		bib := r.head
		bib.origin = chest
		s.ball(bib, 0, 1, 8, 10.4, 14, 7.5, cream, 4)
	}
}

func (s *scene) tail(r skeleton, c pose, f coat) {
	a := basis(c.trail - .24*r.bank)
	// The tail grows out of the sacrum. Its base stays on the spine
	// while the distal segments trail through a turn.
	root := r.hip.add(r.body.forward.mul(-8))
	root.y -= 3.4
	r.joints.chain(tailColor, r.hip, root)
	a.origin = root
	g := r.gait
	awake := 1 - r.tuck
	wag := (math.Sin(3*c.t) + .6*g*math.Sin(c.phase-.9)) * awake
	dogWag := math.Sin(6*c.t-.6) * (1 + .45*g + .18*r.voice) * awake
	scale := (1 - .68*r.tuck + .26*r.curl) * (1 - .1*r.run - .075*r.pull)
	switch c.behavior.Pet {
	case Golden, Shorthair:
		cat := c.behavior.Pet == Shorthair
		if !cat {
			wag = .42*wag + .77*dogWag
		}
		height := mix(-14+5*wag, 12, r.sit)
		length := 23. + 4*r.sit
		thick := 6.8
		if cat {
			height = mix(-35+3*wag, 13, r.sit)
			// Let the long tail unfurl beside the haunches when sitting.
			length += 6*r.sit*(1-r.tuck) - 4
			thick = 3.9
		}
		height += 8*r.follow - 9*r.brake + 3*r.run*math.Sin(r.phase-.8)
		height += 16 * r.curl
		mid := a.at((4+3*wag-4*r.bank)*scale, (6+10*r.sit-6*r.follow+12*r.curl)*scale, -15*scale)
		tip := a.at((10+9*wag)*scale, height*scale, -length*scale)
		prev := root
		rad := thick
		for j := 1; j <= 7; j++ {
			u := float64(j) / 7
			b := along(along(root, mid, u), along(mid, tip, u), u)
			// A traveling wave, strongest at the tip. The base never slides.
			b = b.add(a.right.mul(2.8 * u * u * scale * awake * math.Sin(6*c.t-3.2*u)))
			w := mix(thick, 2, u*u)
			if !cat {
				w += 1.7 * math.Sin(math.Pi*u)
				if j >= 2 && j <= 5 && j != 4 {
					tuft := b.add(a.forward.mul((-5.8 + 3*u) * scale))
					tuft.y += (10 - u*3 + 1.6*math.Sin(4*u)) * scale
					s.sweep(prev, tuft, w*.91, .84, f.fur, 2.7)
				}
			}
			r.joints.chain(tailColor, prev, b)
			s.sweep(prev, b, rad, w, f.fur, 1.15)
			rad = w
			prev = b
		}
	case Shiba:
		prev := root
		for i := 1; i <= 8; i++ {
			u := float64(i) * .65
			v := float64(i) / 8
			b := a.at(3*math.Sin(u/2)+6*v*dogWag, -7+7*math.Cos(u)+v*wag, -5-7*math.Sin(u))
			col := f.fur
			if i >= 7 {
				col = cream
			}
			r.joints.chain(tailColor, prev, b)
			s.sweep(prev, b, 5.55, 5.55, col, 1.1)
			prev = b
		}
	default:
		col := coal
		if c.behavior.Pet == Rabbit {
			col = cream
		}
		tip := a.at(2.2*wag, -1.3*wag, -6)
		r.joints.chain(tailColor, root, tip)
		s.sweep(root, tip, 5, 6.7, col, 4)
		s.ball(a, 2.2*wag, -1.3*wag, -6, 7.4, 7.6, 7.8, col, 3)
		if c.behavior.Pet != Rabbit {
			s.ball(a, 2.2*wag, -3-1.3*wag, -9, 5.2, 5, 5.2, ginger, 2)
		}
	}
}
