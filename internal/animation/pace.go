package animation

import "math"

// A repeatable four-second trace for the motion viewer and video. No
// desktop input is captured. Coordinates are in logical points.
func paceInput(t float64) Input {
	curve := sat((t - 1.53) / .87)
	x := 150 + 75*ease(t/.71) + 588*ease((t-.61)/.60) - 664*ease(curve) +
		42*ease((t-2.47)/.32) + 600*ease((t-2.79)/.65)
	y := 160 - 19*ease(t/.71) + 52*math.Sin(math.Pi*curve) + 19*ease((t-2.79)/.65)
	button := 0
	if t >= 2.47 && t < 3.44 {
		button = 1
	}
	return Sample(x, y, button, 0, 0, 0, 960, 240, 1)
}

const paceHz = 120

// Generate once per sheet. Keep motion sampling independent of playback
// speed and of the number of frames the viewer decides to display.
func paceTrace(pet Species) [4 * paceHz]pose {
	var a Animator
	a.Configure(Behavior{Pet: pet})
	var frames [4 * paceHz]pose
	for i := -paceHz / 2; i < len(frames); i++ {
		a.Update(paceInput(float64(i)/paceHz), 1./paceHz, 158, "auto")
		if i >= 0 {
			frames[i] = a.c
		}
	}
	return frames
}
