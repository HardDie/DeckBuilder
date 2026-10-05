package back

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/HardDie/DeckBuilder/internal/images/webp"
)

func TestShadeShadowChangesPixels(t *testing.T) {
	t.Parallel()
	img, err := png.Decode(bytes.NewReader(pngBytes(t, 2, 2, color.RGBA{R: 200, G: 200, B: 200, A: 255})))
	if err != nil {
		t.Fatal(err)
	}
	plain := Shade(img, false)
	dark := Shade(img, true)
	if plain.NRGBAAt(0, 0) == dark.NRGBAAt(0, 0) {
		t.Fatal("shadow did not change the pixel")
	}
}

func pngBytes(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// The BackURL file: a PNG with exactly the stored WebP's pixels (TTS does not read WebP).
func TestPNG(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 6, 4))
	for i := range src.Pix {
		src.Pix[i] = uint8(i * 7)
	}
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	stored, err := webp.EncodeLossless(src)
	if err != nil {
		t.Fatal(err)
	}
	out, err := PNG(stored)
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("not a PNG: %v", err)
	}
	nrgba := image.NewNRGBA(got.Bounds())
	draw.Draw(nrgba, nrgba.Rect, got, image.Point{}, draw.Src)
	if !bytes.Equal(nrgba.Pix, src.Pix) {
		t.Fatal("pixels changed")
	}
	if _, err := PNG([]byte("not webp")); err == nil {
		t.Fatal("want an error for bytes that are not WebP")
	}
}
