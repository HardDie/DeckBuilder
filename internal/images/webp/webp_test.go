package webp

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

// gradient is an opaque test picture, or one whose left half is transparent.
func gradient(w, h int, alpha bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBA{uint8(x * 255 / w), uint8(y * 255 / h), 128, 255}
			if alpha && x < w/2 {
				c.A = 0
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func TestEncodeDecode(t *testing.T) {
	tests := []struct {
		name      string
		img       *image.NRGBA
		wantAlpha bool
	}{
		{"opaque", gradient(64, 48, false), false},
		{"transparent half", gradient(64, 48, true), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := Encode(tt.img, 95)
			if err != nil {
				t.Fatal(err)
			}
			if !IsWebP(data) {
				t.Fatalf("not a WebP header: % x", data[:12])
			}
			if got := bytes.Contains(data, []byte("ALPH")); got != tt.wantAlpha {
				t.Fatalf("alpha chunk %v, want %v", got, tt.wantAlpha)
			}
			w, h, err := Size(data)
			if err != nil || w != 64 || h != 48 {
				t.Fatalf("Size = %d, %d, %v", w, h, err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if got.Rect != tt.img.Rect {
				t.Fatalf("bounds %v", got.Rect)
			}
			if a := got.NRGBAAt(0, 0).A; tt.wantAlpha && a != 0 {
				t.Fatalf("transparent pixel came back with alpha %d", a)
			}
		})
	}
}

// A sub-image starts at its own top-left pixel, not at the parent's.
func TestEncodeSubImage(t *testing.T) {
	parent := gradient(64, 48, false)
	sub := parent.SubImage(image.Rect(32, 0, 64, 48)).(*image.NRGBA)
	data, err := Encode(sub, 100)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	want := sub.NRGBAAt(32, 0).R
	if r := got.NRGBAAt(0, 0).R; r < want-8 || r > want+8 {
		t.Fatalf("first pixel red %d, want about %d (the sub-image's, not the parent's)", r, want)
	}
}

func TestEncodeBadSize(t *testing.T) {
	for _, r := range []image.Rectangle{image.Rect(0, 0, 0, 10), image.Rect(0, 0, MaxSide+1, 1)} {
		if _, err := Encode(image.NewNRGBA(r), 95); !errors.Is(err, ErrEncode) {
			t.Errorf("size %v: got %v, want ErrEncode", r.Size(), err)
		}
	}
}

func TestDecodeBadData(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("RIFF\x00\x00\x00\x00WEBPjunk"), []byte("not an image")} {
		if _, err := Decode(data); !errors.Is(err, ErrDecode) {
			t.Errorf("%q: got %v, want ErrDecode", data, err)
		}
	}
}

func TestIsWebP(t *testing.T) {
	for data, want := range map[string]bool{
		"RIFF\x10\x00\x00\x00WEBPVP8 ": true,
		"RIFF\x10\x00\x00\x00WAVEfmt ": false,
		"\x89PNG\r\n\x1a\n":            false,
		"RIFF":                         false,
	} {
		if got := IsWebP([]byte(data)); got != want {
			t.Errorf("IsWebP(%q) = %v, want %v", data, got, want)
		}
	}
}

// Lossless keeps every visible pixel, including partly transparent ones.
func TestEncodeLossless(t *testing.T) {
	img := gradient(64, 48, true)
	img.SetNRGBA(40, 10, color.NRGBA{200, 100, 50, 128})
	data, err := EncodeLossless(img)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			want := img.NRGBAAt(x, y)
			if want.A == 0 {
				if a := got.NRGBAAt(x, y).A; a != 0 {
					t.Fatalf("(%d,%d) alpha %d, want 0", x, y, a)
				}
				continue
			}
			if g := got.NRGBAAt(x, y); g != want {
				t.Fatalf("(%d,%d) = %v, want %v", x, y, g, want)
			}
		}
	}
}

func TestDecodeScaled(t *testing.T) {
	tests := []struct {
		name string
		img  *image.NRGBA
		w, h int
	}{
		{"shrink", gradient(64, 48, false), 32, 24},
		{"same size", gradient(64, 48, false), 64, 48},
		{"stretch to another ratio", gradient(64, 48, false), 20, 30},
		{"grow", gradient(32, 24, false), 64, 48},
		{"transparent half", gradient(64, 48, true), 32, 24},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := EncodeLossless(tt.img)
			if err != nil {
				t.Fatal(err)
			}
			got, err := DecodeScaled(data, tt.w, tt.h)
			if err != nil {
				t.Fatal(err)
			}
			if got.Rect != image.Rect(0, 0, tt.w, tt.h) {
				t.Fatalf("size %v, want %dx%d", got.Rect, tt.w, tt.h)
			}
			// Compare with the source pixel under each output pixel's centre,
			// premultiplied like the output: the rescaler averages, so allow a margin.
			sw, sh := tt.img.Rect.Dx(), tt.img.Rect.Dy()
			for y := 0; y < tt.h; y++ {
				for x := 0; x < tt.w; x++ {
					src := tt.img.NRGBAAt((2*x+1)*sw/(2*tt.w), (2*y+1)*sh/(2*tt.h))
					want := color.RGBAModel.Convert(src).(color.RGBA)
					have := got.RGBAAt(x, y)
					if diff(have.R, want.R) > 24 || diff(have.G, want.G) > 24 || diff(have.B, want.B) > 24 || diff(have.A, want.A) > 24 {
						t.Fatalf("pixel (%d,%d) = %v, want about %v", x, y, have, want)
					}
				}
			}
		})
	}
}

func diff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// At its own size, DecodeScaled gives Decode's pixels, premultiplied.
func TestDecodeScaledSameSizeMatchesDecode(t *testing.T) {
	data, err := EncodeLossless(gradient(64, 48, false))
	if err != nil {
		t.Fatal(err)
	}
	full, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	scaled, err := DecodeScaled(data, 64, 48)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(full.Pix, scaled.Pix) {
		t.Fatal("opaque pixels differ")
	}
}

func TestDecodeScaledRejects(t *testing.T) {
	data, err := Encode(gradient(16, 16, false), 90)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		data []byte
		w, h int
	}{
		{"empty", nil, 8, 8},
		{"not webp", []byte("not a webp image at all"), 8, 8},
		{"truncated", data[:len(data)/2], 8, 8},
		{"zero width", data, 0, 8},
		{"too tall", data, 8, MaxSide + 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DecodeScaled(tt.data, tt.w, tt.h); !errors.Is(err, ErrDecode) {
				t.Fatalf("err = %v, want ErrDecode", err)
			}
		})
	}
}
