package animation

import (
	"math"
	"sync"
)

// Paths are quadratic splines in a 128-unit rig. Rasterize directly into
// the backing pixels. Three vertical samples and exact horizontal coverage
// keep thin details visible at fractional display scales.
type ink uint32
type paint struct{ light, shade ink }

func solid(c ink) paint { return paint{c, c} }

type point struct{ x, y float64 }
type row struct {
	xs    [24]float64
	count int
}

const samples = 3

type scratch struct {
	skin     []surface
	spans    []span
	inkRows  []span
	rows     []row
	coverage []float64
	mask     []byte
	disk     []offset
	diskSize int
}

var pool = sync.Pool{New: func() any { return new(scratch) }}

type canvas struct {
	pix                            []byte
	n                              int
	z, a, b, flip, ox, oy, opacity float64
	*scratch
}

func (p canvas) project(x, y float64) point {
	x *= p.flip
	return point{p.ox + p.a*x - p.b*y, p.oy + p.b*x + p.a*y}
}
func (p canvas) at(x, y, tilt float64) canvas {
	o := p.project(x, y)
	p.ox, p.oy = o.x, o.y
	s, c := math.Sincos(tilt * p.flip)
	p.a, p.b = p.a*c-p.b*s, p.b*c+p.a*s
	return p
}
func (p canvas) line(a, b point) {
	if a.y > b.y {
		a, b = b, a
	}
	lo := max(0, int(math.Ceil(a.y*samples-.5)))
	hi := min(p.n*samples, int(math.Ceil(b.y*samples-.5)))
	if lo >= hi {
		return
	}
	dx := (b.x - a.x) / ((b.y - a.y) * samples)
	x := a.x + (float64(lo)+.5-a.y*samples)*dx
	for j := lo; j < hi; j++ {
		r := &p.rows[j]
		i := r.count
		for i > 0 && r.xs[i-1] > x {
			r.xs[i] = r.xs[i-1]
			i--
		}
		r.xs[i] = x
		r.count++
		x += dx
	}
}
func (p canvas) shape(col paint, x, y float64, curves ...float64) {
	first := p.project(x, y)
	prev := first
	low, high, left, right := first.y, first.y, first.x, first.x
	for i := 0; i < len(curves); i += 4 {
		ctrl := p.project(curves[i], curves[i+1])
		end := p.project(curves[i+2], curves[i+3])
		start := prev
		// Increase subdivision only where curvature is visible in device pixels.
		dx, dy := start.x-2*ctrl.x+end.x, start.y-2*ctrl.y+end.y
		steps := max(2, int(math.Sqrt(1.8*(math.Abs(dx)+math.Abs(dy))))+1)
		for j := 1; j <= steps; j++ {
			u := float64(j) / float64(steps)
			v := 1 - u
			pt := point{v*v*start.x + 2*u*v*ctrl.x + u*u*end.x, v*v*start.y + 2*u*v*ctrl.y + u*u*end.y}
			low, high = min(low, pt.y), max(high, pt.y)
			left, right = min(left, pt.x), max(right, pt.x)
			p.line(prev, pt)
			prev = pt
		}
	}
	p.line(prev, first)
	if high <= low || right <= left {
		return
	}
	coverage := p.opacity * 255 / samples
	sx := 1.33 / (right - left)
	sy := 1.02 / (high - low)
	for j := max(0, int(low)); j < min(p.n, int(high)+1); j++ {
		lo, hi := p.n, 0
		for k := 0; k < samples; k++ {
			r := &p.rows[samples*j+k]
			for i := 1; i < r.count; i += 2 {
				a, b := max(0., r.xs[i-1]), min(float64(p.n), r.xs[i])
				if b <= a {
					continue
				}
				l, h := int(a), min(p.n-1, int(b))
				lo, hi = min(l, lo), max(h+1, hi)
				for w := l; w <= h; w++ {
					p.coverage[w] += min(b, float64(w+1)) - max(a, float64(w))
				}
			}
			r.count = 0
		}
		p.inkRows[j].include(lo, hi)
		v := (float64(j)+.5-low)*sy - .23
		for i := lo; i < hi; i++ {
			cov := min(255, uint32(p.coverage[i]*coverage+.5))
			p.coverage[i] = 0
			if cov == 0 {
				continue
			}
			at := (j*p.n + i) * 4
			dst := p.pix[at : at+4 : at+4]
			u := (float64(i)+.5-left)*sx - .47
			shade := uint32(min(1., u*u+v*v) * 256)
			for k := 0; k < 3; k++ {
				a, b := uint32(byte(col.light>>(8*k))), uint32(byte(col.shade>>(8*k)))
				c := (a*(256-shade) + b*shade + 128) >> 8
				dst[k] = byte((c*cov + uint32(dst[k])*(255-cov) + 127) / 255)
			}
			dst[3] = byte(cov + (uint32(dst[3])*(255-cov)+127)/255)
		}
	}
}
func (p canvas) oval(c paint, x, y, w, h float64) {
	const k = .41421356237
	a, b := w/math.Sqrt2, h/math.Sqrt2
	p.shape(c, x+w, y, x+w, y+k*h, x+a, y+b, x+k*w, y+h, x, y+h, x-k*w, y+h, x-a, y+b, x-w, y+k*h, x-w, y, x-w, y-k*h, x-a, y-b, x-k*w, y-h, x, y-h, x+k*w, y-h, x+a, y-b, x+w, y-k*h, x+w, y)
}

