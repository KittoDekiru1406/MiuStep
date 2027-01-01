package animation

import "math"

// Orthographic camera coordinates: right, down, towards the viewer.
// All geometry, including facial features, takes part in the same depth test.
type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec         { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) sub(b vec) vec         { return vec{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec) mul(k float64) vec     { return vec{a.x * k, a.y * k, a.z * k} }
func (a vec) dot(b vec) float64     { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) cross(b vec) vec       { return vec{a.y*b.z - b.y*a.z, a.z*b.x - b.z*a.x, a.x*b.y - b.x*a.y} }
func (a vec) unit() vec             { return a.mul(1 / math.Sqrt(max(1e-12, a.dot(a)))) }
func along(a, b vec, t float64) vec { return a.add(b.sub(a).mul(t)) }

type axes struct{ origin, right, down, forward vec }

func basis(yaw float64) axes {
	s, c := math.Sincos(yaw)
	return axes{vec{}, vec{c, 0, -s}, vec{0, 1, 0}, vec{s, 0, c}}
}
func (a axes) at(x, y, z float64) vec {
	return a.origin.add(a.right.mul(x)).add(a.down.mul(y)).add(a.forward.mul(z))
}
func (a axes) local(v vec) vec {
	d := v.sub(a.origin)
	return vec{d.dot(a.right), d.dot(a.down), d.dot(a.forward)}
}
func (a axes) pitch(angle float64) axes {
	s, c := math.Sincos(angle)
	a.down, a.forward = a.down.mul(c).sub(a.forward.mul(s)), a.forward.mul(c).add(a.down.mul(s))
	return a
}
func (a axes) roll(angle float64) axes {
	s, c := math.Sincos(angle)
	a.right, a.down = a.right.mul(c).add(a.down.mul(s)), a.down.mul(c).sub(a.right.mul(s))
	return a
}

// Express the camera in local coordinates once per pose. The origin
// includes translation, while axis vectors represent only rotation.
func (a axes) relativeTo(ref axes) axes {
	origin := ref.local(a.origin)
	ref.origin = vec{}
	return axes{origin, ref.local(a.right), ref.local(a.down), ref.local(a.forward)}
}

// All points on one scanline share the same vertical coordinate.
type scanPlane struct{ origin, right, forward vec }

func (a axes) atRow(y float64) scanPlane {
	return scanPlane{a.origin.add(a.down.mul(y)), a.right, a.forward}
}
func (a *scanPlane) sample(x, z float64) vec {
	return a.origin.add(a.right.mul(x)).add(a.forward.mul(z))
}

type surface struct {
	z, light, alpha float32
	color           paint
}

// A first hit or an opaque hit clear of the joint needs no blending.
func (prev *surface) replace(depth, diff, blend, light, opacity float64, col paint) bool {
	if prev.alpha > 0 && (diff < blend || opacity < 1) {
		return false
	}
	*prev = surface{float32(depth), float32(light), float32(opacity), col}
	return true
}

type scene struct {
	skin          []surface
	size, samples int
	scale         float64
	cam           axes
	spans         []span
}

// Track a conservative half-open interval per scanline. Every primitive
// obtains its depth row here, including the flat weapon faces.
type span struct{ lo, hi int }

func (b *span) include(lo, hi int) {
	if hi <= lo {
		return
	}
	if b.hi == 0 || lo < b.lo {
		b.lo = lo
	}
	b.hi = max(b.hi, hi)
}
func (s *scene) scanline(j, lo, hi int) []surface {
	s.spans[j].include(lo, hi)
	return s.skin[j*s.size : (j+1)*s.size]
}

func (s *scene) cameraPoint(a vec) vec { return s.cam.local(a) }
func (s *scene) ball(a axes, x, y, z, w, h, d float64, col paint, k float64) {
	s.ellipsoid(a.at(x, y, z), a.right.mul(w), a.down.mul(h), a.forward.mul(d), col, k)
}

// A prolate volume around two anatomical landmarks.
func (s *scene) muscle(a, b vec, radius, end float64, col paint, blend float64) {
	v := b.sub(a)
	length := math.Sqrt(v.dot(v))
	if length < .0001 {
		s.ellipsoid(a, vec{radius, 0, 0}, vec{0, radius, 0}, vec{0, 0, radius}, col, blend)
		return
	}
	v = v.mul(1 / length)
	ref := vec{0, 1, 0}
	if math.Abs(v.y) > .9 {
		ref = vec{1, 0, 0}
	}
	u := v.cross(ref).unit()
	s.ellipsoid(along(a, b, .5), v.mul(.5*length+end), u.mul(radius), v.cross(u).mul(radius), col, blend)
}

// Solve each camera ray against an oriented ellipsoid. The projected
// covariance gives the screen ellipse, and its Schur complement gives
// the depth above the central plane. No tessellation or angle buckets.
func (s *scene) ellipsoid(center, u, v, w vec, col paint, blend float64) {
	p := s.cameraPoint(center)
	// Translation applies to the centre, never to the three radii.
	axes := s.cam
	axes.origin = vec{}
	u, v, w = axes.local(u), axes.local(v), axes.local(w)
	x := vec{u.x, v.x, w.x}
	y := vec{u.y, v.y, w.y}
	z := vec{u.z, v.z, w.z}
	xx, xy, yy := x.dot(x), x.dot(y), y.dot(y)
	det := xx*yy - xy*xy
	if det < 1e-9 {
		return
	}
	m, n, o := yy/det, -xy/det, xx/det
	xz, yz := x.dot(z), y.dot(z)
	sx, sy := m*xz+n*yz, n*xz+o*yz
	height := math.Sqrt(max(0, z.dot(z)-sx*xz-sy*yz))
	t := s.scale
	half := float64(s.size) / 2
	cx, cy := half+p.x*t-.5, half+p.y*t-.5
	hy := math.Sqrt(yy)*t + 1
	// At each height the projected ellipse is a single interval. Pad
	// that interval by one pixel, then use the original coverage test.
	skew, widthScale := xy/yy, math.Sqrt(det)/yy*t
	y0, y1 := max(0, int(cy-hy)), min(s.size, int(cy+hy)+1)
	step := 1 / t
	for j := y0; j < y1; j++ {
		dy := (float64(j) - cy) * step
		mid := cx + t*skew*dy
		radius := 1 + widthScale*math.Sqrt(max(0, yy-dy*dy))
		x0, x1 := max(0, int(mid-radius)), min(s.size, int(mid+radius)+1)
		if x1 <= x0 {
			continue
		}
		row := s.scanline(j, x0, x1)
		for i := x0; i < x1; i++ {
			dx := (float64(i) - cx) * step
			gx, gy := m*dx+n*dy, n*dx+o*dy
			q := 1 - dx*gx - dy*gy
			if q <= 0 {
				continue
			}
			root := math.Sqrt(q)
			depth := p.z + sx*dx + sy*dy + height*root
			prev := &row[i]
			diff := depth - float64(prev.z)
			if prev.alpha > 0 && diff <= -blend {
				// A hidden surface still covers the subpixels left clear by
				// the silhouette in front. Do not outline an interior seam.
				if prev.alpha < 1 {
					prev.alpha = max(prev.alpha, float32(min(1, q*t/(math.Abs(gx)+math.Abs(gy)+.00001))))
				}
				continue
			}
			// Outward gradient, scaled to avoid division at the silhouette.
			nx, ny, nz := height*gx-sx*root, height*gy-sy*root, root
			len2 := nx*nx + ny*ny + nz*nz
			light := (-.39*nx - .68*ny + .62*nz) / math.Sqrt(len2)
			opacity := min(1, q*t/(math.Abs(gx)+math.Abs(gy)+.00001))
			if !prev.replace(depth, diff, blend, light, opacity, col) {
				prev.merge(depth, diff, blend, light, opacity, col)
			}
		}
	}
}

func pigment(f paint, shade uint32) ink {
	a, b := uint32(f.light), uint32(f.shade)
	rb := (((a&0xff00ff)*(256-shade) + (b&0xff00ff)*shade) >> 8) & 0xff00ff
	g := (((a&0xff00)*(256-shade) + (b&0xff00)*shade) >> 8) & 0xff00
	return ink(rb | g)
}

func (s *scene) resolve(p canvas, rig skeleton, f coat, pet Species, gaze expression) {
	k := s.samples
	inv := 1 / s.scale
	half := float64(s.size) / 2
	neck := rig.head.local(rig.shoulder)
	head := s.cam.relativeTo(rig.head)
	flank := rig.body
	flank.origin = flank.origin.add(rig.hip)
	flank = s.cam.relativeTo(flank)
	offset := int(3 * s.scale)
	for j, b := range s.spans {
		if b.hi == 0 {
			continue
		}
		rowShade := .47 * (float64(j)/float64(s.size) - .43)
		rowIndex := (j / k) * p.n
		p.inkRows[j/k].include(b.lo/k, (b.hi+k-1)/k)
		row := s.skin[j*s.size : (j+1)*s.size]
		y := (float64(j) + .5 - half) * inv
		faceRow, flankRow := head.atRow(y), flank.atRow(y)
		for i := b.lo; i < b.hi; i++ {
			v := &row[i]
			if v.alpha == 0 {
				continue
			}
			c := v.color
			var h vec
			if pet != Storm {
				x, z := (float64(i)+.5-half)*inv, float64(v.z)
				h = faceRow.sample(x, z)
				if pet == Bobtail && c == f.fur {
					c = flankRow.calico(h, x, z, c)
				}
			}
			brightness := .49 + .365*float64(v.light) + .005*float64(v.z) - rowShade
			// Soft contact shadows below the jaw and between overlapping legs.
			if j >= offset {
				above := &s.skin[(j-offset)*s.size+i]
				if above.alpha > 0 {
					brightness -= .18 * sat((float64(above.z-v.z)-2)/8)
				}
			}
			if pet == Golden && c.shade != c.light {
				// Warm side planes on the cheeks and a paler blaze above the nose.
				brightness += .17 * sat(1-math.Abs(h.x)*.12) * sat((h.z-8)/8)
				brightness -= .18 * sat((math.Abs(h.x)-10)/6) * sat((h.y+11)/10) * sat((h.z-6)/6) * sat((17-h.y)/9)
				c = rig.collar(h, neck, c)
			}
			brightness = .5 + 1.09*(brightness-.5)
			color := pigment(c, uint32(256*sat(1-brightness)))
			if pet != Storm && h.z > 7 && h.y > 3 && h.y < 12 {
				x, y := math.Abs(h.x)-13.6, h.y-7.3
				color = tint(color, 0xf67867, .21*sat(1-x*x/22-y*y/8)*sat((h.z-7)/4))
			}
			if pet != Storm && eyeRegion(h) {
				color = gaze.paint(h, color)
			}
			// With one sample the output pixel has exactly one writer.
			// Most of the coat is opaque and needs no premultiplication.
			if k == 1 && v.alpha == 1 {
				dst := p.pix[4*(rowIndex+i) : 4*(rowIndex+i)+4]
				dst[0], dst[1], dst[2], dst[3] = byte(color), byte(color>>8), byte(color>>16), 255
				continue
			}
			a := uint32(float64(v.alpha)*255 + .5)
			if k > 1 {
				// Distribute the rounding remainder across the pixel. Fully
				// opaque samples must sum to exactly 255, also on a 3x3 grid.
				a = (a + uint32(k*k-1-(j%k)*k-i%k)) / uint32(k*k)
			}
			idx := 4 * (rowIndex + i/k)
			dst := p.pix[idx : idx+4]
			dst[0] += byte((uint32(byte(color))*a + 127) / 255)
			dst[1] += byte((uint32(byte(color>>8))*a + 127) / 255)
			dst[2] += byte((uint32(byte(color>>16))*a + 127) / 255)
			dst[3] += byte(a)
		}
	}
	// Shadows read earlier scanlines. Recycle only after the last read,
	// while the old stride is still known, even if the next size changes.
	for j, b := range s.spans {
		if b.hi != 0 {
			clear(s.skin[j*s.size+b.lo : j*s.size+b.hi])
		}
	}
	clear(s.spans)
}

// A linearly tapered swept sphere has rounded caps and a conical
// midsection. Maximize depth along the axis analytically at each sample.
func (s *scene) sweep(from, to vec, ra, rb float64, col paint, k float64) {
	a, b := s.cameraPoint(from), s.cameraPoint(to)
	v, dr := b.sub(a), rb-ra
	t := s.scale
	h := float64(s.size)/2 - .5
	x0, x1 := max(0, int(h+min(a.x-ra, b.x-rb)*t)), min(s.size, int(h+max(a.x+ra, b.x+rb)*t)+1)
	y0, y1 := max(0, int(h+min(a.y-ra, b.y-rb)*t)), min(s.size, int(h+max(a.y+ra, b.y+rb)*t)+1)
	c := v.x*v.x + v.y*v.y - dr*dr
	// These factors depend on the segment, not the camera ray.
	var axis, slope float64
	if c > .00001 {
		axis = 1 / c
		slope = 1 / (c + v.z*v.z)
	}
	step := 1 / t
	for j := y0; j < y1; j++ {
		dy := (float64(j)-h)*step - a.y
		row := s.scanline(j, x0, x1)
		for i := x0; i < x1; i++ {
			dx := (float64(i)-h)*step - a.x
			f := ra*ra - dx*dx - dy*dy
			g := dx*v.x + dy*v.y + ra*dr
			u := 0.
			if c > .00001 {
				disc := g*g + c*f
				if disc <= 0 {
					continue
				}
				u = sat((g + v.z*math.Sqrt(disc*slope)) * axis)
			} else {
				q := f + 2*g - c
				if q > 0 && (f <= 0 || v.z+math.Sqrt(q) > math.Sqrt(f)) {
					u = 1
				}
			}
			rad := ra + u*dr
			q := f + u*(2*g-c*u)
			if q <= 0 {
				continue
			}
			dz := math.Sqrt(q)
			depth := a.z + v.z*u + dz
			prev := &row[i]
			diff := depth - float64(prev.z)
			if prev.alpha > 0 && diff <= -k {
				if prev.alpha < 1 {
					prev.alpha = max(prev.alpha, float32(min(1, q*t/(1.8*rad))))
				}
				continue
			}
			light := (-.39*(dx-u*v.x) - .68*(dy-u*v.y) + .62*dz) / rad
			opacity := min(1, q*t/(1.8*rad))
			if !prev.replace(depth, diff, k, light, opacity, col) {
				prev.merge(depth, diff, k, light, opacity, col)
			}
		}
	}
}

func (prev *surface) merge(depth, diff, blend, light, opacity float64, col paint) {
	if prev.alpha > 0 {
		if diff < blend && blend > 0 {
			weight := .5 + .5*diff/blend
			light = mix(float64(prev.light), light, weight)
			depth = float64(prev.z) + weight*(diff+blend*(1-weight))
			if prev.color != col {
				weight = sat(2*weight - .5)
				prev.color = blendPaint(prev.color, col, weight)
			}
		} else if opacity < 1 && prev.color != col {
			prev.color = blendPaint(prev.color, col, opacity)
		} else {
			prev.color = col
		}
		opacity = max(opacity, float64(prev.alpha))
	} else {
		prev.color = col
	}
	prev.z, prev.light, prev.alpha = float32(depth), float32(light), float32(opacity)
}

func blendPaint(a, b paint, w float64) paint {
	t := uint32(256 * w)
	if t == 0 {
		return a
	}
	if t == 256 {
		return b
	}
	return paint{pigment(paint{a.light, b.light}, t), pigment(paint{a.shade, b.shade}, t)}
}
