// Draw one measured page and write a libjpeg-turbo quality-80 JPEG.
// Decode and Cells.Write are the two halves, so a caller can paint one page
// while the next one decodes.
package write

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HardDie/DeckBuilder/internal/fs"
	"github.com/HardDie/DeckBuilder/internal/images/webp"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/back"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/draw/libjpeg"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/fit"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/paint"
)

// ErrUndecodable marks a face or back that does not decode; the decoder's text follows it.
var ErrUndecodable = errors.New("image does not decode")

// Timings is how long each part of one Draw took.
// Jobs is the wall time of the parallel decode and resize.
// Decode covers the faces' scaled decode; Resize is the back's shade and resize.
// Decode and Resize add up every job, so they can exceed Jobs.
type Timings struct {
	Jobs   time.Duration
	Decode time.Duration
	Resize time.Duration
	Paint  time.Duration
	Encode time.Duration
	Write  time.Duration
}

// Draw paints faces and the back into path and reports how long each part took.
// It is Decode, then Cells.Write.
func Draw(faces [][]byte, rawBack []byte, cellW, cellH int, shadow bool, path string) (Timings, error) {
	cells, t, err := Decode(faces, rawBack, cellW, cellH, shadow)
	if err != nil {
		return t, err
	}
	w, err := cells.Write(path)
	t.Paint, t.Encode, t.Write = w.Paint, w.Encode, w.Write
	return t, err
}

// Cells is one page's faces and back, decoded and resized to the cell, ready to paint.
type Cells struct {
	faces        []image.Image
	back         image.Image
	cellW, cellH int
}

// Decode decodes faces and the back for one page, at the cell size.
// Cell width and height are already chosen. Faces and back are the stored WebP bytes:
// rendering decodes WebP only, with libwebp (ADR 027).
// A face decodes straight to the cell with libwebp's rescaler (ADR 032).
// The back decodes at full size, is shaded, then resized with stb (ADR 022):
// the shadow darkens the full image, as it always did.
// The jobs run in parallel, at most GOMAXPROCS at a time.
// Timings fills Jobs, Decode, and Resize (the back only).
func Decode(faces [][]byte, rawBack []byte, cellW, cellH int, shadow bool) (*Cells, Timings, error) {
	var t Timings
	var decodeSum, resizeSum atomic.Int64
	cells := &Cells{faces: make([]image.Image, len(faces)), cellW: cellW, cellH: cellH}
	jobs := make([]func() error, 0, len(faces)+1)
	for i, raw := range faces {
		jobs = append(jobs, func() error {
			start := time.Now()
			img, err := webp.DecodeScaled(raw, cellW, cellH)
			decodeSum.Add(int64(time.Since(start)))
			if err != nil {
				return fmt.Errorf("%w: face %d: %v", ErrUndecodable, i+1, err)
			}
			cells.faces[i] = img
			return nil
		})
	}
	jobs = append(jobs, func() error {
		start := time.Now()
		img, err := webp.Decode(rawBack)
		decoded := time.Now()
		decodeSum.Add(int64(decoded.Sub(start)))
		if err != nil {
			return fmt.Errorf("%w: back: %v", ErrUndecodable, err)
		}
		cells.back = toRGBA(fit.Resize(back.Shade(img, shadow), cellW, cellH))
		resizeSum.Add(int64(time.Since(decoded)))
		return nil
	})
	start := time.Now()
	err := run(jobs)
	t.Jobs = time.Since(start)
	t.Decode = time.Duration(decodeSum.Load())
	t.Resize = time.Duration(resizeSum.Load())
	if err != nil {
		return nil, t, err
	}
	return cells, t, nil
}

// Write paints the cells on one page, encodes it as JPEG, and writes it to path.
// It runs on the calling goroutine. Timings fills Paint, Encode, and Write.
func (c *Cells) Write(path string) (Timings, error) {
	var t Timings
	start := time.Now()
	sheet, _, _ := paint.Canvas(c.cellW, c.cellH, c.faces, c.back)
	t.Paint = time.Since(start)
	start = time.Now()
	body, err := libjpeg.Encode(sheet)
	t.Encode = time.Since(start)
	if err != nil {
		return t, err
	}
	start = time.Now()
	err = fs.CreateAndProcess(path, body, fs.BinToWriter)
	t.Write = time.Since(start)
	return t, err
}

// toRGBA converts img to the page's layout, premultiplied RGBA.
// It runs in the parallel jobs, so painting is a plain copy on one goroutine.
// It is the same draw.Draw that painting did before, so pixels do not change.
func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}

// run calls every job on at most GOMAXPROCS goroutines and returns the first error in job order.
func run(jobs []func() error) error {
	errs := make([]error, len(jobs))
	next := make(chan int)
	var wg sync.WaitGroup
	workers := min(runtime.GOMAXPROCS(0), len(jobs))
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range next {
				errs[i] = callJob(jobs[i])
			}
		}()
	}
	for i := range jobs {
		next <- i
	}
	close(next)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// callJob runs job and turns a panic into its error.
// A panic in a worker goroutine would otherwise end the whole app.
func callJob(job func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	return job()
}
