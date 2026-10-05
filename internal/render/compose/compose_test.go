package compose_test

import (
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesSettings "github.com/HardDie/DeckBuilder/internal/entities/settings"
	"github.com/HardDie/DeckBuilder/internal/images/webp"
	"github.com/HardDie/DeckBuilder/internal/render/compose"
	"github.com/HardDie/DeckBuilder/internal/render/generate/fake"
	"github.com/HardDie/DeckBuilder/internal/render/progress"
	servicesMigration "github.com/HardDie/DeckBuilder/internal/services/migration"
)

func TestGenerateUnknownGame(t *testing.T) {
	progress.Reset()
	dir := t.TempDir()
	cfg := config.Get("test")
	cfg.SetDataPath(dir)
	w := &fake.World{GameID: "raid", GameName: "Raid"}
	err := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w}, fake.Systems{World: w}, fake.Migrations{World: w}, fake.Speech{World: w}).
		GenerateGame("missing", compose.GenerateGameRequest{})
	if err == nil {
		t.Fatal("expected missing game")
	}
	if progress.Get().Status != progress.Empty {
		t.Fatalf("status %s", progress.Get().Status)
	}
	if _, err := os.Stat(cfg.Results()); !os.IsNotExist(err) {
		t.Fatal("results folder was created")
	}
}

// Files that older versions wrote straight into result/ are removed;
// the render lands in result/<gameID>/.
func TestGenerateWritesGameFolder(t *testing.T) {
	progress.Reset()
	dir := t.TempDir()
	cfg := config.Get("test")
	cfg.SetDataPath(dir)
	if err := os.MkdirAll(cfg.Results(), 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(cfg.Results(), "old.jpg")
	if err := os.WriteFile(legacy, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(cfg.Results(), "other", "sheet.jpg")
	if err := os.MkdirAll(filepath.Dir(other), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("other game"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := raidWorld()
	err := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w}, fake.Systems{World: w}, fake.Migrations{World: w}, fake.Speech{World: w}).
		GenerateGame("raid", compose.GenerateGameRequest{SortOrder: "name", Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	waitDone(t)
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatal("old file in result/ stayed")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("another game's folder was touched:", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.Results(), "raid", "raid.json")); err != nil {
		t.Fatal(err)
	}
	if len(w.TTS()) != 1 {
		t.Fatalf("tts calls %d", len(w.TTS()))
	}
}

func TestReportOneSheet(t *testing.T) {
	runReport(t, raidWorld())
	got := progress.Get()
	if got.Done != 1 || got.Total != 1 || got.Percent != 100 || got.Status != progress.Done {
		t.Fatalf("one sheet %+v", got)
	}
}

func TestReportManySheets(t *testing.T) {
	w := raidWorld()
	deck := w.Collections[0].Decks[0]
	w.Collections[0].Decks = append(w.Collections[0].Decks, &fake.Deck{
		ID: "crew", Name: "Crew", Back: deck.Back,
		Cards: []*fake.Card{{ID: 2, Name: "Ada", Count: 1, Face: deck.Cards[0].Face}},
	})
	runReport(t, w)
	got := progress.Get()
	if got.Done != 2 || got.Total != 2 || got.Percent != 100 || got.Status != progress.Done {
		t.Fatalf("many sheets %+v", got)
	}
}

func runReport(t *testing.T, w *fake.World) {
	t.Helper()
	progress.Reset()
	dir := t.TempDir()
	cfg := config.Get("test")
	cfg.SetDataPath(dir)
	err := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w}, fake.Systems{World: w}, fake.Migrations{World: w}, fake.Speech{World: w}).
		GenerateGame("raid", compose.GenerateGameRequest{SortOrder: "name", Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	waitDone(t)
}

// gateTTS holds a run at its last step until release is closed.
type gateTTS struct {
	fake.Speech
	release chan struct{}
}

func (g gateTTS) SendToTTS(data any) {
	<-g.release
	g.Speech.SendToTTS(data)
}

func TestGenerateRejectsOverlap(t *testing.T) {
	progress.Reset()
	dir := t.TempDir()
	cfg := config.Get("test")
	cfg.SetDataPath(dir)
	w := raidWorld()
	gate := gateTTS{Speech: fake.Speech{World: w}, release: make(chan struct{})}
	gen := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w}, fake.Systems{World: w}, fake.Migrations{World: w}, gate)
	req := compose.GenerateGameRequest{SortOrder: "name", Scale: 1}

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal(err)
	}
	// The JSON is written right before SendToTTS, so run 1 now waits on the gate.
	jsonPath := filepath.Join(cfg.Results(), "raid", "raid.json")
	waitFile(t, jsonPath)

	err := gen.GenerateGame("raid", req)
	if !errors.Is(err, apperr.ErrRenderInProgress) {
		t.Fatalf("second generate: %v", err)
	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatal("second generate touched result/:", err)
	}

	close(gate.release)
	waitDone(t)

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal("generate after the run finished:", err)
	}
	waitDone(t)
}

