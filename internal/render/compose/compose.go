// Run a render: plan it, then draw the sheets.
package compose

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
	"github.com/HardDie/DeckBuilder/internal/fs"
	"github.com/HardDie/DeckBuilder/internal/render/generate"
	"github.com/HardDie/DeckBuilder/internal/render/generate/catalog"
	renderprogress "github.com/HardDie/DeckBuilder/internal/render/progress"
	"github.com/HardDie/DeckBuilder/internal/render/results"
	sheetback "github.com/HardDie/DeckBuilder/internal/render/sheet/back"
	"github.com/HardDie/DeckBuilder/internal/render/sheet/write"
	servicesCard "github.com/HardDie/DeckBuilder/internal/services/card"
	servicesCollection "github.com/HardDie/DeckBuilder/internal/services/collection"
	servicesDeck "github.com/HardDie/DeckBuilder/internal/services/deck"
	servicesGame "github.com/HardDie/DeckBuilder/internal/services/game"
	servicesMigration "github.com/HardDie/DeckBuilder/internal/services/migration"
	servicesTTS "github.com/HardDie/DeckBuilder/internal/services/tts"
	"github.com/HardDie/DeckBuilder/internal/tts_entity"
)

type Generator interface {
	GenerateGame(gameID string, req GenerateGameRequest) error
	// Stop ends a running render early: the sheet being drawn finishes, no
	// other starts. No JSON is written and the previous files stay; the sheets
	// drawn so far are kept and the next render reuses them. No-op when idle.
	Stop()
	// ClearResults removes every game's render from result/, so the next
	// render draws every sheet again. It returns the bytes freed.
	// It refuses with ErrRenderInProgress while a render runs.
	ClearResults() (int64, error)
}

// errStopped ends a run that Stop asked to end.
var errStopped = errors.New("render stopped")

type GenerateGameRequest struct {
	SortOrder string
}

type runner struct {
	cfg               *config.Config
	serviceGame       servicesGame.Game
	serviceCollection servicesCollection.Collection
	serviceDeck       servicesDeck.Deck
	serviceCard       servicesCard.Card
	serviceMigration  servicesMigration.Migration
	serviceTTS        servicesTTS.TTS

	// running is true from the start of GenerateGame until the run ends.
	// A second call meanwhile gets GenerateInProgress.
	running atomic.Bool
	// stop is set by Stop and read before every back and sheet.
	stop atomic.Bool
}

func New(
	cfg *config.Config,
	serviceGame servicesGame.Game,
	serviceCollection servicesCollection.Collection,
	serviceDeck servicesDeck.Deck,
	serviceCard servicesCard.Card,
	serviceMigration servicesMigration.Migration,
	serviceTTS servicesTTS.TTS,
) Generator {
	return &runner{
		cfg:               cfg,
		serviceGame:       serviceGame,
		serviceCollection: serviceCollection,
		serviceDeck:       serviceDeck,
		serviceCard:       serviceCard,
		serviceMigration:  serviceMigration,
		serviceTTS:        serviceTTS,
	}
}

