package animation

import (
	"bytes"
	"context"
	"image"
	"testing"
)

// Inspect a single uncompressed preview without copying its pixels.
func (b *SheetBuffer) still(ctx context.Context, pet Species, coat int, action string, v View) *image.NRGBA {
	var result *image.NRGBA
	err := b.strips(ctx, pet, coat, action, v, func(strip *image.NRGBA, rows int) error {
		if rows == 1 {
			result = strip
		}
		return nil
	})
	if err != nil {
		return nil
	}
	return result
}

func TestPortraitCamera(t *testing.T) {
	for _, v := range []View{{Angle: -1}, {Angle: 360}, {Portrait: true, Frame: 37}, {Draft: true}} {
		if new(SheetBuffer).still(context.Background(), Bobtail, 0, "idle", v) != nil {
			t.Fatal("unbounded preview", v)
		}
	}
	// The camera moves independently of the pose. This includes the jaw,
	// tail and limb roots, even when the eye is behind the head.
	for _, pet := range []Species{Bobtail, Golden, Shiba, Rabbit, Shorthair, Storm} {
		c := example(pet, "idle", .1)
		buf := make([]byte, 192*192*4)
		var first boneMap
		for angle := 0; angle < 360; angle += 10 {
			var joints boneMap
			View{Angle: angle}.orient(&c, "idle")
			renderFrame(buf, 192, c, 0, &joints)
			if angle == 0 {
				first = joints
			}
			if len(joints) != len(first) {
				t.Fatal("missing bones", pet, angle)
			}
			for k, b := range first {
				if b != joints[k] {
					t.Fatal("pose changed", pet, angle, k)
				}
			}
		}
	}
	v := View{Portrait: true, Frame: 1}
	a := new(SheetBuffer).still(context.Background(), Golden, 0, "idle", v)
	v.Angle = 180
	b := new(SheetBuffer).still(context.Background(), Golden, 0, "idle", v)
	if a.Rect.Dx() != 960 || bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("camera did not rotate")
	}
}

// Check the complete silhouette across the full orbit. Idle
// portraits have no detached particles such as impact sparks or sleep marks.
func TestPortraitConnected(t *testing.T) {
	const n = 192
	for _, pet := range []Species{Bobtail, Shorthair, Golden, Shiba, Rabbit, Storm} {
		buf := make([]byte, n*n*4)
		seen := make([]bool, n*n)
		stack := make([]int, 0, n*n)
		for angle := 0; angle < 360; angle += 15 {
			c := example(pet, "idle", .2)
			View{Angle: angle}.orient(&c, "idle")
			render(buf, n, c, 0)
			clear(seen)
			parts := 0
			for index := range seen {
				if seen[index] || buf[4*index+3] < 128 {
					continue
				}
				stack = append(stack[:0], index)
				seen[index] = true
				for k := 0; k < len(stack); k++ {
					i := stack[k]
					if i%n == 0 || i%n == n-1 || i < n || i >= n*n-n {
						t.Fatalf("%s clipping at %d", pet, angle)
					}
					for _, j := range []int{i - 1, i + 1, i - n, i + n} {
						if !seen[j] && buf[4*j+3] >= 128 {
							seen[j] = true
							stack = append(stack, j)
						}
					}
				}
				if len(stack) > 4 {
					parts++
				}
			}
			if parts != 1 {
				t.Fatalf("%s at %d has %d disconnected regions", pet, angle, parts)
			}
		}
	}
}

func TestReuseSheetBuffer(t *testing.T) {
	var bank SheetBuffer
	ctx := context.Background()
	bank.still(ctx, Golden, 0, "idle", View{Still: true})
	reused := bank.still(ctx, Rabbit, 0, "sleep", View{Still: true})
	fresh := new(SheetBuffer).still(ctx, Rabbit, 0, "sleep", View{Still: true})
	if !bytes.Equal(reused.Pix, fresh.Pix) {
		t.Fatal("stale image after selection")
	}
}

func TestPortraitMemory(t *testing.T) {
	var b SheetBuffer
	ctx := context.Background()
	if b.still(ctx, Shiba, 0, "idle", View{Portrait: true}) != nil || len(b.pixels) != 0 {
		t.Fatal("unexpected home animation allocation")
	}
	v := View{Portrait: true, Frame: 1}
	still := b.still(ctx, Shiba, 0, "idle", v)
	if still == nil || !b.Large() || len(b.frame) != 0 || cap(b.pixels) != 960*960*4 {
		t.Fatal("home must borrow a single, expiring image")
	}
	first := &b.work.skin[0]
	// Check that the same high-resolution buffer survives a
	// switch and a drag. The result must not inherit pixels from the old pet.
	v.Angle = 172
	v.Draft = true
	draft := b.still(ctx, Bobtail, 0, "idle", v)
	if draft.Rect.Dx() != 640 {
		t.Fatal("draft size")
	}
	v.Draft = false
	final := b.still(ctx, Bobtail, 0, "idle", v)
	if &b.work.skin[0] != first || final.Rect.Dx() != 960 {
		t.Fatal("lost depth reuse or resolution")
	}
	// Compare against the normal alpha conversion used by the desktop demo.
	raw := make([]byte, 960*960*4)
	pose := example(Bobtail, "idle", 0)
	v.orient(&pose, "idle")
	render(raw, 960, pose, 0)
	for i := 0; i < len(raw); i += 4 {
		a := int(raw[i+3])
		if a != int(final.Pix[i+3]) {
			t.Fatal("alpha mismatch")
		}
		for c := 0; c < 3; c++ {
			want := int(raw[i+2-c])
			delta := (int(final.Pix[i+c])*a+127)/255 - want
			if delta > 1 || delta < -1 {
				t.Fatal("stale color", i, c, delta)
			}
		}
	}
}