// gateCards holds a run in Prepare, at its first card image, until release is closed.
type gateCards struct {
	fake.Cards
	entered chan struct{}
	once    *sync.Once
	release chan struct{}
}

func (g gateCards) GetImage(gameID, collectionID, deckID string, cardID int64) ([]byte, string, error) {
	g.once.Do(func() { close(g.entered) })
	<-g.release
	return g.Cards.GetImage(gameID, collectionID, deckID, cardID)
}

// A stopped render draws no more sheets, writes no JSON, and keeps the files
// of the last render; the next render runs as usual.
func TestGenerateStop(t *testing.T) {
	progress.Reset()
	cfg, dir := newCfg(t)
	w := raidWorld()
	gate := gateCards{Cards: fake.Cards{World: w}, entered: make(chan struct{}), once: &sync.Once{}, release: make(chan struct{})}
	gen := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, gate, fake.Systems{World: w}, fake.Migrations{World: w}, fake.Speech{World: w})
	req := compose.GenerateGameRequest{SortOrder: "name", Scale: 1}

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal(err)
	}
	<-gate.entered
	gen.Stop()
	close(gate.release)
	if status := waitFinished(t); status != progress.Stopped {
		t.Fatalf("status %s, want stopped", status)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("stopped before the first sheet, yet %s was written", e.Name())
	}

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal("generate after a stop:", err)
	}
	waitDone(t)
	if _, err := os.Stat(filepath.Join(dir, "raid.json")); err != nil {
		t.Fatal("the render after a stop wrote no JSON:", err)
	}

	// Stop with no render running does nothing.
	gen.Stop()
	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal(err)
	}
	waitDone(t)
}

// panicTTS panics once at the last step of a run, then behaves like fake.Speech.
type panicTTS struct {
	fake.Speech
	armed *atomic.Bool
}

func (p panicTTS) SendToTTS(data any) {
	if p.armed.Swap(false) {
		panic("boom")
	}
	p.Speech.SendToTTS(data)
}

func TestGenerateRecoversPanic(t *testing.T) {
	progress.Reset()
	dir := t.TempDir()
	cfg := config.Get("test")
	cfg.SetDataPath(dir)
	w := raidWorld()
	tts := panicTTS{Speech: fake.Speech{World: w}, armed: &atomic.Bool{}}
	tts.armed.Store(true)
	gen := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w}, fake.Systems{World: w}, fake.Migrations{World: w}, tts)
	req := compose.GenerateGameRequest{SortOrder: "name", Scale: 1}

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal(err)
	}
	if status := waitFinished(t); status != progress.Error {
		t.Fatalf("status %s, want error", status)
	}

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal("generate after a panic:", err)
	}
	waitDone(t)
}

func TestGenerateReleasesAfterError(t *testing.T) {
	progress.Reset()
	dir := t.TempDir()
	cfg := config.Get("test")
	cfg.SetDataPath(dir)
	w := raidWorld()
	face := w.Collections[0].Decks[0].Cards[0].Face
	gen := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w}, fake.Systems{World: w}, fake.Migrations{World: w}, fake.Speech{World: w})
	req := compose.GenerateGameRequest{SortOrder: "name", Scale: 1}

	// Fails before the goroutine starts.
	if err := gen.GenerateGame("missing", req); err == nil {
		t.Fatal("expected missing game")
	}

	// Fails inside the goroutine: the face is not an image.
	w.Collections[0].Decks[0].Cards[0].Face = []byte("not an image")
	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal(err)
	}
	if status := waitFinished(t); status != progress.Error {
		t.Fatalf("status %s, want error", status)
	}

	w.Collections[0].Decks[0].Cards[0].Face = face
	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal("generate after a failed run:", err)
	}
	waitDone(t)
}

func waitFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for", path)
}

func raidWorld() *fake.World {
	face := solidWebP(8, 12, color.RGBA{R: 180, A: 255})
	back := solidWebP(8, 12, color.RGBA{B: 180, A: 255})
	cfg := entitiesSettings.Default()
	return &fake.World{
		GameID:   "raid",
		GameName: "Raid",
		Settings: cfg,
		Collections: []*fake.Coll{{
			ID: "base",
			Decks: []*fake.Deck{{
				ID: "bandits", Name: "Bandits", Back: back,
				Cards: []*fake.Card{{ID: 1, Name: "Lookout", Count: 1, Face: face}},
			}},
		}},
	}
}

