package images

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

// app1 is a JPEG APP1 segment whose EXIF IFD0 has one Orientation entry.
func app1(order binary.ByteOrder, orientation uint16) []byte {
	var tiff bytes.Buffer
	if order == binary.LittleEndian {
		tiff.WriteString("II")
	} else {
		tiff.WriteString("MM")
	}
	_ = binary.Write(&tiff, order, uint16(42))
	_ = binary.Write(&tiff, order, uint32(8)) // IFD0 right after the header
	_ = binary.Write(&tiff, order, uint16(1)) // one entry
	_ = binary.Write(&tiff, order, uint16(0x0112))
	_ = binary.Write(&tiff, order, uint16(3)) // SHORT
	_ = binary.Write(&tiff, order, uint32(1))
	_ = binary.Write(&tiff, order, orientation)
	_ = binary.Write(&tiff, order, uint16(0)) // pad the 4-byte value field
	_ = binary.Write(&tiff, order, uint32(0)) // no next IFD
	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	seg := []byte{0xFF, 0xE1}
	seg = binary.BigEndian.AppendUint16(seg, uint16(len(payload)+2))
	return append(seg, payload...)
}

// withAPP1 puts an APP1 segment right after the JPEG start marker.
func withAPP1(jpg, seg []byte) []byte {
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	return append(out, jpg[2:]...)
}

