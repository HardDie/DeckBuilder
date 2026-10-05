package deck

import (
	entitiesDeck "github.com/HardDie/DeckBuilder/internal/entities/deck"
	"github.com/HardDie/DeckBuilder/internal/entities/style"
)

type Deck interface {
	Create(gameID, collectionID string, req CreateRequest) (*entitiesDeck.Deck, error)
	GetByID(gameID, collectionID, deckID string) (*entitiesDeck.Deck, error)
	GetAll(gameID, collectionID string) ([]*entitiesDeck.Deck, error)
	Update(gameID, collectionID, deckID string, req UpdateRequest) (*entitiesDeck.Deck, error)
	DeleteByID(gameID, collectionID, deckID string) error
	GetImage(gameID, collectionID, deckID string) ([]byte, string, error)
	GetAllDecksInGame(gameID string) ([]*entitiesDeck.Deck, error)
	// GetEveryDeckInGame lists the decks of every collection, copies included.
	GetEveryDeckInGame(gameID string) ([]*entitiesDeck.Deck, error)
	// SetStyle stores the style overrides; a nil field follows the game (ADR 029).
	SetStyle(gameID, collectionID, deckID string, o style.Override) error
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