// solidWebP is a one-color image, stored as the app stores images (WebP, ADR 027).
// Lossless, so it decodes to exactly c.
func solidWebP(w, h int, c color.RGBA) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, c.A})
		}
	}
	data, err := webp.EncodeLossless(img)
	if err != nil {
		panic(err)
	}
	return data
}

func waitDone(t *testing.T) {
	t.Helper()
	if waitFinished(t) == progress.Error {
		t.Fatal("generate failed")
	}
}

// waitFinished waits for done, error, or stopped and returns which one.
func waitFinished(t *testing.T) string {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		switch status := progress.Get().Status; status {
		case progress.Done, progress.Error, progress.Stopped:
			return status
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for generate")
	return ""
}

// A game whose images are not WebP yet does not render; the message names them.
func TestGenerateNeedsWebP(t *testing.T) {
	w := twoDecks()
	w.NotWebP = []servicesMigration.NotConverted{
		{Collection: "base", Deck: "crew", CardID: 2, Place: "base/crew/cards/2"},
		{Collection: "base", Deck: "bandits", Place: "base/bandits/image"},
		{Place: "image"},
		{Collection: "base", Place: "base/image"},
		{Collection: "base", Deck: "crew", CardID: 99, Place: "base/crew/cards/99"},
		{Collection: "base", Deck: "crew", CardID: 3, Place: "base/crew/cards/3"},
		{Collection: "base", Deck: "crew", CardID: 4, Place: "base/crew/cards/4"},
	}
	cfg := config.Get("")
	cfg.SetDataPath(t.TempDir())
	progress.Reset()
	err := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w}, fake.Systems{World: w}, fake.Migrations{World: w}, fake.Speech{World: w}).
		GenerateGame("raid", compose.GenerateGameRequest{SortOrder: "name", Scale: 1})
	if !errors.Is(err, apperr.ErrImagesNotConverted) {
		t.Fatalf("got %v, want ErrImagesNotConverted", err)
	}
	want := `Render needs every image converted to WebP. Not converted: card "Ada" in deck "Crew"; ` +
		`back of deck "Bandits"; the game image; image of collection "base"; card "99" in deck "Crew"; ` +
		`and 2 more. Convert them first (the Render button offers it), or replace those images.`
	if got := apperr.Message(err); got != want {
		t.Fatalf("message\n got %s\nwant %s", got, want)
	}
	if st := progress.Get(); st.Status != progress.Empty {
		t.Fatalf("a render started: %+v", st)
	}
}

// ClearResults removes every render, refuses while one runs, and a cleared
// game renders again from scratch.
func TestClearResults(t *testing.T) {
	progress.Reset()
	cfg, dir := newCfg(t)
	w := raidWorld()
	gate := gateCards{Cards: fake.Cards{World: w}, entered: make(chan struct{}), once: &sync.Once{}, release: make(chan struct{})}
	gen := compose.New(cfg, fake.Games{World: w}, fake.Collections{World: w}, fake.Decks{World: w}, gate, fake.Systems{World: w}, fake.Migrations{World: w}, fake.Speech{World: w})
	req := compose.GenerateGameRequest{SortOrder: "name", Scale: 1}

	// Nothing rendered yet: nothing to free.
	if size, err := gen.ClearResults(); err != nil || size != 0 {
		t.Fatalf("empty clear: %d, %v", size, err)
	}

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal(err)
	}
	<-gate.entered
	if _, err := gen.ClearResults(); !errors.Is(err, apperr.ErrRenderInProgress) {
		t.Fatalf("clear during a render: %v, want ErrRenderInProgress", err)
	}
	close(gate.release)
	waitDone(t)

	size, err := gen.ClearResults()
	if err != nil {
		t.Fatal(err)
	}
	if size <= 0 {
		t.Fatalf("freed %d bytes, want more than 0", size)
	}
	if _, err := os.Stat(cfg.Results()); !os.IsNotExist(err) {
		t.Fatal("result folder still exists:", err)
	}

	if err := gen.GenerateGame("raid", req); err != nil {
		t.Fatal("generate after a clear:", err)
	}
	waitDone(t)
	if _, err := os.Stat(filepath.Join(dir, "raid.json")); err != nil {
		t.Fatal("the render after a clear wrote no JSON:", err)
	}
}
