package gg

import (
	"image/color"
	"testing"
)

func TestLinearGradientClampsToColorStops(t *testing.T) {
	gradient := NewLinearGradient(0, 0, 8, 0)
	first := color.RGBA{R: 64, A: 255}
	last := color.RGBA{R: 192, A: 255}
	gradient.AddColorStop(0.25, first)
	gradient.AddColorStop(0.75, last)

	for _, test := range []struct {
		x    int
		want color.RGBA
	}{
		{1, first},
		{2, first},
		{4, color.RGBA{R: 128, A: 255}},
		{6, last},
		{7, last},
	} {
		got := color.RGBAModel.Convert(gradient.ColorAt(test.x, 0))
		if got != test.want {
			t.Errorf("ColorAt(%d, 0) = %v, want %v", test.x, got, test.want)
		}
	}
}
