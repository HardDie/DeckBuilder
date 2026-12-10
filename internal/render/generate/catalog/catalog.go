// Walk a game into decks of cards, sorted by deck name.
package catalog

import (
	"log/slog"
	"sort"

	"github.com/HardDie/DeckBuilder/internal/entities/style"
	servicesCard "github.com/HardDie/DeckBuilder/internal/services/card"
	servicesCollection "github.com/HardDie/DeckBuilder/internal/services/collection"
	servicesDeck "github.com/HardDie/DeckBuilder/internal/services/deck"
)

// Deck is one deck identity. The same id, name, and image in two collections share one key.
// Style is the game's with the deck's overrides applied (ADR 029). Saves keep copies equal;
// if they still differ, the first copy's style is used.
type Deck struct {
	ID    string
	Name  string
	Image string
	Style style.Style
}

// Card is one catalog card on that deck, copied from the deck's card list.
// It carries everything a render needs, so no step reads a card again:
// each read parses the deck's whole card list.
type Card struct {
	ID           int64
	GameID       string
	CollectionID string
	Count        int
	Name         string
	Description  string
	Variables    map[string]string
	HasImage     bool
}

// Collect reads every collection, deck, and card.
// gameStyle is the game's style; a deck may override it.
// Decks with no cards are left out.
// The returned order is deck name, ascending, stable.
func Collect(
	gameID, sortField string,
	gameStyle style.Style,
	collections servicesCollection.Collection,
	decks servicesDeck.Deck,
	cards servicesCard.Card,
) (map[Deck][]Card, []Deck, error) {
	grouped := make(map[Deck][]Card)
	type identity struct{ id, name, image string }
	keys := make(map[identity]Deck)
	collectionItems, err := collections.List(gameID, sortField, "")
	if err != nil {
		return nil, nil, err
	}
	for _, collectionItem := range collectionItems {
		deckItems, err := decks.List(gameID, collectionItem.ID, sortField, "")
		if err != nil {
			return nil, nil, err
		}
		for _, deckItem := range deckItems {
			deckStyle := gameStyle.Apply(deckItem.Style)
			id := identity{deckItem.ID, deckItem.Name, deckItem.Image}
			deck, seen := keys[id]
			if !seen {
				deck = Deck{ID: deckItem.ID, Name: deckItem.Name, Image: deckItem.Image, Style: deckStyle}
				keys[id] = deck
			} else if deck.Style != deckStyle {
				slog.Warn("deck copies differ in style; the first copy's is used",
					"game", gameID, "collection", collectionItem.ID, "deck", deckItem.ID)
			}
			cardItems, err := cards.List(gameID, collectionItem.ID, deckItem.ID, sortField, "")
			if err != nil {
				return nil, nil, err
			}
			for _, cardItem := range cardItems {
				grouped[deck] = append(grouped[deck], Card{
					ID:           cardItem.ID,
					GameID:       gameID,
					CollectionID: collectionItem.ID,
					Count:        cardItem.Count,
					Name:         cardItem.Name,
					Description:  cardItem.Description,
					Variables:    cardItem.Variables,
					HasImage:     cardItem.HasImage,
				})
			}
		}
	}

	order := make([]Deck, 0, len(grouped))
	for deck := range grouped {
		order = append(order, deck)
	}
	sort.SliceStable(order, func(i, j int) bool {
		return order[i].Name < order[j].Name
	})
	return grouped, order, nil
}