func (s *runner) GenerateGame(gameID string, req GenerateGameRequest) error {
	if !s.running.CompareAndSwap(false, true) {
		return apperr.ErrRenderInProgress
	}
	s.stop.Store(false)
	// Release on an early error. Once the goroutine starts, it releases instead.
	started := false
	defer func() {
		if !started {
			s.running.Store(false)
		}
	}()

	gameItem, err := s.serviceGame.Item(gameID)
	if err != nil {
		return err
	}
	start := time.Now()
	// Card scale and back shadow come from the game, its collections, and its decks (ADR 029).
	decks, order, err := catalog.Collect(gameItem.ID, req.SortOrder, gameItem.Style, s.serviceCollection, s.serviceDeck, s.serviceCard)
	if err != nil {
		return err
	}
	collected := time.Now()
	// Every deck needs a back and every card a face. Say what is missing instead of starting.
	missing, err := generate.MissingImages(decks, order, s.serviceDeck)
	if err != nil {
		return err
	}
	slog.Debug("render catalog", "game", gameItem.ID, "decks", len(order), "cards", countCards(decks),
		"collect_ms", collected.Sub(start).Milliseconds(),
		"check_images_ms", time.Since(collected).Milliseconds())
	if len(missing) > 0 {
		return apperr.With(apperr.ErrMissingImages, missingMessage(missing))
	}
	// Rendering decodes WebP only (ADR 027). A game made by an older version waits
	// for its conversion; one whose images are all WebP already is marked here.
	notWebP, err := s.serviceMigration.EnsureConverted(gameItem.ID)
	if err != nil {
		return err
	}
	if len(notWebP) > 0 {
		return apperr.With(apperr.ErrImagesNotConverted, notConvertedMessage(notWebP, decks, order))
	}
	// Each game renders into its own folder; the previous files stay until the run succeeds.
	folder, err := results.Open(s.cfg.Results(), gameItem.ID)
	if err != nil {
		return err
	}
	renderprogress.Begin()
	started = true
	go func() {
		defer s.running.Store(false)
		err := s.safeRun(folder, gameItem, decks, order, start)
		if errors.Is(err, errStopped) {
			renderprogress.MarkStopped()
			slog.Info("render stopped", "game", gameItem.ID, "duration_ms", time.Since(start).Milliseconds())
			return
		}
		if err != nil {
			renderprogress.Fail(err)
			slog.Error("render failed", "game", gameItem.ID, "err", err)
			return
		}
		renderprogress.Finish()
	}()
	return nil
}

func (s *runner) Stop() {
	if s.running.Load() {
		s.stop.Store(true)
	}
}

func (s *runner) ClearResults() (int64, error) {
	// Holding running keeps a render from starting while the files go.
	if !s.running.CompareAndSwap(false, true) {
		return 0, apperr.ErrRenderInProgress
	}
	defer s.running.Store(false)

	size, err := results.Clear(s.cfg.Results())
	if err != nil {
		return 0, err
	}
	slog.Info("render results cleared", "bytes", size)
	return size, nil
}

// missingShown caps the list in the message; the rest is counted.
const missingShown = 5

// missingMessage is the text the window shows when images are missing.
func missingMessage(missing []string) string {
	shown := missing[:min(len(missing), missingShown)]
	msg := "Render needs an image for every deck and card. Missing: " + strings.Join(shown, "; ")
	if rest := len(missing) - len(shown); rest > 0 {
		msg += fmt.Sprintf("; and %d more", rest)
	}
	return msg + "."
}

// notConvertedMessage is the text the window shows when images are not WebP yet.
// Images are named by catalog names, like missingMessage; the rest are counted.
func notConvertedMessage(images []servicesMigration.NotConverted, decks map[catalog.Deck][]catalog.Card, order []catalog.Deck) string {
	type cardKey struct {
		collection, deck string
		id               int64
	}
	deckNames := make(map[string]string, len(order))
	cardNames := make(map[cardKey]string)
	for _, d := range order {
		deckNames[d.ID] = d.Name
		for _, c := range decks[d] {
			cardNames[cardKey{c.CollectionID, d.ID, c.ID}] = c.Name
		}
	}
	name := func(n servicesMigration.NotConverted) string {
		deck := deckNames[n.Deck]
		if deck == "" {
			deck = n.Deck
		}
		switch {
		case n.CardID != 0:
			card := cardNames[cardKey{n.Collection, n.Deck, n.CardID}]
			if card == "" {
				card = strconv.FormatInt(n.CardID, 10)
			}
			return fmt.Sprintf("card %q in deck %q", card, deck)
		case n.Deck != "":
			return fmt.Sprintf("back of deck %q", deck)
		case n.Collection != "":
			return fmt.Sprintf("image of collection %q", n.Collection)
		default:
			return "the game image"
		}
	}
	shown := images[:min(len(images), missingShown)]
	names := make([]string, len(shown))
	for i, n := range shown {
		names[i] = name(n)
	}
	msg := "Render needs every image converted to WebP. Not converted: " + strings.Join(names, "; ")
	if rest := len(images) - len(shown); rest > 0 {
		msg += fmt.Sprintf("; and %d more", rest)
	}
	return msg + ". Convert them first (the Render button offers it), or replace those images."
}

