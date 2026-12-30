package proto

import (
	"bytes"
	"image"
	"image/color"
)

// Bitmap is a 1-bit image in printer row order: each row is one line across
// the printhead, MSB first, 1 = black.
type Bitmap struct {
	Rows, Cols int // Cols is padded to a multiple of 8
	Data       [][]byte
}

// IsBlack decides whether a pixel prints. Transparent pixels are white.
func IsBlack(c color.Color) bool {
	r, g, b, a := c.RGBA()
	if a < 0x8000 {
		return false
	}
	// composite over white, then threshold luminance
	inv := 0xffff - a
	r, g, b = r+inv, g+inv, b+inv
	lum := (299*r + 587*g + 114*b) / 1000
	return lum < 0x8000
}

// EncodeImage converts img to printer rows. With direction "left" the image
// is rotated 90 degrees clockwise, so the image's height runs across the
// printhead.
func EncodeImage(img image.Image, direction string) Bitmap {
	bnd := img.Bounds()
	w, h := bnd.Dx(), bnd.Dy()
	rows, srcCols := h, w
	if direction == "left" {
		rows, srcCols = w, h
	}
	cols := (srcCols + 7) / 8 * 8
	bm := Bitmap{Rows: rows, Cols: cols, Data: make([][]byte, rows)}
	for r := 0; r < rows; r++ {
		line := make([]byte, cols/8)
		for c := 0; c < srcCols; c++ {
			x, y := c, r
			if direction == "left" {
				x, y = r, h-1-c
			}
			if IsBlack(img.At(bnd.Min.X+x, bnd.Min.Y+y)) {
				line[c/8] |= 0x80 >> (c % 8)
			}
		}
		bm.Data[r] = line
	}
	return bm
}

// Packets converts the bitmap to row packets. Equal consecutive rows are
// merged with a repeat count.
func (bm Bitmap) Packets(headPx int) []Packet {
	var out []Packet
	isEmpty := func(b []byte) bool {
		for _, v := range b {
			if v != 0 {
				return false
			}
		}
		return true
	}
	flush := func(start, n int) {
		if n == 0 {
			return
		}
		if isEmpty(bm.Data[start]) {
			for n > 0 {
				k := min(n, 255)
				out = append(out, EmptyRows(start, k))
				start, n = start+k, n-k
			}
			return
		}
		for n > 0 {
			k := min(n, 255)
			out = append(out, BitmapRow(start, k, bm.Data[start], headPx))
			start, n = start+k, n-k
		}
	}
	start := 0
	for r := 1; r <= bm.Rows; r++ {
		if r == bm.Rows || !bytes.Equal(bm.Data[r], bm.Data[start]) {
			flush(start, r-start)
			start = r
		}
	}
	return out
}
