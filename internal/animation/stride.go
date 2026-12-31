package animation

import "math"

// Walk in the ground plane. The same physical paw remains attached to
// its shoulder through the whole orbit, including the rear half.
func (s *scene) legs(r skeleton, c pose, f coat) contacts {
	var hits contacts
	for _, front := range []bool{false, true} {
		for _, side := range []float64{-1, 1} {
			a := r.body
			a.origin = r.hip
			phase := r.phase
			if front {
				a.origin = r.shoulder
				// The rear paw leaves first at walking speed. As speed rises,
				// the diagonal pair synchronizes into a trot.
				phase += math.Pi - 1.48*c.travel.stalk*(1-r.run)
				// The chest opens towards the viewer in the seated pose.
				a.right = along(a.right, r.head.right, .76*r.sit).unit()
				a.forward = a.right.cross(a.down)
			}
			if side > 0 {
				phase += math.Pi
			}
			if c.behavior.Pet == Rabbit {
				phase = r.phase
				if front {
					phase += .9
				}
			}
			swing := math.Cos(phase)
			lift := max(0, -math.Sin(phase))
			lift *= lift
			stride := r.gait * (1 - r.hold)
			if !front {
				stride = r.gait * (1 - .38*r.hold)
			}
			// Dogs lead through a bend. A bounding cat lands on its
			// forepaws together, then transfers weight to the hind pair.
			lead := side * (.26 + .13*r.bank)
			if c.behavior.Pet == Rabbit || c.behavior.Pet.feline() {
				lead = 0
			}
			bound := r.phase + lead
			if !front {
				bound += math.Pi - .38
			}
			swing = mix(swing, math.Cos(bound), r.run)
			lift = mix(lift, sat(.44-.76*math.Sin(bound)), r.run)
			// Place the shoulder socket inside the chest and let the upper
			// leg follow the stride before the elbow swings out.
			anchor := a.at((7.3+.75*stride)*side, -.6, stride*swing*1.6)
			reach := stride * (12 + 7.5*r.run) * swing
			if front {
				reach += 3 + 15*r.stretch + 4*r.doze + 11*r.brake
			} else {
				reach += 6*r.sit - 9*r.stretch - 13*r.pull + 4*r.brake
			}
			foot := a.at((9+1.7*r.brake)*side-2.5*r.bank, 0, reach)
			foot.y = r.ground - (9+1.5*r.run)*stride*lift - 2*r.pull
			press, curl := 0., 0.
			if front {
				if c.hits(side) {
					if c.impact > 0 {
						contact := foot.add(a.forward.mul(1.65))
						contact.y = r.ground + 14.1
						point := s.cameraPoint(contact)
						if c.started {
							point = vec{c.hitX / modelScale, c.hitY / modelScale, 0}
						}
						hits.add(point)
					}
					press = r.strike
					stamp := c.stamp()
					foot.y = mix(foot.y-6*stamp.lift, r.ground+10.5, press)
					if c.started {
						foot = s.strikePaw(c, side, foot, a.forward)
					}
					if c.behavior.Pet.feline() && !c.drag && c.spin == 0 && c.dizzy == 0 {
						curl = (stamp.lift + .46*stamp.rebound) * (1 - r.hold)
						if curl > 0 {
							foot = s.swat(c, a, foot, side, curl)
						}
					}
				}
				x, y := c.aimX, c.aimY
				if !c.started && x == 0 && y == 0 {
					x, y = 48, 28
				}
				// On a horizontal pull keep the paws below the muzzle.
				// Ease out the bias for vertical pulls and near screen edges.
				clearance := (1 - ease((math.Abs(y)-7)/31)) * ease(math.Abs(x)/38)
				target := vec{max(-47, min(47, x*.87+4*side)), max(-34, min(37, y-5-3*side+16*clearance)), foot.z}
				foot = reachPaw(anchor, foot, target, a.forward, r.hold)
			}
			folded := anchor.add(vec{0, 5 + 10*r.curl, 0})
			if front {
				folded = folded.add(a.forward.mul(1.8 * r.curl))
			} else {
				folded = folded.add(a.forward.mul(9 * r.curl))
			}
			foot = along(foot, folded, r.tuck)
			fold := 1.
			if front {
				fold = -1
			}
			knee := along(anchor, foot, .51).add(a.forward.mul(fold * (3.6 + stride*lift*3) * (1 - r.tuck)))
			knee.y += stride*lift - 2*r.run*lift
			knee.y += 6 * curl
			if front && c.started && c.hits(side) && c.hitY < 0 && c.reach() > 0 {
				// Arc around the cheek instead of intersecting the skull.
				outside := s.cam.at(math.Copysign(35, c.hitX), 8, 21)
				knee = along(knee, outside, c.reach())
			}
			if r.joints != nil {
				col := leftColor
				if side > 0 {
					col = rightColor
				}
				r.joints.chain(col, a.origin, anchor, knee, foot, foot.add(a.forward.mul(4)))
			}
			w := 7.
			if !front {
				w += 1.7 + 1.8*r.sit
			}
			if c.behavior.Pet == Golden {
				w += .6
			}
			s.sweep(anchor, knee, w+.7, 5.15, f.fur, 9)
			s.sweep(knee, foot, 5.2, 4.45, f.fur, 6)
			// Roll the toes under as the paw clears the ground, then
			// flatten it before contact. The heel remains at the ankle.
			a = a.pitch(.48*stride*lift*(1-r.tuck)*(1-press)*(.6-swing) - .72*curl)
			a.origin = foot
			paw := f.fur
			if c.behavior.Pet == Shiba {
				paw = cream
			}
			if c.behavior.Pet == Golden {
				paw = blendPaint(f.fur, paint{f.iris, pigment(f.fur, 167)}, .32)
			}
			s.ball(a, 0, .4, 1.65, 5.37+press*.55, 3.94-press*.4, 7.25+press, paw, 5)
		}
	}
	return hits
}