func TestJPEGOrientation(t *testing.T) {
	soiEOI := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	tests := []struct {
		name string
		data []byte
		want int
	}{
		{"little endian 6", withAPP1(soiEOI, app1(binary.LittleEndian, 6)), 6},
		{"big endian 3", withAPP1(soiEOI, app1(binary.BigEndian, 3)), 3},
		{"big endian 8", withAPP1(soiEOI, app1(binary.BigEndian, 8)), 8},
		{"no exif", soiEOI, 1},
		{"value out of range", withAPP1(soiEOI, app1(binary.LittleEndian, 9)), 1},
		{"not a jpeg", []byte("\x89PNG\r\n\x1a\n"), 1},
		{"truncated segment", []byte{0xFF, 0xD8, 0xFF, 0xE1, 0x10, 0x00, 'E'}, 1},
		{"other APP1 (XMP)", withAPP1(soiEOI, append([]byte{0xFF, 0xE1, 0x00, 0x08}, "http"...)), 1},
		{"empty", nil, 1},
		{"after APP0 (JFIF)", withAPP1(soiEOI, append([]byte{0xFF, 0xE0, 0x00, 0x04, 'J', 'F'}, app1(binary.LittleEndian, 7)...)), 7},
		{"after fill and restart markers", withAPP1(soiEOI, append([]byte{0xFF, 0xFF, 0xFF, 0xD0, 0xFF, 0x01}, app1(binary.BigEndian, 4)...)), 4},
		{"image data before EXIF", withAPP1(soiEOI, append([]byte{0xFF, 0xDA}, app1(binary.LittleEndian, 6)...)), 1},
		{"garbage between segments", withAPP1(soiEOI, append([]byte{0x00}, app1(binary.LittleEndian, 6)...)), 1},
		{"segment size below 2", []byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x01, 0xFF, 0xD9}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := jpegOrientation(tt.data); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// TestOrient follows the source's top-left pixel (red) through each orientation.
func TestOrient(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	tests := []struct {
		orientation int
		size        image.Point
		red         image.Point
	}{
		{1, image.Pt(3, 2), image.Pt(0, 0)},
		{2, image.Pt(3, 2), image.Pt(2, 0)},
		{3, image.Pt(3, 2), image.Pt(2, 1)},
		{4, image.Pt(3, 2), image.Pt(0, 1)},
		{5, image.Pt(2, 3), image.Pt(0, 0)},
		{6, image.Pt(2, 3), image.Pt(1, 0)},
		{7, image.Pt(2, 3), image.Pt(1, 2)},
		{8, image.Pt(2, 3), image.Pt(0, 2)},
		{9, image.Pt(3, 2), image.Pt(0, 0)},
	}
	for _, tt := range tests {
		got := orient(src, tt.orientation)
		if got.Rect.Size() != tt.size {
			t.Errorf("orientation %d: size %v, want %v", tt.orientation, got.Rect.Size(), tt.size)
			continue
		}
		for y := 0; y < tt.size.Y; y++ {
			for x := 0; x < tt.size.X; x++ {
				isRed := got.NRGBAAt(x, y).R == 255
				if isRed != (image.Pt(x, y) == tt.red) {
					t.Errorf("orientation %d: pixel (%d,%d) red=%v, want red only at %v", tt.orientation, x, y, isRed, tt.red)
				}
			}
		}
	}
}

// ifdEntry is one 12-byte IFD0 entry: tag, type, and a SHORT value.
type ifdEntry struct {
	tag, typ, value uint16
}

// tiffPayload is an APP1 "Exif" payload: the TIFF header, then IFD0 at ifdOffset.
// count is the entry count written in IFD0; it may differ from len(entries).
func tiffPayload(order binary.ByteOrder, magic uint16, ifdOffset uint32, count uint16, entries ...ifdEntry) []byte {
	var tiff bytes.Buffer
	if order == binary.LittleEndian {
		tiff.WriteString("II")
	} else {
		tiff.WriteString("MM")
	}
	_ = binary.Write(&tiff, order, magic)
	_ = binary.Write(&tiff, order, ifdOffset)
	_ = binary.Write(&tiff, order, count)
	for _, e := range entries {
		_ = binary.Write(&tiff, order, e.tag)
		_ = binary.Write(&tiff, order, e.typ)
		_ = binary.Write(&tiff, order, uint32(1))
		_ = binary.Write(&tiff, order, e.value)
		_ = binary.Write(&tiff, order, uint16(0))
	}
	return append([]byte("Exif\x00\x00"), tiff.Bytes()...)
}

func TestExifOrientation(t *testing.T) {
	le, be := binary.LittleEndian, binary.BigEndian
	orientation := func(v uint16) ifdEntry { return ifdEntry{0x0112, 3, v} }
	other := ifdEntry{0x010F, 3, 7} // Make, as a SHORT: any tag that is not Orientation
	tests := []struct {
		name string
		data []byte
		want int
	}{
		{"little endian", tiffPayload(le, 42, 8, 1, orientation(6)), 6},
		{"big endian", tiffPayload(be, 42, 8, 1, orientation(2)), 2},
		{"after another tag", tiffPayload(le, 42, 8, 2, other, orientation(5)), 5},
		{"value 1", tiffPayload(le, 42, 8, 1, orientation(1)), 1},
		{"value 0", tiffPayload(le, 42, 8, 1, orientation(0)), 0},
		{"value 9", tiffPayload(le, 42, 8, 1, orientation(9)), 0},
		{"no orientation tag", tiffPayload(le, 42, 8, 1, other), 0},
		{"no entries", tiffPayload(le, 42, 8, 0), 0},
		{"orientation not SHORT", tiffPayload(le, 42, 8, 1, ifdEntry{0x0112, 4, 6}), 0},
		{"count past the end", tiffPayload(le, 42, 8, 3, other), 0},
		{"entry cut short", tiffPayload(le, 42, 8, 1, orientation(6))[:6+8+2+6], 0},
		{"bad magic", tiffPayload(le, 43, 8, 1, orientation(6)), 0},
		{"IFD inside the header", tiffPayload(le, 42, 4, 1, orientation(6)), 0},
		{"IFD past the end", tiffPayload(le, 42, 4096, 1, orientation(6)), 0},
		{"unknown byte order", append([]byte("Exif\x00\x00XX"), tiffPayload(le, 42, 8, 1, orientation(6))[8:]...), 0},
		{"TIFF header cut short", []byte("Exif\x00\x00II*\x00"), 0},
		{"not Exif", append([]byte("Exif\x00X"), tiffPayload(le, 42, 8, 1, orientation(6))[6:]...), 0},
		{"empty", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exifOrientation(tt.data); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// FuzzJPEGOrientation feeds any bytes to the parsers: they never panic,
// and the result is always a valid orientation.
func FuzzJPEGOrientation(f *testing.F) {
	soiEOI := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	f.Add(withAPP1(soiEOI, app1(binary.LittleEndian, 6)))
	f.Add(withAPP1(soiEOI, app1(binary.BigEndian, 3)))
	f.Add(soiEOI)
	f.Add([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0x10, 0x00, 'E'})
	f.Fuzz(func(t *testing.T, data []byte) {
		if o := jpegOrientation(data); o < 1 || o > 8 {
			t.Fatalf("jpegOrientation = %d, want 1–8", o)
		}
		// The payload alone, as the APP1 segment would hand it over.
		if o := exifOrientation(append([]byte("Exif\x00\x00"), data...)); o < 0 || o > 8 {
			t.Fatalf("exifOrientation = %d, want 0–8", o)
		}
	})
}
