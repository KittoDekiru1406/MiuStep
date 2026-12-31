package animation

import "testing"

func TestAllSizes(t *testing.T) {
	for _, n := range []int{64, 96, 184, 368} {
		for i := 0; i < 60; i++ {
			b := make([]byte, n*n*4)
			render(b, n, pose{orientation: facing(tau * float64(i) / 60), gait: 1, phase: float64(i), spin: .54 * float64(i) / 60, tap: .18, paw: 1}, 0)
			for j := 0; j < n; j++ {
				for _, o := range []int{j, n*(n-1) + j, n * j, n*j + n - 1} {
					if b[o*4+3] != 0 {
						t.Fatalf("clipping %d %d", n, i)
					}
				}
			}
		}
	}
}
