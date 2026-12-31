package animation

// IDs, unlike display names, are part of the settings file.
type Species string

const (
	Bobtail   Species = "bobtail"
	Shiba     Species = "shiba"
	Rabbit    Species = "rabbit"
	Shorthair Species = "shorthair"
	Golden    Species = "golden"
	Storm     Species = "storm"
)

func (s Species) Valid() bool {
	return s == Bobtail || s == Shiba || s == Rabbit || s == Shorthair || s == Golden || s == Storm
}

// Empty settings use the original Bobtail rig.
func (s Species) feline() bool { return s == Bobtail || s == Shorthair || s == "" }

type Behavior struct {
	Still                            bool `json:"-"`
	Pet                              Species
	NoRoll, NoShake, NoTap, NoImpact bool
	Pace                             int
}

func (a *Animator) Configure(b Behavior) { a.c.behavior = b }

const (
	dark  ink = 0x100e17
	white ink = 0xffffff
	gold  ink = 0xffc34e
)

var (
	cream  = paint{0xfffcf5, 0xe8c4ac}
	coal   = paint{0x38313b, 0x19141e}
	ginger = paint{0xffb343, 0xc45421}
)

type coat struct {
	fur       paint
	ear, iris ink
}

var coats = []coat{
	{cream, 0xf29283, 0xffb731},
	{paint{0xffcd83, 0xca622f}, 0xffb8a1, 0xbce7c9},
	{paint{0xc7bfdc, 0x695b85}, 0xffbac0, 0xbaf1e7},
}

func (s Species) colors(i int) coat {
	switch s {
	case Golden:
		return [...]coat{
			{paint{0xffbf59, 0x8c2c17}, 0x742609, 0xffe19b},
			{paint{0xffdea1, 0xce8945}, 0xa35f2e, 0xfff3d4},
			{paint{0xe79047, 0x984620}, 0x672910, 0xffc476},
		}[i]
	case Shiba:
		return [...]coat{
			{paint{0xffb758, 0xb64e24}, 0x833525, 0x994b20},
			{paint{0x504c59, 0x24202c}, 0xc78354, 0xc07837},
			{paint{0xffefcf, 0xc7804d}, 0xce7e57, 0x986b34},
		}[i]
	case Rabbit:
		return [...]coat{
			{paint{0xfffcf8, 0xc0a29d}, 0xf8a6a3, 0x705248},
			{paint{0xd6a685, 0x815142}, 0xffc0b1, 0x583b36},
			{paint{0xb0bccc, 0x5f677d}, 0xf0b5be, 0x484050},
		}[i]
	case Shorthair:
		return [...]coat{
			{paint{0x373743, 0x0a0813}, 0x624753, 0xffca3d},
			{paint{0x9b9ca6, 0x464856}, 0xe499a1, 0x99efbe},
			{paint{0xffcb81, 0xc15420}, 0xffada0, 0x9aefdc},
		}[i]
	}
	return coats[i]
}