// safeRun calls run and turns a panic into an error.
// The goroutine then fails the progress like any other error.
func (s *runner) safeRun(
	folder results.Folder,
	gameItem *entitiesGame.Game,
	decks map[catalog.Deck][]catalog.Card,
	order []catalog.Deck,
	start time.Time,
) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	return s.run(folder, gameItem, decks, order, start)
}

// countCards is the number of catalog cards over all decks.
func countCards(decks map[catalog.Deck][]catalog.Card) int {
	n := 0
	for _, cards := range decks {
		n += len(cards)
	}
	return n
}

// run draws the plan into the folder. It returns errStopped once Stop was called.
// A file whose name is already there is reused: names carry a hash of their content.
// Files the plan does not use are removed only after everything was written.
// start is when GenerateGame began; each step is logged at Debug with its time.
func (s *runner) run(
	folder results.Folder,
	gameItem *entitiesGame.Game,
	decks map[catalog.Deck][]catalog.Card,
	order []catalog.Deck,
	start time.Time,
) error {
	var t stepTimes
	step := time.Now()
	plan, err := generate.Prepare(folder.Dir(), gameItem, decks, order, s.serviceDeck, s.serviceCard)
	if err != nil {
		return err
	}
	if s.stop.Load() {
		return errStopped
	}
	t.prepare, step = time.Since(step), time.Now()

	if err := s.writeBacks(folder, plan.Backs); err != nil {
		return err
	}
	t.backs, step = time.Since(step), time.Now()

	reused, err := s.writeSheets(folder, plan.Sheets, &t.drawn)
	if err != nil {
		return err
	}
	t.sheets, step = time.Since(step), time.Now()

	err = folder.Write(plan.JSONPath, func(tmp string) error {
		return fs.CreateAndProcess(tmp, plan.Root, fs.JSONToWriter[tts_entity.RootObjects])
	})
	if err != nil {
		return err
	}
	folder.RemoveStale()
	t.files, step = time.Since(step), time.Now()

	s.serviceTTS.SendToTTS(plan.Bag)
	t.tts = time.Since(step)

	t.log(gameItem.ID, start)
	slog.Info("render finished", "game", gameItem.ID, "sheets", len(plan.Sheets), "reused", reused,
		"duration_ms", time.Since(start).Milliseconds())
	return nil
}

