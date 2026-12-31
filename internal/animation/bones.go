package animation

// Preview-only diagnostic. Store anchors at the places the anatomy is
// constructed, before projection. The desktop path passes a nil collector.
type bone struct {
	from, to vec
	color    ink
}
type boneMap []bone

const (
	spineColor ink = 0xeb9700
	earColor   ink = 0x008d6b
	leftColor  ink = 0xe6385c
	rightColor ink = 0x008acf
	tailColor  ink = 0x8241d6
)

func (b *boneMap) chain(color ink, joints ...vec) {
	if b == nil {
		return
	}
	for i := 1; i < len(joints); i++ {
		*b = append(*b, bone{joints[i-1], joints[i], color})
	}
}
func (bones boneMap) draw(p canvas, s scene, scale float64) {
	p.ox, p.oy = float64(p.n)/2, float64(p.n)/2
	p.a, p.b = scale, 0
	project := func(v vec) point { v = s.cameraPoint(v); return point{v.x, v.y} }
	for _, b := range bones {
		a, z := project(b.from), project(b.to)
		for _, r := range []float64{.89, .62} {
			col := b.color
			if r > .8 {
				col = 0x342438
			}
			p.limb(solid(col), a.x, a.y, (a.x+z.x)/2, (a.y+z.y)/2, z.x, z.y, r, r)
		}
	}
	for _, b := range bones {
		for _, v := range []vec{b.from, b.to} {
			q := project(v)
			p.oval(solid(b.color), q.x, q.y, 1.43, 1.43)
			p.oval(solid(white), q.x, q.y, .86, .86)
		}
	}
}
