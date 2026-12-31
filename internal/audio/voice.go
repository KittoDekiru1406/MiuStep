package audio

import "math"

// A damped resonator colors either turbulent air or the vocal folds.
// Frequencies move independently of pitch as the mouth opens and closes.
type cavity struct{ a, b float64 }

func (c *cavity) filter(x, hz, width float64) float64 {
	r := math.Exp(-math.Pi * width / rate)
	y := 2*r*math.Cos(tau*hz/rate)*c.a - r*r*c.b + (1-r)*x
	c.b, c.a = c.a, y
	return y
}

type instrument struct {
	seed                       uint32
	phase, low, breath, jitter float64
	throat, mouth, nose        cavity
}

func (v *instrument) sample(kind string, t, u float64) float64 {
	v.seed = 1664525*v.seed + 1013904223
	noise := float64(v.seed)/2147483648 - 1
	v.low += .31 * (noise - v.low)
	v.breath += .065 * (v.low - v.breath)
	v.jitter += .012 * (noise - v.jitter)
	air := v.low - v.breath
	// Integrate frequency so glides and small irregularities never reset phase.
	advance := func(hz float64) float64 {
		v.phase += tau * hz / rate
		return v.phase
	}
	switch kind {
	case "meow", "mew":
		// Two voiced syllables separated by a breath. The answer is longer,
		// starts higher and settles down at a different rate for each cat.
		pitch := 1.
		if kind == "mew" {
			pitch = 1.22
		}
		if u < .44 {
			u = u / .44
			pitch *= .91
		} else {
			u = math.Max(0, (u-.49)/.51)
			pitch *= 1.12 - .16*u
		}
		// Closed nasal onset, bright open vowel and a relaxed falling tail.
		open := ease((u-.08)*4.8) * ease((.96-u)*2.35)
		hz := 363 + 43*ease(u*9) + 133*ease((u-.1)*4.7) - 189*ease((u-.42)*1.85) + 13*math.Sin(53*t)
		p := advance(pitch * hz * (1 + .077*v.jitter + .009*math.Sin(t*133)))
		// A short, asymmetric pulse carries enough overtones to make the
		// transition between the nasal and open vowels audible on small speakers.
		pulse := math.Pow(.5+.5*math.Cos(p), 7) - .20947
		folds := 2.7*pulse + .32*math.Sin(p)
		source := folds + .34*air
		a := v.throat.filter(source, 490+720*open, 290)
		b := v.mouth.filter(source, 1110+1140*open, 440)
		nasal := v.nose.filter(source, 970+215*open, 235)
		flutter := .92 + .08*math.Sin(153*t)*ease((.45-u)*4)
		sound := .11*folds + .54*a + 1.37*b + .49*nasal + .095*air
		return .74 * math.Tanh(.6*sound+.33*math.Sin(p)+.12*math.Sin(2*p)) * (.29 + .71*open) * ease(u*15) * ease((1-u)*3.3) * flutter
	case "bark", "woof":
		small := kind == "woof"
		pitch := 162.
		if small {
			pitch = 247
		}
		jaw := ease(u*12) * ease((.83-u)*2.6)
		p := advance((pitch + 105*jaw - 49*u) * (1 + .51*v.jitter + .04*math.Sin(116*t)))
		folds := math.Tanh(2.4*math.Sin(p) + .8*math.Sin(2*p) + .38*math.Sin(3*p))
		// A short rough attack decays into a much softer voiced exhale.
		source := folds*(.8+.22*math.Sin(p*.5)) + air*(2.2+1.4*jaw)
		a := v.throat.filter(source, 295+345*jaw+.49*pitch, 330)
		b := v.mouth.filter(source, 760+635*jaw+pitch, 580)
		return .84 * math.Tanh(.26*folds+.61*a+.88*b+.32*air) * math.Exp(-3.15*u) * ease(u*26)
	case "purr":
		p := advance(24 + 2.1*math.Sin(5*t) + v.jitter)
		pulse := math.Pow(.5+.5*math.Cos(p), 4)
		flutter := math.Sin(4*p) + .41*math.Sin(7*p)
		return (.18*flutter + .48*v.breath + (.23*flutter+.75*air)*pulse) * (.55 + .45*math.Pow(math.Cos(4*t), 2))
	case "breath":
		flow := math.Pow(math.Sin(tau*u), 2)
		return flow * (1.14*v.breath + .49*air + .14*v.throat.filter(noise, 650-240*u, 370))
	case "chirp":
		p := advance((730 + 420*ease(u*3.3) - 376*ease((u-.4)*2)) * (1 + .09*v.jitter))
		return (.36*math.Sin(p) + .09*math.Sin(2*p) + .2*air) * math.Sin(math.Pi*u)
	case "roar":
		// Short, nonverbal exertion with a low, irregular glottal pulse.
		jaw := ease(u*9) * ease((.95-u)*2.8)
		p := advance((98 + 53*jaw - 29*u) * (1 + .42*v.jitter + .035*math.Sin(76*t)))
		pulse := math.Tanh(2.9*math.Sin(p)+.55*math.Sin(2*p)) * (1 + .32*math.Sin(.5*p))
		src := pulse + .94*air
		a := v.throat.filter(src, 410+315*jaw, 260)
		b := v.mouth.filter(src, 980+264*jaw, 430)
		return .76 * jaw * math.Tanh(.42*a+.71*b+.35*pulse+.7*air) * math.Exp(-1.15*u)
	case "axe":
		// Air rush, steel contact and a short electrical snap.
		hit := math.Max(0, t-.065)
		ring := ease(hit*240) * math.Exp(-16*hit)
		rush := v.nose.filter(noise, 640+2350*ease(t*13), 1300)
		return .88 * math.Tanh((1.45*rush+.52*air)*math.Exp(-29*hit)+ring*(.41*math.Sin(tau*864*hit)+.27*math.Sin(tau*1423*hit)+air))
	case "hammer":
		hit := math.Max(0, t-.055)
		p := advance(86 + 192*math.Exp(-42*hit))
		strike := ease(hit*480) * math.Exp(-14*hit)
		return .85 * math.Tanh(strike*(1.25*math.Sin(p)+2*air)+.28*ease(hit*180)*math.Exp(-7*hit)*(math.Sin(5.37*p)+.6*math.Sin(8.23*p)))
	case "thunder":
		p := advance(52 + 158*math.Exp(-37*t))
		crack := air * (.6*math.Exp(-38*t) + .37*math.Exp(-76*math.Abs(t-.088)))
		thunder := v.throat.filter(noise, 138-60*u, 80)
		spark := .0
		for _, delay := range [...]float64{.034, .047, .138, .194, .205, .31} {
			d := math.Abs(t - delay)
			spark += math.Exp(-340 * d)
		}
		return .82 * math.Tanh(1.2*(noise-v.low)*spark+.53*air*math.Exp(-6*u)+1.4*crack+(.63*math.Sin(p)+.53*thunder+v.breath)*math.Exp(-4*u)+.26*math.Sin(2.61*p)*math.Exp(-13*u))
	case "stride", "dash":
		second := .115
		if kind == "dash" {
			second = .074
		}
		pulse := math.Exp(-39*t) + .78*ease((t-second)*290)*math.Exp(-44*math.Max(0, t-second))
		p := advance(186 + 121*pulse)
		return (.37*math.Sin(p) + .33*air) * pulse
	case "rattle":
		p := advance(396 + 212*math.Sin(29*t))
		return (.31*math.Sin(p) + .55*air) * math.Pow(math.Sin(3*math.Pi*u), 2) * (1 - u)
	case "tap", "drop":
		// Cushioned paw contact and a quieter second pad, with a brief fur rustle.
		base := 340.
		if kind == "drop" {
			base = 226
		}
		p := advance(base * (.48 + .89*math.Exp(-29*t)))
		contact := math.Exp(-5*u) + .34*ease((u-.25)*30)*math.Exp(-9*math.Max(0, u-.28))
		return (.64*math.Sin(p) + .21*math.Sin(p*1.62) + .59*air) * contact
	case "roll":
		sweep := math.Pow(math.Sin(math.Pi*u), 1.6)
		rustle := v.nose.filter(noise, 560+980*sweep, 600)
		return (.35*air + .36*rustle) * sweep * (.76 + .24*math.Cos(16*u))
	case "drag":
		p := advance(254 + 225*ease(u*1.35) + 24*v.breath)
		return (.19*math.Sin(p) + .093*math.Sin(2*p) + .44*v.low) * math.Sin(math.Pi*u) * math.Exp(-.7*u)
	}
	return 0
}
