package game

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
	"github.com/HardDie/DeckBuilder/internal/entities/style"
	"github.com/HardDie/DeckBuilder/internal/fs"
	repositoriesGame "github.com/HardDie/DeckBuilder/internal/repositories/game"
	"github.com/HardDie/DeckBuilder/internal/utils"
	"github.com/HardDie/DeckBuilder/pkg/progress"
)

type game struct {
	cfg            *config.Config
	repositoryGame repositoriesGame.Game

	// The window imports one game at a time, so one reading is enough.
	importStatus progress.Tracker[ImportStatus]
}

func New(cfg *config.Config, repositoryGame repositoriesGame.Game) Game {
	return &game{
		cfg:            cfg,
		repositoryGame: repositoryGame,
	}
}

// Create makes a game. It stores both style fields, so the game's .info.json shows them.
func (s *game) Create(req CreateRequest) (*entitiesGame.Game, error) {
	gameStyle, err := resolveStyle(req.Style)
	if err != nil {
		return nil, err
	}
	return s.repositoryGame.Create(repositoriesGame.CreateRequest{
		Name:        req.Name,
		Description: req.Description,
		Image:       req.Image,
		ImageFile:   req.ImageFile,
		Style:       gameStyle.Full(),
	})
}
func (s *game) Item(gameID string) (*entitiesGame.Game, error) {
	return s.repositoryGame.GetByID(gameID)
}
func (s *game) List(sortField, search string) ([]*entitiesGame.Game, error) {
	items, err := s.repositoryGame.GetAll()
	if err != nil {
		return make([]*entitiesGame.Game, 0), err
	}

	filteredItems := utils.FilterByName(items, search)

	// Sorting
	utils.Sort(filteredItems, sortField)

	// Return empty array if no elements
	if filteredItems == nil {
		filteredItems = make([]*entitiesGame.Game, 0)
	}

	return filteredItems, nil
}
func (s *game) Update(gameID string, req UpdateRequest) (*entitiesGame.Game, error) {
	gameStyle, err := resolveStyle(req.Style)
	if err != nil {
		return nil, err
	}
	item, err := s.repositoryGame.Update(gameID, repositoriesGame.UpdateRequest{
		Name:        req.Name,
		Description: req.Description,
		Image:       req.Image,
		ImageFile:   req.ImageFile,
		Style:       gameStyle.Full(),
	})
	if err != nil {
		return nil, err
	}
	if item.ID != gameID {
		s.moveResults(gameID, item.ID)
	}
	return item, nil
}

// resolveStyle is the style a game stores: nil is the default.
func resolveStyle(s *style.Style) (style.Style, error) {
	if s == nil {
		return style.Default(), nil
	}
	if !style.ValidCardScale(s.CardScale) {
		return style.Style{}, apperr.ErrBadCardScale
	}
	return *s, nil
}

func (s *game) Delete(gameID string) error {
	if err := s.repositoryGame.DeleteByID(gameID); err != nil {
		return err
	}
	// The game's last render goes with it.
	if err := fs.RemoveFolder(s.results(gameID)); err != nil {
		slog.Warn("remove the game's result folder", "game", gameID, "err", err)
	}
	return nil
}
func (s *game) GetImage(gameID string) ([]byte, string, error) {
	return s.repositoryGame.GetImage(gameID)
}
func (s *game) Duplicate(gameID string, req DuplicateRequest) (*entitiesGame.Game, error) {
	return s.repositoryGame.Duplicate(gameID, repositoriesGame.DuplicateRequest{
		Name: req.Name,
	})
}
func (s *game) Export(gameID string) ([]byte, error) {
	return s.repositoryGame.Export(gameID)
}
func (s *game) Import(path, name string) (*entitiesGame.Game, error) {
	s.setImportStatus(ImportStatus{Active: true})
	defer s.setImportStatus(ImportStatus{})
	start := time.Now()
	f, size, err := openArchive(path)
	if err != nil {
		slog.Warn("game import failed", "path", path, "err", err)
		return nil, err
	}
	defer func() { _ = f.Close() }()
	slog.Info("game import started", "path", path, "name", name, "zip_bytes", size)
	// A SectionReader has ReadAt and Size, so fsentry reads the zip in place:
	// a game archive can be over a gigabyte.
	item, err := s.repositoryGame.Import(io.NewSectionReader(f, 0, size), name, func(p repositoriesGame.ImportProgress) {
		s.setImportStatus(ImportStatus{
			Active:     true,
			Files:      p.Files,
			FilesTotal: p.FilesTotal,
			Bytes:      p.Bytes,
			BytesTotal: p.BytesTotal,
		})
	})
	if err != nil {
		// The window shows the error; fsentry's Debug lines name the step.
		slog.Warn("game import failed", "path", path, "name", name, "err", err, "duration_ms", time.Since(start).Milliseconds())
		return nil, err
	}
	st := s.ImportStatus()
	slog.Info("game import finished", "game", item.ID, "files", st.Files, "bytes", st.Bytes,
		"duration_ms", time.Since(start).Milliseconds())
	return item, nil
}

// openArchive opens the zip the user chose. A path that is not a readable
// file is a bad archive, with a message that says so.
func openArchive(path string) (*os.File, int64, error) {
	if path == "" {
		return nil, 0, apperr.With(apperr.ErrBadArchive, "choose a game archive (.zip) to import")
	}
	f, err := os.Open(path) //nolint:gosec // the user picked this file
	if err != nil {
		return nil, 0, apperr.With(apperr.ErrBadArchive, "the archive cannot be opened")
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, 0, apperr.With(apperr.ErrBadArchive, "the archive is not a file")
	}
	return f, info.Size(), nil
}

func (s *game) ImportStatus() ImportStatus {
	return s.importStatus.Get()
}

func (s *game) setImportStatus(status ImportStatus) {
	s.importStatus.Set(status)
}

// results is the folder of the game's last render.
func (s *game) results(gameID string) string {
	return filepath.Join(s.cfg.Results(), gameID)
}

// moveResults follows a rename, so the next render can reuse its pages.
// It is best effort: the rename itself already succeeded.
func (s *game) moveResults(oldID, newID string) {
	src := s.results(oldID)
	if _, err := os.Stat(src); err != nil {
		return
	}
	dst := s.results(newID)
	if err := fs.RemoveFolder(dst); err != nil {
		slog.Warn("clear the renamed game's result folder", "game", newID, "err", err)
		return
	}
	if err := os.Rename(src, dst); err != nil {
		slog.Warn("move the game's result folder", "from", oldID, "to", newID, "err", err)
	}
}
