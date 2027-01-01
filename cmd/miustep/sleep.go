package main

import (
	"image"
	"miustep/internal/animation"
)

// Cover the largest 2x pet. At higher DPI keep rendering directly if
// eight uncropped images would exceed 4.5 MiB.
const maxSleepSide = 384

// After settling, breathing, ear motion and the sleep glyphs share a
// cycle. Retain only one cycle for this exact view, never a pet library.
type sleepLoop struct {
	sample animation.Input
	start  float64
	next   int
	frames [animation.SleepFrames]sleepFrame
}

type sleepFrame struct {
	bounds image.Rectangle
	pixels []byte
}

// Keep the premultiplied image at display resolution. Cropping transparent
// margins limits retained memory without re-encoding or filtering edges.
func (f *sleepFrame) capture(src []byte, n int) {
	r := image.Rectangle{Min: image.Pt(n, n)}
	for y := 0; y < n; y++ {
		row := src[4*y*n : 4*(y+1)*n]
		left, right := 0, n
		for left < right && row[left*4+3] == 0 {
			left++
		}
		if left == right {
			continue
		}
		for row[(right-1)*4+3] == 0 {
			right--
		}
		r.Min.X = min(r.Min.X, left)
		r.Min.Y = min(r.Min.Y, y)
		r.Max.X = max(r.Max.X, right)
		r.Max.Y = y + 1
	}
	if r.Empty() {
		r = image.Rectangle{}
	}
	f.bounds = r
	width := 4 * r.Dx()
	f.pixels = make([]byte, width*r.Dy())
	for y := 0; y < r.Dy(); y++ {
		i := 4 * ((y+r.Min.Y)*n + r.Min.X)
		copy(f.pixels[y*width:], src[i:i+width])
	}
}

func (f *sleepFrame) restore(dst []byte, n int) {
	clear(dst)
	r := f.bounds
	width := 4 * r.Dx()
	for y := 0; y < r.Dy(); y++ {
		i := 4 * ((y+r.Min.Y)*n + r.Min.X)
		copy(dst[i:i+width], f.pixels[y*width:])
	}
}
