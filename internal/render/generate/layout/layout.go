// Measure pages: cell size, grid, and file paths. No pixels.
package layout

import (
	"encoding/binary"
	"fmt"
	"math"
	"path/filepath"

	"github.com/cespare/xxhash/v2"

	"github.com/HardDie/DeckBuilder/internal/config"
	"github.com/HardDie/DeckBuilder/internal/fs"
	"github.com/HardDie/DeckBuilder/internal/images/webp"
)

// Deck is one deck's raw image bytes, in card order.
// Shadow darkens the back in the hidden cell.
type Deck struct {
	ID     string
	Back   []byte
	Faces  [][]byte
	Shadow bool
}

// ImageError is a deck whose first face has no readable image header,
// so its cell size cannot be chosen.
type ImageError struct {
	DeckID string
	Err    error
}

func (e *ImageError) Error() string {
	return fmt.Sprintf("deck %s: read image size: %v", e.DeckID, e.Err)
}
func (e *ImageError) Unwrap() error { return e.Err }

// Page is one sheet the drawer can paint without measuring again.
type Page struct {
	DeckID    string
	Index     int
	Faces     [][]byte
	Back      []byte
	CellW     int
	CellH     int
	Cols      int
	Rows      int
	SheetPath string
	BackPath  string
	Shadow    bool
}

// File is a deck back for BackURL. Body is the stored WebP; compose writes it as
// PNG, since Tabletop Simulator does not read WebP.
type File struct {
	DeckID string
	Path   string
	Body   []byte
}

// sheetVersion is part of every page hash.
// Bump it when sheet drawing changes pixels (resize, paint, shadow, encoder, quality),
// so a page drawn by an older build is not reused.
// 2: faces decode from WebP with libwebp (ADR 027).
// 3: faces decode straight to the cell size with libwebp's rescaler (ADR 032).
const sheetVersion = 3

// backVersion is part of every back file's hash, like sheetVersion for sheets.
// 1: the back file is a PNG encoded from the stored WebP; before, it was the raw stored bytes.
const backVersion = 1

// Pages splits each deck into sheets of at most 69 faces.
// The cell comes from the first face. Later pages keep that cell.
// A sheet is named <deck>_<page>_<hash>.jpg. The hash covers everything drawn on it,
// so an unchanged page keeps its name across renders and can be reused.
func Pages(dir string, decks []Deck) ([]Page, []File, error) {
	var pages []Page
	var backs []File
	for _, deck := range decks {
		if len(deck.Faces) == 0 {
			continue
		}
		cellW, cellH, err := cell(deck.Faces[0])
		if err != nil {
			return nil, nil, &ImageError{DeckID: deck.ID, Err: err}
		}
		backPath := backName(dir, deck.ID, deck.Back)
		backs = append(backs, File{DeckID: deck.ID, Path: backPath, Body: deck.Back})

		index := 1
		var faces [][]byte
		flush := func() {
			cols, rows := grid(len(faces) + 1)
			sum := pageHash(faces, deck.Back, cellW, cellH, cols, rows, deck.Shadow)
			name := fmt.Sprintf("%s_%d_%016x.jpg", deck.ID, index, sum)
			pages = append(pages, Page{
				DeckID:    deck.ID,
				Index:     index,
				Faces:     append([][]byte(nil), faces...),
				Back:      deck.Back,
				CellW:     cellW,
				CellH:     cellH,
				Cols:      cols,
				Rows:      rows,
				SheetPath: fs.PathToAbsolutePath(filepath.Join(dir, name)),
				BackPath:  backPath,
				Shadow:    deck.Shadow,
			})
		}
		for _, face := range deck.Faces {
			if len(faces) >= config.MaxCount {
				flush()
				faces = nil
				index++
			}
			faces = append(faces, face)
		}
		if len(faces) > 0 {
			flush()
		}
	}
	return pages, backs, nil
}

// backName is backside_<deck>_<hash>.png. The hash covers backVersion and the stored bytes.
func backName(dir, title string, raw []byte) string {
	h := xxhash.New()
	var version [8]byte
	binary.LittleEndian.PutUint64(version[:], backVersion)
	_, _ = h.Write(version[:])
	_, _ = h.Write(raw)
	name := fmt.Sprintf("backside_%s_%016x.png", title, h.Sum64())
	return fs.PathToAbsolutePath(filepath.Join(dir, name))
}

// pageHash covers every input that changes a sheet's pixels, in drawing order.
// Card names, descriptions, variables, and counts are not drawn, so they are not hashed.
// Every image is prefixed with its length, so two inputs cannot run together.
func pageHash(faces [][]byte, back []byte, cellW, cellH, cols, rows int, shadow bool) uint64 {
	h := xxhash.New()
	var buf [8]byte
	num := func(v int) {
		binary.LittleEndian.PutUint64(buf[:], uint64(v)) //nolint:gosec // G115: hashed as bits; a sign change is fine.
		_, _ = h.Write(buf[:])
	}
	blob := func(b []byte) {
		num(len(b))
		_, _ = h.Write(b)
	}
	shade := 0
	if shadow {
		shade = 1
	}
	for _, v := range []int{sheetVersion, cellW, cellH, cols, rows, shade, len(faces)} {
		num(v)
	}
	blob(back)
	for _, face := range faces {
		blob(face)
	}
	return h.Sum64()
}

type box struct {
	inner float64
	w     int
	h     int
	set   bool
}

// cell repeats the sheet fit rule on the face's header width and height.
func cell(raw []byte) (int, int, error) {
	w, h, err := headerSize(raw)
	if err != nil {
		return 0, 0, err
	}
	got := apply(w, h, box{})
	return got.w, got.h, nil
}

func apply(cardW, cardH int, cur box) box {
	inner := cur.inner
	if cardW*10 > 10_000 {
		inner = 10_000 / 10 / float64(cardW)
		if int(math.Trunc(float64(cardW)*inner)) > 10_000 {
			inner += 0.01
		}
	}
	if math.Trunc(float64(cardH)*inner)*7 > 10_000 {
		inner = 10_000 / 7 / float64(cardH)
		if int(math.Trunc(float64(cardH)*inner)) > 10_000 {
			inner += 0.01
		}
	}
	if inner == 0 {
		inner = 1
	}
	out := cur
	out.inner = inner
	if !cur.set {
		out.w = int(math.Trunc(float64(cardW) * inner))
		out.h = int(math.Trunc(float64(cardH) * inner))
		out.set = true
	}
	return out
}

// grid is the smallest columns×rows that can hold n cells, from 2×2 to 10×7.
func grid(n int) (cols, rows int) {
	cols = 10
	rows = 7
	maxCards := cols * rows
	for r := config.MinHeight; r <= config.MaxHeight; r++ {
		for c := config.MinWidth; c <= config.MaxWidth; c++ {
			possible := c * r
			if possible < maxCards && possible >= n {
				maxCards = possible
				cols = c
				rows = r
			}
		}
	}
	return
}

// headerSize reads the width and height from the image header only.
// Every stored image is WebP (ADR 027); anything else is an error.
func headerSize(raw []byte) (int, int, error) {
	return webp.Size(raw)
}
