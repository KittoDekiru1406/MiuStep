package animation

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"testing"
)

// Exercise the actual PNG reader across IDAT and strip boundaries. Compare
// selected cells with an independent render at the playback resolution.
func TestPreviewStrips(t *testing.T) {
	var b SheetBuffer
	var encoded bytes.Buffer
	v := View{Bones: true, Angle: 51, Direction: 3}
	if err := b.EncodePNG(context.Background(), &encoded, Bobtail, 0, "walk", v); err != nil {
		t.Fatal(err)
	}
	const n = 384
	if cap(b.pixels) != 10*n*n*4 {
		t.Fatal("unexpected strip capacity", cap(b.pixels))
	}
	decoded, err := png.Decode(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	atlas, ok := decoded.(*image.NRGBA)
	if !ok || atlas.Rect != image.Rect(0, 0, 10*n, 6*n) {
		t.Fatal(decoded.Bounds())
	}
	raw := make([]byte, n*n*4)
	for _, frame := range []int{0, 9, 10, 32, 59} {
		pose := example(Bobtail, "walk", float64(frame)/60)
		v.orient(&pose, "walk")
		var joints boneMap
		renderFrame(raw, n, pose, 0, &joints)
		for y := 0; y < n; y++ {
			offset := atlas.PixOffset(frame%10*n, frame/10*n+y)
			line := atlas.Pix[offset : offset+4*n]
			for x := 0; x < 4*n; x += 4 {
				src := raw[y*4*n+x:]
				a := int(src[3])
				if line[x+3] != src[3] {
					t.Fatal("alpha", frame, x, y)
				}
				for ch := 0; ch < 3; ch++ {
					if delta := (int(line[x+ch])*a+127)/255 - int(src[2-ch]); delta < -1 || delta > 1 {
						t.Fatal("color", frame, x, y)
					}
				}
			}
		}
	}
}

type brokenSink struct{ n int }

func (w *brokenSink) Write(p []byte) (int, error) {
	if w.n+len(p) > 256 {
		return 0, io.ErrClosedPipe
	}
	w.n += len(p)
	return len(p), nil
}

func TestPreviewRecovery(t *testing.T) {
	var b SheetBuffer
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.EncodePNG(ctx, io.Discard, Bobtail, 0, "pace", View{}); err != context.Canceled || len(b.pixels) != 0 {
		t.Fatal("canceled request allocated a sheet", err)
	}
	ctx = context.Background()
	if err := b.EncodePNG(ctx, &brokenSink{}, Golden, 0, "pace", View{}); err != io.ErrClosedPipe || cap(b.pixels) != 4<<20 {
		t.Fatal("failed stream", err, cap(b.pixels))
	}
	var dst bytes.Buffer
	v := View{Still: true}
	if err := b.EncodePNG(ctx, &dst, Rabbit, 0, "tap", v); err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(&dst)
	if err != nil {
		t.Fatal(err)
	}
	want := new(SheetBuffer).still(ctx, Rabbit, 0, "tap", v)
	if !bytes.Equal(decoded.(*image.NRGBA).Pix, want.Pix) {
		t.Fatal("stale pixels or compression state")
	}
}

func BenchmarkPreviewPNG(b *testing.B) {
	for _, action := range []string{"walk", "idle", "pace"} {
		b.Run(action, func(b *testing.B) {
			var buf SheetBuffer
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := buf.EncodePNG(context.Background(), io.Discard, Bobtail, 0, action, View{}); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(cap(buf.pixels))/(1<<20), "MiB/strip")
		})
	}
}

type cancelSink struct {
	bytes.Buffer
	cancel context.CancelFunc
}

func (w *cancelSink) Write(p []byte) (int, error) {
	if len(p) >= 1024 {
		w.cancel()
	}
	return w.Buffer.Write(p)
}

func TestPreviewCancelDuringEncoding(t *testing.T) {
	var b SheetBuffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := &cancelSink{cancel: cancel}
	if err := b.EncodePNG(ctx, w, Bobtail, 0, "walk", View{}); err != context.Canceled {
		t.Fatal(err)
	}
	if err := b.EncodePNG(context.Background(), io.Discard, Bobtail, 0, "tap", View{Still: true}); err != nil {
		t.Fatal(err)
	}
}