// writeBacks writes each deck back as a PNG for BackURL, unless it is already there.
func (s *runner) writeBacks(folder results.Folder, backs []generate.File) error {
	for _, back := range backs {
		if s.stop.Load() {
			return errStopped
		}
		_, err := folder.Reuse(back.Path, func(tmp string) error {
			body, err := sheetback.PNG(back.Body)
			if err != nil {
				slog.Warn("deck back does not decode", "deck", back.DeckName, "err", err)
				return generate.UnreadableImage(back.DeckName)
			}
			return fs.CreateAndProcess(tmp, body, fs.BinToWriter)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// writeSheets draws each sheet that is not already there and reports progress.
// Page N is painted, encoded, and written in the background while page N+1 decodes:
// decode uses every core, paint and encode only one. At most one page waits in memory.
// It returns how many sheets were reused, and adds the drawing times to drawn.
func (s *runner) writeSheets(folder results.Folder, sheets []generate.Sheet, drawn *write.Timings) (int, error) {
	reused, done := 0, 0
	total := len(sheets)
	renderprogress.Sheets(0, total)
	// pending carries the result of the page being written in the background; nil when none.
	var pending chan error
	// wait ends the background write, if any, and counts its page.
	wait := func() error {
		if pending == nil {
			return nil
		}
		err := <-pending
		pending = nil
		if err != nil {
			return err
		}
		done++
		renderprogress.Sheets(done, total)
		return nil
	}
	for _, sheet := range sheets {
		if s.stop.Load() {
			// The page being written finishes; no other starts.
			if err := wait(); err != nil {
				return reused, err
			}
			return reused, errStopped
		}
		if folder.Has(sheet.Path) {
			reused++
			done++
			slog.Debug("render sheet reused", "deck", sheet.DeckName, "file", filepath.Base(sheet.Path))
			renderprogress.Sheets(done, total)
			continue
		}
		start := time.Now()
		cells, t, err := write.Decode(sheet.Faces, sheet.Back, sheet.CellW, sheet.CellH, sheet.Shadow)
		// The previous page ends first, so errors and progress keep page order.
		if werr := wait(); werr != nil {
			return reused, werr
		}
		if errors.Is(err, write.ErrUndecodable) {
			// The sheet knows its deck, not the card; the decoder's detail goes to the log.
			slog.Warn("sheet image does not decode", "deck", sheet.DeckName, "err", err)
			return reused, generate.UnreadableImage(sheet.DeckName)
		}
		if err != nil {
			return reused, err
		}
		result := make(chan error, 1)
		pending = result
		go func() {
			result <- writeSheet(folder, sheet, cells, t, start, drawn)
		}()
	}
	return reused, wait()
}

// writeSheet paints, encodes, and writes one decoded page, then logs its times.
// It runs on its own goroutine, outside safeRun, so a panic becomes its error.
// t holds the page's decode times; start is when its decode began.
func writeSheet(folder results.Folder, sheet generate.Sheet, cells *write.Cells, t write.Timings, start time.Time, drawn *write.Timings) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	err = folder.Write(sheet.Path, func(tmp string) error {
		w, err := cells.Write(tmp)
		t.Paint, t.Encode, t.Write = w.Paint, w.Encode, w.Write
		return err
	})
	slog.Debug("render sheet", "deck", sheet.DeckName, "file", filepath.Base(sheet.Path),
		"faces", len(sheet.Faces), "total_ms", time.Since(start).Milliseconds(),
		"decode_resize_ms", t.Jobs.Milliseconds(),
		"decode_sum_ms", t.Decode.Milliseconds(), "resize_sum_ms", t.Resize.Milliseconds(),
		"paint_ms", t.Paint.Milliseconds(), "encode_ms", t.Encode.Milliseconds(),
		"write_ms", t.Write.Milliseconds())
	// Only one page is written at a time, and the caller reads drawn after the last.
	*drawn = addTimings(*drawn, t)
	return err
}

// stepTimes is how long each step of one render took.
type stepTimes struct {
	prepare, backs, sheets, files, tts time.Duration
	// drawn sums the timings of the sheets drawn, not reused.
	drawn write.Timings
}

// log writes the "render steps" Debug line.
func (t stepTimes) log(gameID string, start time.Time) {
	slog.Debug("render steps", "game", gameID,
		"total_ms", time.Since(start).Milliseconds(), "prepare_ms", t.prepare.Milliseconds(), "backs_ms", t.backs.Milliseconds(),
		"sheets_ms", t.sheets.Milliseconds(),
		"decode_resize_ms", t.drawn.Jobs.Milliseconds(),
		"decode_sum_ms", t.drawn.Decode.Milliseconds(), "resize_sum_ms", t.drawn.Resize.Milliseconds(),
		"paint_ms", t.drawn.Paint.Milliseconds(), "encode_ms", t.drawn.Encode.Milliseconds(),
		"write_ms", t.drawn.Write.Milliseconds(),
		"json_and_cleanup_ms", t.files.Milliseconds(), "tts_ms", t.tts.Milliseconds())
}

// addTimings sums two sheets' timings.
func addTimings(a, b write.Timings) write.Timings {
	return write.Timings{
		Jobs:   a.Jobs + b.Jobs,
		Decode: a.Decode + b.Decode,
		Resize: a.Resize + b.Resize,
		Paint:  a.Paint + b.Paint,
		Encode: a.Encode + b.Encode,
		Write:  a.Write + b.Write,
	}
}
