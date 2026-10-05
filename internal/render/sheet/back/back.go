// The deck back as drawn on the sheet.
package back

import (
	"bytes"
	"image"
	"image/png"

	"github.com/disintegration/imaging"

	"github.com/HardDie/DeckBuilder/internal/images/webp"
)

// Shade darkens by 30 when shadow is on.
// Brightness 0 still converts the image.
func Shade(img image.Image, shadow bool) *image.NRGBA {
	if shadow {
		return imaging.AdjustBrightness(img, -30)
	}
	return imaging.AdjustBrightness(img, 0)
}

// PNG turns a stored back (WebP) into the PNG written for BackURL.
// Tabletop Simulator reads PNG and JPEG, not WebP. PNG keeps every pixel.
func PNG(stored []byte) ([]byte, error) {
	img, err := webp.Decode(stored)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
