package capture

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"

	"github.com/kbinani/screenshot"
)

func FullScreen() (string, error) {
	n := screenshot.NumActiveDisplays()

	if n == 0 {
		return "", errors.New("No active displays found")
	}

	bounds := screenshot.GetDisplayBounds(0)
	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return "", errors.New("No active displays found")
	}

	if isBlank(img) {
		return "", errors.New("Captured image is blank")
	}

	return encodeBase64PNG(img)
}

func encodeBase64PNG(img image.Image) (string, error) {
	var buf bytes.Buffer

	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func isBlank(img image.Image) bool {
	b := img.Bounds()
	samples := 0
	blackCount := 0

	for x := b.Min.X; x < b.Max.X; x += b.Dx() / 10 {
		for y := b.Min.Y; y < b.Max.Y; y += b.Dx() / 10 {
			r, g, bl, _ := img.At(x, y).RGBA()
			samples++
			if r == 0 && g == 0 && bl == 0 {
				blackCount++
			}
		}
	}

	return samples > 0 && blackCount == samples
}
