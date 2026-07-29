package capture

import (
	"image"
	"image/color"
	"testing"
)

func TestIsBlank(t *testing.T) {
	tests := []struct {
		name string
		img  image.Image
		want bool
	}{
		{"all-black", solidImage(color.Black), true},
		{"all-white", solidImage(color.White), false},
		{"mixed", mixedImage(), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isBlank(tt.img); got != tt.want {
				t.Errorf("isBlank() =  %v, want %v", got, tt.want)
			}
		})
	}
}

func solidImage(c color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for x := range 100 {
		for y := range 100 {
			img.Set(x, y, c)
		}
	}

	return img
}

func mixedImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for x := range 100 {
		for y := range 100 {
			if x < 50 {
				img.Set(x, y, color.Black)
			} else {
				img.Set(x, y, color.White)
			}
		}
	}
	return img
}
