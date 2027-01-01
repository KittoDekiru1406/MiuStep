package animation

import (
	"bufio"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"io"
)

var ErrInvalidView = errors.New("invalid preview view")

// PNG's single zlib stream can span multiple IDAT chunks. Encode only the
// format the studio renders (straight RGBA8, non-interlaced, filter None).
// This keeps a 240-frame sheet at one 4 MiB strip instead of 60 MiB.
type stripEncoder struct {
	compressed *zlib.Writer
	chunks     *bufio.Writer
}

type pngSink struct{ dst io.Writer }

func (s pngSink) chunk(kind string, data []byte) error {
	var header [8]byte
	binary.BigEndian.PutUint32(header[:4], uint32(len(data)))
	copy(header[4:], kind)
	sum := crc32.Update(crc32.ChecksumIEEE(header[4:]), crc32.IEEETable, data)
	if _, err := s.dst.Write(header[:]); err != nil {
		return err
	}
	if len(data) > 0 {
		if _, err := s.dst.Write(data); err != nil {
			return err
		}
	}
	binary.BigEndian.PutUint32(header[:4], sum)
	_, err := s.dst.Write(header[:4])
	return err
}

func (s pngSink) Write(p []byte) (int, error) {
	if err := s.chunk("IDAT", p); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (e *stripEncoder) begin(s pngSink, width, height int) error {
	if _, err := io.WriteString(s.dst, "\x89PNG\r\n\x1a\n"); err != nil {
		return err
	}
	var header [13]byte
	binary.BigEndian.PutUint32(header[:4], uint32(width))
	binary.BigEndian.PutUint32(header[4:8], uint32(height))
	header[8], header[9] = 8, 6
	if err := s.chunk("IHDR", header[:]); err != nil {
		return err
	}
	if e.chunks == nil {
		e.chunks = bufio.NewWriterSize(s, 32<<10)
		var err error
		e.compressed, err = zlib.NewWriterLevel(e.chunks, zlib.BestSpeed)
		return err
	}
	e.chunks.Reset(s)
	e.compressed.Reset(e.chunks)
	return nil
}

func (b *SheetBuffer) EncodePNG(ctx context.Context, w io.Writer, pet Species, coat int, action string, v View) error {
	e := &b.png
	sink := pngSink{w}
	defer func() {
		// Never retain a client connection in the idle preview cache.
		if e.chunks != nil {
			e.chunks.Reset(io.Discard)
		}
	}()
	first := true
	filter := [1]byte{0}
	err := b.strips(ctx, pet, coat, action, v, func(strip *image.NRGBA, rows int) error {
		if first {
			if err := e.begin(sink, strip.Rect.Dx(), strip.Rect.Dy()*rows); err != nil {
				return err
			}
			first = false
		}
		for line := 0; line < len(strip.Pix); line += strip.Stride {
			if err := ctx.Err(); err != nil {
				return err
			}
			if _, err := e.compressed.Write(filter[:]); err != nil {
				return err
			}
			if _, err := e.compressed.Write(strip.Pix[line : line+strip.Stride]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err = e.compressed.Close(); err != nil {
		return err
	}
	if err = e.chunks.Flush(); err != nil {
		return err
	}
	return sink.chunk("IEND", nil)
}
