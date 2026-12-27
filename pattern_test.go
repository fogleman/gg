package gg

import (
	"image"
	"image/color"
	"testing"
)

func TestSurfacePatternNegativeCoordinates(t *testing.T) {
	im := image.NewRGBA(image.Rect(5, 7, 7, 10))
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	im.SetRGBA(6, 9, red)
	im.SetRGBA(5, 7, blue)
	im.SetRGBA(5, 9, blue)
	im.SetRGBA(6, 7, blue)

	for _, tc := range []struct {
		op   RepeatOp
		x, y int
		want color.RGBA
	}{
		{RepeatBoth, -1, -1, red},
		{RepeatX, -3, 2, red},
		{RepeatY, 1, -4, red},
		{RepeatX, 1, -3, color.RGBA{}},
		{RepeatY, -2, 2, color.RGBA{}},
		{RepeatNone, -2, -3, color.RGBA{}},
		{RepeatNone, 1, 2, red},
	} {
		got := NewSurfacePattern(im, tc.op).ColorAt(tc.x, tc.y)
		if color.RGBAModel.Convert(got) != tc.want {
			t.Errorf("operation %d at (%d, %d): got %v, want %v", tc.op, tc.x, tc.y, got, tc.want)
		}
	}
}

func TestEmptySurfacePattern(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 0, 1))
	if got := NewSurfacePattern(im, RepeatBoth).ColorAt(0, 0); color.RGBAModel.Convert(got) != (color.RGBA{}) {
		t.Errorf("empty surface returned %v, want transparent", got)
	}
}
