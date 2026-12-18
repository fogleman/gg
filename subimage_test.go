package gg

import (
	"image"
	"testing"
)

func TestContextForRGBASubImage(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 13, 10))
	rect := image.Rect(4, 3, 10, 8)
	sub := parent.SubImage(rect).(*image.RGBA)
	dc := NewContextForRGBA(sub)
	dc.SetRGB(1, 0, 0)
	dc.DrawRectangle(0, 0, 6, 5)
	dc.Fill()
	dc.SetRGB(0, 1, 0)
	dc.SetLineWidth(2)
	dc.DrawLine(0, 1, 6, 1)
	dc.Stroke()

	if dc.Image() != sub || sub.Bounds() != rect {
		t.Fatal("context changed the supplied image or its bounds")
	}
	for y := 0; y < parent.Bounds().Dy(); y++ {
		for x := 0; x < parent.Bounds().Dx(); x++ {
			c := parent.RGBAAt(x, y)
			switch {
			case !image.Pt(x, y).In(rect):
				if c.A != 0 {
					t.Fatalf("painted outside subimage at (%d, %d)", x, y)
				}
			case y < rect.Min.Y+2:
				if c.G != 255 {
					t.Fatalf("missing stroke at (%d, %d)", x, y)
				}
			default:
				if c.R != 255 {
					t.Fatalf("missing fill at (%d, %d)", x, y)
				}
			}
		}
	}
}