// Sweep a tapered limb around a moving joint, with a round paw.
func (p canvas) limb(c paint, x, y, kx, ky, u, v, w, h float64) {
	angle := math.Atan2(v-y, u-x)
	s, a := math.Sincos(angle)
	dx, dy := -s*w, a*w
	ex, ey := -s*h, a*h
	p.shape(c, x+dx, y+dy, kx+dx, ky+dy, u+ex, v+ey, u+ex+a*h, v+ey+s*h, u+a*h, v+s*h, u-ex+a*h, v-ey+s*h, u-ex, v-ey, kx-dx, ky-dy, x-dx, y-dy, x-dx-a*w, y-dy-s*w, x-a*w, y-s*w, x+dx-a*w, y+dy-s*w, x+dx, y+dy)
}

type offset struct {
	delta int
	dx    int32
	alpha uint32
}

// The projection scale is n/128 and does not change during a turn.
func (p canvas) rim(radius float64, r int) []offset {
	if p.diskSize == p.n {
		return p.disk
	}
	disk := p.disk[:0]
	n := p.n
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			a := sat(radius + .5 - math.Hypot(float64(x), float64(y)))
			if a > 0 {
				disk = append(disk, offset{y*n + x, int32(x), uint32(a*255 + .5)})
			}
		}
	}

	p.disk, p.diskSize = disk, n
	return disk
}

// Dilate the combined silhouette once. Internal seams never receive a rim.
func (p canvas) outline() {
	radius := max(1., p.z*2.35)
	n := p.n

	r := int(radius + 1)
	disk := p.rim(radius, r)
	// Limit both passes to the projected model and any flat accents.
	// The second pass also includes the halo outside those bounds.
	left, top, right, bottom := n, n, 0, 0
	for y := 1; y < n-1; y++ {
		line := p.inkRows[y]
		if line.hi == 0 {
			continue
		}
		top, bottom = min(top, y), y+1
		left, right = min(left, line.lo), max(right, line.hi)
		for x := max(1, line.lo); x < min(n-1, line.hi); x++ {
			k := y*n + x
			i := k*4 + 3
			a := p.pix[i]
			if a == 0 || a == 255 && p.pix[i-4] == 255 && p.pix[i+4] == 255 && p.pix[i-4*n] == 255 && p.pix[i+4*n] == 255 {
				continue
			}
			// A linear offset is safe away from the canvas edge. Near
			// the edge, clip each row so it cannot wrap to the next.
			if x < r || x >= n-r || y < r || y >= n-r {
				for _, o := range disk {
					j := k + o.delta
					if uint(j) >= uint(n*n) || uint(x+int(o.dx)) >= uint(n) {
						continue
					}
					p.mask[j] = max(p.mask[j], byte((uint32(a)*o.alpha+127)/255))
				}
				continue
			}
			if a == 255 {
				for _, o := range disk {
					j := k + o.delta
					p.mask[j] = max(p.mask[j], byte(o.alpha))
				}
				continue
			}
			for _, o := range disk {
				j := k + o.delta
				p.mask[j] = max(p.mask[j], byte((uint32(a)*o.alpha+127)/255))
			}
		}
	}
	if bottom == 0 {
		return
	}
	left, right = max(0, left-r), min(n, right+r)
	for y := max(0, top-r); y < min(n, bottom+r); y++ {
		start := y*n + left
		line := p.mask[start : y*n+right]
		for x, m := range line {
			i := start + x
			if m == 0 {
				continue
			}
			dst := p.pix[i*4 : i*4+4]
			a := byte((int(m)*int(255-dst[3]) + 127) / 255)
			dst[0] += a
			dst[1] += a
			dst[2] += a
			dst[3] += a
		}
		clear(line)
	}
}
