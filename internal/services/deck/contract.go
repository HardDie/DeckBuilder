package deck

import (
	entitiesDeck "github.com/HardDie/DeckBuilder/internal/entities/deck"
	"github.com/HardDie/DeckBuilder/internal/entities/style"
)

type Deck interface {
	Create(gameID, collectionID string, req CreateRequest) (*entitiesDeck.Deck, error)
	Item(gameID, collectionID, deckID string) (*entitiesDeck.Deck, error)
	List(gameID, collectionID, sortField, search string) ([]*entitiesDeck.Deck, error)
	Update(gameID, collectionID, deckID string, req UpdateRequest) (*entitiesDeck.Deck, error)
	Delete(gameID, collectionID, deckID string) error
	GetImage(gameID, collectionID, deckID string) ([]byte, string, error)
	ListAllUnique(gameID string) ([]*entitiesDeck.Deck, error)
}

type CreateRequest struct {
	Name        string
	Description string
	Image       string
	ImageFile   []byte
	// Style overrides the game's; a nil field follows the game. A card scale outside 0.1–10 is ErrBadCardScale.
	// The save gives every copy of the deck in the game the same overrides (ADR 029).
	Style style.Override
}

type UpdateRequest struct {
	Name        string
	Description string
	Image       string
	ImageFile   []byte
	// Style overrides the game's; a nil field follows the game. A card scale outside 0.1–10 is ErrBadCardScale.
	// The save gives every copy of the deck in the game the same overrides (ADR 029).
	Style style.Override
}
