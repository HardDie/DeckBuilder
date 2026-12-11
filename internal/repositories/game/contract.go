package game

import (
	"io"

	"github.com/HardDie/DeckBuilder/internal/entities/style"

	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
)

type Game interface {
	Create(req CreateRequest) (*entitiesGame.Game, error)
	GetByID(gameID string) (*entitiesGame.Game, error)
	GetAll() ([]*entitiesGame.Game, error)
	Update(gameID string, req UpdateRequest) (*entitiesGame.Game, error)
	DeleteByID(gameID string) error
	GetImage(gameID string) ([]byte, string, error)
	Duplicate(gameID string, req DuplicateRequest) (*entitiesGame.Game, error)
	Export(gameID string) ([]byte, error)
	// Import creates a game from a zip. A reader with ReadAt and Size (an
	// io.SectionReader over a file) is read in place, not loaded into memory.
	// progress, when not nil, follows the files being written; it must not call
	// this repository.
	Import(r io.Reader, name string, progress func(ImportProgress)) (*entitiesGame.Game, error)
	// SetImageFormat stores the game's image format marker (ADR 027); "" removes it.
	SetImageFormat(gameID, format string) (*entitiesGame.Game, error)
}

type CreateRequest struct {
	Name        string
	Description string
	Image       string
	ImageFile   []byte
	Style       style.Override
}

type UpdateRequest struct {
	Name        string
	Description string
	Image       string
	ImageFile   []byte
	Style       style.Override
}

// ImportProgress is how much of an archive is written: files and their bytes.
type ImportProgress struct {
	Files      int
	FilesTotal int
	Bytes      int64
	BytesTotal int64
}

type DuplicateRequest struct {
	Name string
}