// Bend the wrist beside the cheek before the downswing. Apply this after
// aiming so the approach to the hotspot cannot flatten the arc. At contact
// the weight is zero and the pad lands exactly where strikePaw placed it.
func (s *scene) swat(c pose, a axes, foot vec, side, weight float64) vec {
	raised := a.at(14*side, 6, 18)
	if c.started {
		x := max(-32., min(32., c.hitX*.9)) + 3*side
		if c.paw >= 3 {
			x += 3 * side
		}
		raised = s.cam.at(x, 1, 33)
	}
	return along(foot, raised, weight)
}

// Invert the orthographic projection instead of treating a screen point
// as a world-space ankle. Aim the pad, leaving room for the toe and rim.
func (s *scene) strikePaw(c pose, side float64, foot, forward vec) vec {
	reach := c.reach()
	if reach <= 0 {
		return foot
	}
	x, y := c.hitX/modelScale, c.hitY/modelScale
	if c.paw >= 3 {
		x += side * 4.3
	}
	depth := s.cameraPoint(foot).z
	// At the upper screen edge, the raised paw passes in front of the face.
	if y < 0 {
		depth = max(depth, 26)
	}
	y -= math.Copysign(3.2, y)
	target := s.cam.at(max(-51., min(51., x)), max(-50., min(50., y)), depth).sub(forward.mul(1.65))
	return along(foot, target, reach)
}

// Pivot through the planted pose when a drag reverses. The pointer is a
// screen-space guide, so it can move behind the shoulder before the torso turns.
func reachPaw(anchor, planted, target, forward vec, hold float64) vec {
	if hold <= 0 {
		return planted
	}
	delta := target.sub(anchor)
	weight := ease((delta.dot(forward) + 10) / 13)
	const span = 34.
	if length := delta.dot(delta); length > span*span {
		target = anchor.add(delta.mul(span / math.Sqrt(length)))
	}
	return along(planted, target, hold*weight)
}
