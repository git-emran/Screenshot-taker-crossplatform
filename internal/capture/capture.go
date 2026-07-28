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
}
