package animation

import (
	"math"
	"os"
	"slices"
	"testing"
	"time"
)

// TestRenderProfile measures update and rasterization, excluding window system
// costs. The trace is synthetic. Never record the user's pointer or assert
// timing thresholds against a busy development machine.
func TestRenderProfile(t *testing.T) {
	if os.Getenv("MIU_PROFILE") != "1" {
		t.Skip("set MIU_PROFILE=1 for timings")
	}
	for _, pet := range []Species{Golden, Bobtail, Rabbit, Shiba, Shorthair, Storm} {
		for _, n := range []int{192, 368} {
			var actor Animator
			actor.Configure(Behavior{Pet: pet})
			pixels := make([]byte, 4*n*n)
			d := make([]time.Duration, 960)
			for i := -120; i < len(d); i++ {
				angle := tau * float64(i) / 180
				m := Sample(650+170*math.Sin(angle), 420+170*math.Cos(angle), 0, 0, 0, 0, 1300, 840, 1)
				start := time.Now()
				actor.Update(m, 1./120, float64(n)/2, "auto")
				actor.Draw(pixels, n, 0, false)
				if i >= 0 {
					d[i] = time.Since(start)
				}
			}
			slices.Sort(d)
			t.Logf("%s %d px n=%d median %v p95 %v p99 %v", pet, n, len(d), d[480], d[911], d[950])
		}
	}
}
