package ui

import (
	"bytes"
	"image"
	"testing"
)

// The quick way of drawing a card must give the very same picture.
func TestCardMatchesTheDistanceFunction(t *testing.T) {
	for _, size := range []image.Point{{200, 90}, {40, 40}, {9, 30}, {30, 7}, {3, 3}, {120, 44}} {
		for _, radius := range []float64{0, 3, 12.5, 22, 500} {
			for _, width := range []float64{0, 1, 2.5, 4} {
				r := image.Rectangle{Min: image.Pt(-4, 6), Max: image.Pt(-4, 6).Add(size)}
				a, b := image.NewGray(image.Rect(0, 0, 160, 100)), image.NewGray(image.Rect(0, 0, 160, 100))
				for i := range a.Pix {
					a.Pix[i], b.Pix[i] = uint8(i), uint8(i)
				}
				card(a, r, radius, width, 200, 30)
				d := roundRect(r, radius)
				paint(b, r, d, 200)
				if width > 0 {
					paint(b, r, outline(d, width), 30)
				}
				if !bytes.Equal(a.Pix, b.Pix) {
					t.Fatalf("size %v radius %v width %v differs", size, radius, width)
				}
			}
		}
	}
}
