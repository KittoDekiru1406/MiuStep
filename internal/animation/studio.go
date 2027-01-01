package animation

import (
	"context"
	"image"
	"math"
)

// Sheets are built on demand from the desktop rig. Preview playback and
// scrubbing then work locally without polling the desktop or its pointer.
const Frames = 60

func sampleCount(action string) int {
	switch action {
	case "pace":
		return 4 * Frames
	case "roll", "turn", "idle", "hold", "sleep", "shake", "wake", "tilt", "doze", "lie", "stretch":
		return 2 * Frames
	}
	return Frames
}

var Actions = []string{
	"idle", "walk", "run", "tap", "hold", "roll", "shake", "sleep", "wake",
	"right", "middle", "tremble", "double", "tilt", "doze", "lie", "stretch", "voice", "turn", "pace",
}

func example(pet Species, action string, u float64) pose {
	q := u * tau
	c := pose{behavior: Behavior{Pet: pet}, orientation: facing(1.27)}
	c.t = 2 + q/3
	c.last = c.t
	c.blink = 1 - ease(math.Abs(u-.72)/.06)
	switch action {
	case "turn":
		c.orientation = facing(q)
		c.head = arc(q + .12)
		c.trail = arc(q - .19)
		c.phase = q * 5
		c.gait = .65
		c.travel.bank = .4
	case "walk", "run":
		cycles := 2.
		c.gait = .32
		c.travel.stalk = .67
		if action == "run" {
			cycles = 4
			c.gait = 1
			c.travel.motionWeights = motionWeights{run: 1, follow: 1}
		}
		if pet == Rabbit {
			cycles--
		}
		if pet == Shiba {
			cycles++
		}
		c.phase = q * cycles
	case "tap", "right", "middle", "double":
		c.paw = 1
		if action == "right" {
			c.paw = 2
		}
		if action == "middle" {
			c.paw = 4
		}
		c.orientation = facing(1.18)
		c.last = c.t - 2
		if action == "double" && u >= .24 {
			c.paired = true
			u -= .24
		}
		c.tap = max(0, tapDuration-u)
		c.impact = max(0, contactTime+impactTime-u)
	case "tilt", "doze", "lie":
		c.last = c.t - 2.7
		from := map[string]float64{"tilt": 1.07, "doze": 2.63, "lie": 3.71}[action]
		c.resting = resting(from + u*1.76)
	case "stretch":
		c.orientation = facing(1.15)
		c.resting.stretch = waking(.6 * (1 - u)).stretch
	case "voice":
		c.last = c.t - 2.7
		c.resting.voice = waking(.6 * (1 - u)).voice
	case "hold":
		c.paw = 1
		c.hold = ease(u/.18) * (1 - ease((u-.79)/.2))
		c.drag = c.hold > .5
		c.aimX, c.aimY = 48, 18
		c.phase = 4 * q
		c.travel.run = c.hold * ease((u-.24)/.35)
		c.travel.follow = c.travel.run
		c.gait = c.hold * (.31 + .69*c.travel.run)
	case "roll":
		c.spin = max(0, rollDuration-u)
		c.rollYaw = c.body
		c.roll = 1
	case "tremble":
		c.shiver = ease(u/.1) * ease((1-u)/.15)
	case "shake":
		c.dizzy = max(0, 1.35-max(0, 2*u-.36))
		if u < .18 {
			c.shiver = math.Pow(math.Sin(math.Pi*u/.18), 2)
		}
	case "sleep":
		c.last = c.t - 7
	case "wake":
		c.wake = max(0, .6-2*u)
		c.resting = waking(c.wake)
	default:
		c.last = c.t - 3
	}
	return c
}
func sampler(pet Species, action string) func(float64) pose {
	if action == "pace" {
		frames := paceTrace(pet)
		return func(u float64) pose { return frames[min(len(frames)-1, int(math.Round(sat(u)*float64(len(frames)))))] }
	}
	return func(u float64) pose { return example(pet, action, u) }
}

type View struct {
	Still, Reverse, NoImpact, Bones bool
	Direction                       int // 0 follows the trace. 1–8 are clockwise from up.
	Portrait, Draft                 bool
	Angle                           int // orbit the camera around the pose without changing its joints
	Frame                           int // one-based detail sample, zero requests the animation
}

