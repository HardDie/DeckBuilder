package write

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HardDie/DeckBuilder/internal/images/webp"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/back"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/draw/libjpeg"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/fit"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/paint"
)

func TestRunRecoversPanic(t *testing.T) {
	ran := make([]bool, 3)
	jobs := []func() error{
		func() error { ran[0] = true; return nil },
		func() error { ran[1] = true; panic("boom") },
		func() error { ran[2] = true; return nil },
	}
	err := run(jobs)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err %v, want the panic", err)
	}
	for i, ok := range ran {
		if !ok {
			t.Fatalf("job %d did not run", i)
		}
	}
}

func TestDrawMatchesLibjpeg(t *testing.T) {
	face := webpBytes(t, 8, 12, color.RGBA{R: 220, G: 20, B: 40, A: 255})
	rawBack := webpBytes(t, 8, 12, color.RGBA{G: 180, B: 40, A: 255})
	path := filepath.Join(t.TempDir(), "sheet.jpg")
	if _, err := Draw([][]byte{face}, rawBack, 8, 12, false, path); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sheet := painted(t, [][]byte{face}, rawBack, 8, 12, false)
	want, err := libjpeg.Encode(sheet)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("file %d bytes, libjpeg %d bytes", len(got), len(want))
	}
	var std bytes.Buffer
	if err := jpeg.Encode(&std, sheet, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(got, std.Bytes()) {
		t.Fatal("sheet jpeg matches image/jpeg")
	}
}

func TestDrawShadowChangesPixels(t *testing.T) {
	face := webpBytes(t, 8, 12, color.RGBA{R: 200, A: 255})
	rawBack := webpBytes(t, 8, 12, color.RGBA{B: 200, A: 255})
	plain := filepath.Join(t.TempDir(), "a.jpg")
	shaded := filepath.Join(t.TempDir(), "b.jpg")
	if _, err := Draw([][]byte{face}, rawBack, 8, 12, false, plain); err != nil {
		t.Fatal(err)
	}
	if _, err := Draw([][]byte{face}, rawBack, 8, 12, true, shaded); err != nil {
		t.Fatal(err)
	}
	a, err := os.ReadFile(plain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(shaded)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) {
		t.Fatal("shadow did not change the sheet")
	}
}

func TestDrawUsesTheGivenCell(t *testing.T) {
	face := webpBytes(t, 8, 12, color.RGBA{G: 180, A: 255})
	rawBack := webpBytes(t, 8, 12, color.RGBA{R: 180, A: 255})
	path := filepath.Join(t.TempDir(), "sheet.jpg")
	if _, err := Draw([][]byte{face}, rawBack, 4, 6, false, path); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 8 || img.Bounds().Dy() != 12 {
		t.Fatalf("sheet %v", img.Bounds())
	}
}

func painted(t *testing.T, faces [][]byte, rawBack []byte, cellW, cellH int, shadow bool) image.Image {
	t.Helper()
	drawn := make([]image.Image, len(faces))
	for i, raw := range faces {
		// Faces decode straight to the cell (ADR 032).
		img, err := webp.DecodeScaled(raw, cellW, cellH)
		if err != nil {
			t.Fatal(err)
		}
		drawn[i] = img
	}
	decoded, err := webp.Decode(rawBack)
	if err != nil {
		t.Fatal(err)
	}
	sheet, _, _ := paint.Canvas(cellW, cellH, drawn, fit.Resize(back.Shade(decoded, shadow), cellW, cellH))
	return sheet
}

// webpBytes is a one-color image stored as the app stores images (WebP, ADR 027).
func webpBytes(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, c.A})
		}
	}
	data, err := webp.EncodeLossless(img)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDrawMarksUndecodableImages(t *testing.T) {
	good := webpBytes(t, 8, 12, color.RGBA{R: 200, A: 255})
	// A valid header, then zeros instead of image data: it does not decode.
	broken := append(append([]byte{}, good[:20]...), make([]byte, 40)...)
	path := filepath.Join(t.TempDir(), "sheet.jpg")

	tests := []struct {
		name  string
		faces [][]byte
		back  []byte
		where string
	}{
		{"face", [][]byte{good, broken}, good, "face 2"},
		{"back", [][]byte{good}, broken, "back"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Draw(tt.faces, tt.back, 8, 12, false, path)
			if !errors.Is(err, ErrUndecodable) || !strings.Contains(err.Error(), tt.where) {
				t.Fatalf("err %v, want ErrUndecodable naming %s", err, tt.where)
			}
		})
	}
}

func TestDrawReportsTimings(t *testing.T) {
	face := webpBytes(t, 64, 96, color.RGBA{R: 220, A: 255})
	rawBack := webpBytes(t, 64, 96, color.RGBA{B: 180, A: 255})
	path := filepath.Join(t.TempDir(), "sheet.jpg")
	got, err := Draw([][]byte{face, face}, rawBack, 32, 48, true, path)
	if err != nil {
		t.Fatal(err)
	}
	for name, d := range map[string]time.Duration{
		"jobs": got.Jobs, "decode": got.Decode, "resize": got.Resize,
		"paint": got.Paint, "encode": got.Encode, "write": got.Write,
	} {
		if d <= 0 {
			t.Errorf("%s = %v, want > 0", name, d)
		}
	}
}
