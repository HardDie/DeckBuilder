//go:build measure

// Speed of render, export, and import on a real game: make measure GAME=<game folder>.
// The game is copied into a temp data folder first; the original is only read.
package compose_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HardDie/fsentry"

	"github.com/HardDie/DeckBuilder/internal/config"
	"github.com/HardDie/DeckBuilder/internal/render/compose"
	"github.com/HardDie/DeckBuilder/internal/render/progress"
	repositoriesCard "github.com/HardDie/DeckBuilder/internal/repositories/card"
	repositoriesCollection "github.com/HardDie/DeckBuilder/internal/repositories/collection"
	repositoriesCore "github.com/HardDie/DeckBuilder/internal/repositories/core"
	repositoriesDeck "github.com/HardDie/DeckBuilder/internal/repositories/deck"
	repositoriesGame "github.com/HardDie/DeckBuilder/internal/repositories/game"
	repositoriesGameImages "github.com/HardDie/DeckBuilder/internal/repositories/gameimages"
	servicesCard "github.com/HardDie/DeckBuilder/internal/services/card"
	servicesCollection "github.com/HardDie/DeckBuilder/internal/services/collection"
	servicesDeck "github.com/HardDie/DeckBuilder/internal/services/deck"
	servicesGame "github.com/HardDie/DeckBuilder/internal/services/game"
	servicesMigration "github.com/HardDie/DeckBuilder/internal/services/migration"
	servicesTTS "github.com/HardDie/DeckBuilder/internal/services/tts"
)

func TestMeasure(t *testing.T) {
	src := os.Getenv("MEASURE_GAME")
	if src == "" {
		t.Skip("set MEASURE_GAME to a game folder")
	}
	gameID := filepath.Base(filepath.Clean(src))

	// Debug lines carry each render step's time.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})))

	data := t.TempDir()
	cfg := config.Get("measure")
	cfg.SetDataPath(data)
	db := fsentry.New(cfg.Data, fsentry.WithPretty())
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	if err := repositoriesCore.New(db).Init(); err != nil {
		t.Fatal(err)
	}
	// After the catalog exists, so the games folder has its own info file.
	start := time.Now()
	if err := os.CopyFS(filepath.Join(cfg.Games(), gameID), os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	t.Logf("copy game: %v", time.Since(start).Round(time.Millisecond))
	repoGame := repositoriesGame.New(db)
	games := servicesGame.New(cfg, repoGame)
	gen := compose.New(cfg, games,
		servicesCollection.New(cfg, repositoriesCollection.New(db)),
		servicesDeck.New(cfg, repositoriesDeck.New(db)),
		servicesCard.New(cfg, repositoriesCard.New(cfg, db)),
		servicesMigration.New(cfg, repoGame, repositoriesGameImages.New(cfg, db)),
		servicesTTS.New())

	render := func(name string) {
		t.Helper()
		progress.Reset()
		start := time.Now()
		if err := gen.GenerateGame(gameID, compose.GenerateGameRequest{SortOrder: "name"}); err != nil {
			t.Fatal(err)
		}
		for {
			switch progress.Get().Status {
			case progress.Done:
				t.Logf("%s: %v", name, time.Since(start).Round(time.Millisecond))
				return
			case progress.Error, progress.Stopped:
				t.Fatalf("%s failed", name)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	render("render, every sheet drawn")
	render("render, every sheet reused")

	start = time.Now()
	zip, err := games.Export(gameID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("export: %v, %d MB", time.Since(start).Round(time.Millisecond), len(zip)>>20)
	zipPath := filepath.Join(t.TempDir(), "game.zip")
	if err := os.WriteFile(zipPath, zip, 0o600); err != nil {
		t.Fatal(err)
	}
	zip = nil

	start = time.Now()
	if _, err := games.Import(zipPath, "imported"); err != nil {
		t.Fatal(err)
	}
	t.Logf("import: %v", time.Since(start).Round(time.Millisecond))
}