func (v View) orient(c *pose, action string) {
	c.behavior.NoImpact = v.NoImpact
	c.cameraYaw = float64(v.Angle) * tau / 360
	if v.Direction != 0 && (action == "turn" || action == "pace") {
		// Rotate the camera, preserving the movement along the input path.
		c.cameraYaw += math.Pi - float64(v.Direction-1)*math.Pi/4
	} else if v.Direction != 0 {
		c.directed = true
		yaw := arc(math.Pi - float64(v.Direction-1)*math.Pi/4)
		// Keep relative motion of neck, tail and roll axis in all eight views.
		delta := yaw - c.body

		c.body, c.head, c.trail = arc(c.body+delta), arc(c.head+delta), arc(c.trail+delta)
		c.rollYaw = arc(c.rollYaw + delta)
		if !c.started {
			c.aimX, c.aimY = 48*math.Sin(yaw), 28*math.Cos(yaw)
		}
	} else if v.Reverse {
		c.aimX, c.travel.bank = -c.aimX, -c.travel.bank
		c.body, c.head, c.trail, c.rollYaw = -c.body, -c.head, -c.trail, -c.rollYaw
	}
}

// SheetBuffer is borrowed by one preview request at a time.
// No pet data is persisted to disk.
type SheetBuffer struct {
	pixels, frame []byte
	// Never return a 960 px depth buffer to the desktop cursor pool.
	// It belongs to the preview encoder and expires with its image.
	work scratch
	png  stripEncoder
}

func (b *SheetBuffer) Large() bool { return cap(b.pixels) > 3<<20 || len(b.work.skin) > 384*384 }

// A strip contains one row of complete frames. The consumer must finish
// reading it before the next row overwrites the same storage.
func (b *SheetBuffer) strips(ctx context.Context, pet Species, coat int, action string, v View, emit func(*image.NRGBA, int) error) error {
	count := sampleCount(action)
	if v.Portrait {
		if action != "idle" || v.Still || v.Frame != 1 {
			return ErrInvalidView
		}
		count = 1
	}
	if v.Angle < 0 || v.Angle >= 360 || v.Draft && v.Frame == 0 || v.Frame < 0 || v.Frame > count || v.Direction < 0 || v.Direction > 8 {
		return ErrInvalidView
	}
	n, cols, rows := 384, 10, 6
	switch count {
	case 240:
		n, cols, rows = 256, 16, 15
	case 120:
		// Keep both axes below 4096 backing pixels.
		n, cols, rows = 320, 12, 10
	}
	if v.Still {
		n, cols, rows = 192, 1, 1
	}
	if v.Frame != 0 {
		n, cols, rows = 768, 1, 1
		if v.Portrait {
			n = 960
		}
		if v.Draft {
			n = 640
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	size := n * n * cols * 4
	if cap(b.pixels) < size {
		b.pixels = make([]byte, size)
	}
	out := &image.NRGBA{Pix: b.pixels[:size], Stride: n * cols * 4, Rect: image.Rect(0, 0, n*cols, n)}
	// A single image can be converted to straight alpha in place.
	buf := out.Pix
	if cols > 1 {
		if cap(b.frame) < n*n*4 {
			b.frame = make([]byte, n*n*4)
		}
		buf = b.frame[:n*n*4]
	}
	sample := sampler(pet, action)
	for i := 0; i < cols*rows; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		u := float64(i) / float64(count)
		if v.Still {
			u = map[string]float64{"tap": .135, "right": .135, "middle": .135, "double": .37, "tilt": .4, "doze": .68, "lie": .83, "stretch": .5, "voice": .4, "tremble": .45, "roll": .31, "hold": .25, "shake": .38, "wake": .2, "run": .21, "walk": .32}[action]
		}
		if v.Frame != 0 {
			u = float64(v.Frame-1) / float64(count)
		}
		pose := sample(u)
		v.orient(&pose, action)
		var joints boneMap
		if v.Bones {
			b.work.render(buf, n, pose, coat, &joints)
		} else {
			b.work.render(buf, n, pose, coat, nil)
		}
		// Write every pixel, including transparent cells from the last
		// selection. PNG can now copy whole scanlines without conversion.
		for row := 0; row < n; row++ {
			src := buf[4*row*n:][:4*n]
			dst := out.Pix[row*out.Stride+i%cols*n*4:][:4*n]
			for k := 0; k < len(src); k += 4 {
				a := src[k+3]
				if a == 255 || a == 0 {
					dst[k], dst[k+1], dst[k+2], dst[k+3] = src[k+2], src[k+1], src[k], a
				} else {
					alpha := int(a)
					red, green, blue := int(src[k+2]), int(src[k+1]), int(src[k])
					dst[k] = byte(min(255, (red*255+alpha/2)/alpha))
					dst[k+1] = byte(min(255, (green*255+alpha/2)/alpha))
					dst[k+2] = byte(min(255, (blue*255+alpha/2)/alpha))
					dst[k+3] = a
				}
			}
		}
		if i%cols == cols-1 {
			if err := emit(out, rows); err != nil {
				return err
			}
		}
	}
	return nil
}
