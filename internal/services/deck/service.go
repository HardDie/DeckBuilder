package deck

import (
	"log/slog"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesDeck "github.com/HardDie/DeckBuilder/internal/entities/deck"
	repositoriesDeck "github.com/HardDie/DeckBuilder/internal/repositories/deck"
	"github.com/HardDie/DeckBuilder/internal/utils"
)

type deck struct {
	cfg            *config.Config
	repositoryDeck repositoriesDeck.Deck
}

func New(cfg *config.Config, repositoryDeck repositoriesDeck.Deck) Deck {
	return &deck{
		cfg:            cfg,
		repositoryDeck: repositoryDeck,
	}
}

func (s *deck) Create(gameID, collectionID string, req CreateRequest) (*entitiesDeck.Deck, error) {
	if !req.Style.Valid() {
		return nil, apperr.ErrBadCardScale
	}
	item, err := s.repositoryDeck.Create(gameID, collectionID, repositoriesDeck.CreateRequest{
		Name:        req.Name,
		Description: req.Description,
		Image:       req.Image,
		ImageFile:   req.ImageFile,
		Style:       req.Style,
	})
	if err != nil {
		return nil, err
	}
	s.syncStyle(item)
	return item, nil
}
func (s *deck) Item(gameID, collectionID, deckID string) (*entitiesDeck.Deck, error) {
	return s.repositoryDeck.GetByID(gameID, collectionID, deckID)
}
func (s *deck) List(gameID, collectionID, sortField, search string) ([]*entitiesDeck.Deck, error) {
	items, err := s.repositoryDeck.GetAll(gameID, collectionID)
	if err != nil {
		return make([]*entitiesDeck.Deck, 0), err
	}

	filteredItems := utils.FilterByName(items, search)

	// Sorting
	utils.Sort(filteredItems, sortField)

	// Return empty array if no elements
	if filteredItems == nil {
		filteredItems = make([]*entitiesDeck.Deck, 0)
	}

	return filteredItems, nil
}
func (s *deck) Update(gameID, collectionID, deckID string, req UpdateRequest) (*entitiesDeck.Deck, error) {
	if !req.Style.Valid() {
		return nil, apperr.ErrBadCardScale
	}
	item, err := s.repositoryDeck.Update(gameID, collectionID, deckID, repositoriesDeck.UpdateRequest{
		Name:        req.Name,
		Description: req.Description,
		Image:       req.Image,
		ImageFile:   req.ImageFile,
		Style:       req.Style,
	})
	if err != nil {
		return nil, err
	}
	s.syncStyle(item)
	return item, nil
}

// syncStyle gives every copy of item in the game item's style overrides (ADR 029).
// A copy is a deck in another collection with the same id, name, and image link:
// render merges copies into one TTS deck, so they must agree.
// The save already succeeded, so a failure here is logged, not returned;
// render then takes the first copy's style.
func (s *deck) syncStyle(item *entitiesDeck.Deck) {
	all, err := s.repositoryDeck.GetEveryDeckInGame(item.GameID)
	if err != nil {
		slog.Warn("sync deck style: list decks", "game", item.GameID, "err", err)
		return
	}
	for _, d := range all {
		if d.CollectionID == item.CollectionID || !SameDeck(d, item) || d.Style.Equal(item.Style) {
			continue
		}
		if err := s.repositoryDeck.SetStyle(d.GameID, d.CollectionID, d.ID, item.Style); err != nil {
			slog.Warn("sync deck style", "game", d.GameID, "collection", d.CollectionID, "deck", d.ID, "err", err)
		}
	}
}

// SameDeck tells whether a and b are copies of one deck: render merges them.
func SameDeck(a, b *entitiesDeck.Deck) bool {
	return a.ID == b.ID && a.Name == b.Name && a.Image == b.Image
}
func (s *deck) Delete(gameID, collectionID, deckID string) error {
	return s.repositoryDeck.DeleteByID(gameID, collectionID, deckID)
}
func (s *deck) GetImage(gameID, collectionID, deckID string) ([]byte, string, error) {
	return s.repositoryDeck.GetImage(gameID, collectionID, deckID)
}
func (s *deck) ListAllUnique(gameID string) ([]*entitiesDeck.Deck, error) {
	items, err := s.repositoryDeck.GetAllDecksInGame(gameID)
	if err != nil {
		return make([]*entitiesDeck.Deck, 0), err
	}
	utils.Sort(items, "name")
	return items, nil
}
