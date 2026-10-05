package game

import (
	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
)

type Game interface {
	Create(req CreateRequest) (*entitiesGame.Game, error)
	Item(gameID string) (*entitiesGame.Game, error)
	List(sortField, search string) ([]*entitiesGame.Game, error)
	Update(gameID string, req UpdateRequest) (*entitiesGame.Game, error)
	Delete(gameID string) error
	GetImage(gameID string) ([]byte, string, error)
	Duplicate(gameID string, req DuplicateRequest) (*entitiesGame.Game, error)
	Export(gameID string) ([]byte, error)
	// Import creates a game from the zip at path, read from disk in place.
	// name is optional.
	Import(path, name string) (*entitiesGame.Game, error)
	// ImportStatus is the import running now, for the window to poll.
	ImportStatus() ImportStatus
}

// ImportStatus is one reading of an import. Active is false when none runs.
// FilesTotal is 0 until the archive is checked and its files start.
type ImportStatus struct {
	Active     bool
	Files      int
	FilesTotal int
	Bytes      int64
	BytesTotal int64
}

type CreateRequest struct {
	Name        string
	Description string
	Image       string
	ImageFile   []byte
}

type UpdateRequest struct {
	Name        string
	Description string
	Image       string
	ImageFile   []byte
}

type DuplicateRequest struct {
	Name string
}
