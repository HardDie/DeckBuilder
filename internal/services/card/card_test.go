package card

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/HardDie/fsentry"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesCard "github.com/HardDie/DeckBuilder/internal/entities/card"
	"github.com/HardDie/DeckBuilder/internal/images"
	repositoriesCard "github.com/HardDie/DeckBuilder/internal/repositories/card"
	repositoriesCollection "github.com/HardDie/DeckBuilder/internal/repositories/collection"
	repositoriesCore "github.com/HardDie/DeckBuilder/internal/repositories/core"
	repositoriesDeck "github.com/HardDie/DeckBuilder/internal/repositories/deck"
	repositoriesGame "github.com/HardDie/DeckBuilder/internal/repositories/game"
	servicesCollection "github.com/HardDie/DeckBuilder/internal/services/collection"
	servicesDeck "github.com/HardDie/DeckBuilder/internal/services/deck"
	servicesGame "github.com/HardDie/DeckBuilder/internal/services/game"
)

type cardTest struct {
	gameID, collectionID, deckID string
	cfg                          *config.Config
	core                         repositoriesCore.Core

	serviceGame       servicesGame.Game
	serviceCollection servicesCollection.Collection
	serviceDeck       servicesDeck.Deck
	serviceCard       Card
}

func newCardTest(t testing.TB) *cardTest {
	dir, err := os.MkdirTemp("", "card_test")
	if err != nil {
		t.Fatal("error creating temp dir", err)
	}
	t.Cleanup(func() {
		os.RemoveAll(dir)
	})

	cfg := config.Get("")
	cfg.SetDataPath(dir)

	db := fsentry.New(cfg.Games(), fsentry.WithPretty(), fsentry.WithNoLockFile())
	if err := db.Init(); err != nil {
		t.Fatal("error init db", err)
	}

	core := repositoriesCore.New(db)

	repositoryGame := repositoriesGame.New(db)
	repositoryCollection := repositoriesCollection.New(db)
	repositoryDeck := repositoriesDeck.New(db)
	repositoryCard := repositoriesCard.New(cfg, db)

	return &cardTest{
		gameID:       "test_card__game",
		collectionID: "test_card__collection",
		deckID:       "test_card__deck",
		cfg:          cfg,
		core:         core,

		serviceGame:       servicesGame.New(cfg, repositoryGame),
		serviceCollection: servicesCollection.New(cfg, repositoryCollection),
		serviceDeck:       servicesDeck.New(cfg, repositoryDeck),
		serviceCard:       New(cfg, repositoryCard),
	}
}

func (tt *cardTest) testCreate(t *testing.T) {
	cardName := "create_one"
	desc := "best card ever"
	count := 2

	// Create card
	card, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_create", CreateRequest{
		Name:        cardName,
		Description: desc,
		Count:       count,
	})
	if err != nil {
		t.Fatal(err)
	}
	if card.Name != cardName {
		t.Fatal("Bad name [got]", card.Name, "[want]", cardName)
	}
	if card.Description != desc {
		t.Fatal("Bad description [got]", card.Description, "[want]", desc)
	}
	if card.Count != count {
		t.Fatal("Bad count [got]", card.Count, "[want]", count)
	}

	// Delete card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_create", card.ID)
	if err != nil {
		t.Fatal(err)
	}
}
func (tt *cardTest) testDelete(t *testing.T) {
	cardName := "delete_one"

	// Try to remove non-existing card
	err := tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_delete", 1)
	if err == nil {
		t.Fatal("Error, card not exist")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}

	// Create card
	card, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_delete", CreateRequest{
		Name: cardName,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Delete card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_delete", card.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Try to delete card twice
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_delete", card.ID)
	if err == nil {
		t.Fatal("Error, card not exist")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}
}
func (tt *cardTest) testUpdate(t *testing.T) {
	cardName := []string{"update_one", "update_two"}
	desc := []string{"first description", "second description"}
	count := []int{5, 12}

	// Try to update non-existing card
	_, err := tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_update", 1, UpdateRequest{})
	if err == nil {
		t.Fatal("Error, card not exist")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}

	// Create card
	card1, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_update", CreateRequest{
		Name:        cardName[0],
		Description: desc[0],
		Count:       count[0],
	})
	if err != nil {
		t.Fatal(err)
	}
	if card1.Name != cardName[0] {
		t.Fatal("Bad name [got]", card1.Name, "[want]", cardName[0])
	}
	if card1.Description != desc[0] {
		t.Fatal("Bad description [got]", card1.Description, "[want]", desc[0])
	}
	if card1.Count != count[0] {
		t.Fatal("Bad count [got]", card1.Count, "[want]", count[0])
	}

	// Update card
	card2, err := tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_update", card1.ID, UpdateRequest{
		Name:        cardName[1],
		Description: desc[1],
		Count:       count[1],
	})
	if err != nil {
		t.Fatal(err)
	}
	if card2.Name != cardName[1] {
		t.Fatal("Bad name [got]", card2.Name, "[want]", cardName[1])
	}
	if card2.Description != desc[1] {
		t.Fatal("Bad description [got]", card2.Description, "[want]", desc[1])
	}
	if card2.Count != count[1] {
		t.Fatal("Bad count [got]", card2.Count, "[want]", count[1])
	}

	// Delete card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_update", card2.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Try to update non-existing card
	_, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_update", card2.ID, UpdateRequest{})
	if err == nil {
		t.Fatal("Error, card not exist")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}
}
func (tt *cardTest) testList(t *testing.T) {
	cardName := []string{"B card", "A card"}

	// Empty list
	items, err := tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID+"_list", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatal("List should be empty")
	}

	// Create first card
	card1, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_list", CreateRequest{
		Name: cardName[0],
	})
	if err != nil {
		t.Fatal(err)
	}

	// One card
	items, err = tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID+"_list", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatal("List should be with 1 element")
	}

	// Create second card
	card2, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_list", CreateRequest{
		Name: cardName[1],
	})
	if err != nil {
		t.Fatal(err)
	}

	// Sort by name
	items, err = tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID+"_list", "name", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatal("List should with 2 value")
	}
	if items[0].Name != cardName[1] {
		t.Fatal("Bad name order: [got]", items[0].Name, "[want]", cardName[1])
	}
	if items[1].Name != cardName[0] {
		t.Fatal("Bad name order: [got]", items[1].Name, "[want]", cardName[0])
	}

	// Sort by name_desc
	items, err = tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID+"_list", "name_desc", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatal("List should with 2 value")
	}
	if items[0].Name != cardName[0] {
		t.Fatal("Bad name_desc order: [got]", items[0].Name, "[want]", cardName[0])
	}
	if items[1].Name != cardName[1] {
		t.Fatal("Bad name_desc order: [got]", items[1].Name, "[want]", cardName[1])
	}

	// Sort by created date
	items, err = tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID+"_list", "created", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatal("List should with 2 value")
	}
	if items[0].Name != cardName[0] {
		t.Fatal("Bad created order: [got]", items[0].Name, "[want]", cardName[0])
	}
	if items[1].Name != cardName[1] {
		t.Fatal("Bad created order: [got]", items[1].Name, "[want]", cardName[1])
	}

	// Sort by created_desc
	items, err = tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID+"_list", "created_desc", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatal("List should with 2 value")
	}
	if items[0].Name != cardName[1] {
		t.Fatal("Bad created_desc order: [got]", items[0].Name, "[want]", cardName[1])
	}
	if items[1].Name != cardName[0] {
		t.Fatal("Bad created_desc order: [got]", items[1].Name, "[want]", cardName[0])
	}

	// Delete first card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_list", card1.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Delete second card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_list", card2.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Empty list
	items, err = tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID+"_list", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatal("List should be empty")
	}
}
func (tt *cardTest) testItem(t *testing.T) {
	cardName := []string{"item_one", "item_two"}

	// Try to get non-existing card
	_, err := tt.serviceCard.Item(tt.gameID, tt.collectionID, tt.deckID+"_item", 1)
	if err == nil {
		t.Fatal("Error, card not exist")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}

	// Create card
	card1, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_item", CreateRequest{
		Name: cardName[0],
	})
	if err != nil {
		t.Fatal(err)
	}

	// Get valid card
	_, err = tt.serviceCard.Item(tt.gameID, tt.collectionID, tt.deckID+"_item", card1.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Get invalid card
	_, err = tt.serviceCard.Item(tt.gameID, tt.collectionID, tt.deckID+"_item", 2)
	if err == nil {
		t.Fatal("Error, card not exist")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}

	// Rename card
	card2, err := tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_item", card1.ID, UpdateRequest{Name: cardName[1]})
	if err != nil {
		t.Fatal(err)
	}

	// Get valid card
	_, err = tt.serviceCard.Item(tt.gameID, tt.collectionID, tt.deckID+"_item", card1.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Get invalid card
	_, err = tt.serviceCard.Item(tt.gameID, tt.collectionID, tt.deckID+"_item", card2.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Delete card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_item", card2.ID)
	if err != nil {
		t.Fatal(err)
	}
}
func (tt *cardTest) testImage(t *testing.T) {
	cardTitle := "image_one"
	// A local server, so the test does not depend on the internet.
	pngBody, encErr := images.ImageToPng(images.CreateImage(10, 10))
	if encErr != nil {
		t.Fatal(encErr)
	}
	jpegBody, encErr := images.ImageToJpeg(images.CreateImage(10, 10))
	if encErr != nil {
		t.Fatal(encErr)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/image.png":
			_, _ = w.Write(pngBody)
		case "/image.jpg":
			_, _ = w.Write(jpegBody)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	pngImage, jpegImage := srv.URL+"/image.png", srv.URL+"/image.jpg"

	// Check no card
	_, _, err := tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", 1)
	if err == nil {
		t.Fatal("Error, card not exists")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}

	// Create card
	card, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_image", CreateRequest{
		Name:  cardTitle,
		Image: pngImage,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check image type
	stored, imgType, err := tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredWebP(t, stored, imgType, pngBody)

	// Update card
	_, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID, UpdateRequest{
		Name:  cardTitle,
		Image: jpegImage,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check image type
	stored, imgType, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredWebP(t, stored, imgType, jpegBody)

	// Update card
	_, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID, UpdateRequest{
		Name:  cardTitle,
		Image: "",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check no image
	_, _, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err == nil {
		t.Fatal("Error, card don't have image")
	}
	if !errors.Is(err, apperr.ErrCardImageNotFound) {
		t.Fatal(err)
	}

	// Delete card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
}
func (tt *cardTest) testImageBin(t *testing.T) {
	cardTitle := "image_bin_one"

	pageImage := images.CreateImage(100, 100)
	pngImage, err := images.ImageToPng(pageImage)
	if err != nil {
		t.Fatal(err)
	}
	jpegImage, err := images.ImageToJpeg(pageImage)
	if err != nil {
		t.Fatal(err)
	}
	gifImage, err := images.ImageToGif(pageImage)
	if err != nil {
		t.Fatal(err)
	}

	// Check no card
	_, _, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", 1)
	if err == nil {
		t.Fatal("Error, card not exists")
	}
	if !errors.Is(err, apperr.ErrCardNotFound) {
		t.Fatal(err)
	}

	// Create card
	card, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_image", CreateRequest{
		Name:      cardTitle,
		ImageFile: pngImage,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check image type
	stored, imgType, err := tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredWebP(t, stored, imgType, pngImage)

	// Update card
	_, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID, UpdateRequest{
		Name:      cardTitle,
		ImageFile: jpegImage,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check image type
	stored, imgType, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredWebP(t, stored, imgType, jpegImage)

	// Update card
	_, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID, UpdateRequest{
		Name:      cardTitle,
		ImageFile: gifImage,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check image type
	stored, imgType, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredWebP(t, stored, imgType, gifImage)

	// Update card
	_, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID, UpdateRequest{
		Name: cardTitle,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check image type
	stored, imgType, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredWebP(t, stored, imgType, gifImage)

	// Update card
	// A bad URL is not applied: the save succeeds and the old image stays
	updated, err := tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID, UpdateRequest{
		Name:  cardTitle,
		Image: "empty",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ImageError == nil {
		t.Fatal("Error, want ImageError for a bad URL")
	}
	if updated.Image != "" {
		t.Fatal("Image URL error! [got]", updated.Image, "[want] \"\"")
	}

	// Check image is kept
	stored, imgType, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertStoredWebP(t, stored, imgType, gifImage)

	// Delete card
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_image", card.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func (tt *cardTest) testImageFailure(t *testing.T) {
	name := "image_failure"

	// Create with a bad URL: saved without an image, URL not stored
	item, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_image", CreateRequest{
		Name:  name,
		Image: "empty",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.ImageError == nil {
		t.Fatal("Error, want ImageError for a bad URL")
	}
	if item.Image != "" {
		t.Fatal("Image URL error! [got]", item.Image, "[want] \"\"")
	}
	_, _, err = tt.serviceCard.GetImage(tt.gameID, tt.collectionID, tt.deckID+"_image", item.ID)
	if !errors.Is(err, apperr.ErrCardImageNotFound) {
		t.Fatal(err)
	}

	// Update the description with a bad URL: the description is saved anyway
	item, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_image", item.ID, UpdateRequest{
		Name:        name,
		Description: "changed",
		Image:       "empty",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.ImageError == nil {
		t.Fatal("Error, want ImageError for a bad URL")
	}
	if item.Description != "changed" {
		t.Fatal("Description error! [got]", item.Description, "[want] changed")
	}

	// Delete
	err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_image", item.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func (tt *cardTest) testUpdateCount(t *testing.T) {
	card, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID+"_update", CreateRequest{
		Name:  "update_count",
		Count: 3,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, count := range []int{0, -5} {
		updated, err := tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID+"_update", card.ID, UpdateRequest{
			Name:  "update_count",
			Count: count,
		})
		if err != nil {
			t.Fatal(err)
		}
		if updated.Count != 1 {
			t.Fatal("Count error! [got]", updated.Count, "[want] 1 for", count)
		}
	}

	if err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID+"_update", card.ID); err != nil {
		t.Fatal(err)
	}
}

func (tt *cardTest) testDeckCardsMissingImage(t *testing.T) {
	deckID := tt.deckID + "_item"
	pngImage, err := images.ImageToPng(images.CreateImage(10, 10))
	if err != nil {
		t.Fatal(err)
	}
	missing := func() bool {
		t.Helper()
		deck, err := tt.serviceDeck.Item(tt.gameID, tt.collectionID, deckID)
		if err != nil {
			t.Fatal(err)
		}
		return deck.CardsMissingImage
	}

	card, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, deckID, CreateRequest{Name: "no_face"})
	if err != nil {
		t.Fatal(err)
	}
	if !missing() {
		t.Fatal("a card without an image should mark the deck")
	}

	_, err = tt.serviceCard.Update(tt.gameID, tt.collectionID, deckID, card.ID, UpdateRequest{Name: "no_face", ImageFile: pngImage})
	if err != nil {
		t.Fatal(err)
	}
	if missing() {
		t.Fatal("every card has an image now")
	}

	if err = tt.serviceCard.Delete(tt.gameID, tt.collectionID, deckID, card.ID); err != nil {
		t.Fatal(err)
	}
}

func TestCard(t *testing.T) {
	t.Parallel()

	tt := newCardTest(t)

	if err := tt.core.Init(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := tt.core.Drop(); err != nil {
			t.Fatal(err)
		}
	}()

	// Game not exist error
	_, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID, CreateRequest{
		Name: "test",
	})
	if !errors.Is(err, apperr.ErrGameNotFound) {
		t.Fatal(err)
	}

	// Create game
	_, err = tt.serviceGame.Create(servicesGame.CreateRequest{
		Name: tt.gameID,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Collection not exist error
	_, err = tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID, CreateRequest{
		Name: "test",
	})
	if !errors.Is(err, apperr.ErrCollectionNotFound) {
		t.Fatal(err)
	}

	// Create collection
	_, err = tt.serviceCollection.Create(tt.gameID, servicesCollection.CreateRequest{
		Name: tt.collectionID,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Deck not exist error
	_, err = tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID, CreateRequest{
		Name: "test",
	})
	if !errors.Is(err, apperr.ErrDeckNotFound) {
		t.Fatal(err)
	}

	decks := []string{"_create", "_delete", "_update", "_list", "_item", "_image"}
	for _, deck := range decks {
		// Create deck
		_, err = tt.serviceDeck.Create(tt.gameID, tt.collectionID, servicesDeck.CreateRequest{
			Name: tt.deckID + deck,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	t.Run("create", tt.testCreate)
	t.Run("delete", tt.testDelete)
	t.Run("update", tt.testUpdate)
	t.Run("list", tt.testList)
	t.Run("item", tt.testItem)
	t.Run("image", tt.testImage)
	t.Run("image_bin", tt.testImageBin)
	t.Run("image_failure", tt.testImageFailure)
	t.Run("update_count", tt.testUpdateCount)
	t.Run("deck_cards_missing_image", tt.testDeckCardsMissingImage)
}

func (tt *cardTest) fuzzCleanup() {
	_ = tt.core.Drop()
	_ = tt.core.Init()
}
func (tt *cardTest) fuzzList(t *testing.T, waitItems int) error {
	items, err := tt.serviceCard.List(tt.gameID, tt.collectionID, tt.deckID, "", "")
	if err != nil {
		{
			data, _ := json.MarshalIndent(err, "", "	")
			t.Log("Get items error:", string(data))
		}
		return err
	}
	{
		data, _ := json.MarshalIndent(items, "", "	")
		t.Log("items:", string(data))
	}
	if len(items) != waitItems {
		{
			data, _ := json.MarshalIndent(items, "", "	")
			t.Log(string(data))
		}
		return fmt.Errorf("items: [wait] %d, [got] %d", waitItems, len(items))
	}
	return nil
}
func (tt *cardTest) fuzzItem(t *testing.T, cardID int64, name, desc string) error {
	card, err := tt.serviceCard.Item(tt.gameID, tt.collectionID, tt.deckID, cardID)
	if err != nil {
		{
			data, _ := json.MarshalIndent(err, "", "	")
			t.Log(string(data))
		}
		return err
	}
	if card.Name != name {
		{
			data, _ := json.MarshalIndent(card, "", "	")
			t.Log(string(data))
		}
		return fmt.Errorf("title: [wait] %s [got] %s", name, card.Name)
	}
	if card.Description != desc {
		{
			data, _ := json.MarshalIndent(card, "", "	")
			t.Log("item:", string(data))
		}
		return fmt.Errorf("description: [wait] %q [got] %q", desc, card.Description)
	}
	if val, ok := card.Variables[name]; !ok {
		{
			data, _ := json.MarshalIndent(card, "", "	")
			t.Log("item:", string(data))
		}
		return fmt.Errorf("value key not found: %q", name)
	} else if val != desc {
		{
			data, _ := json.MarshalIndent(card, "", "	")
			t.Log("item:", string(data))
		}
		return fmt.Errorf("value: [wait] %q [got] %q", desc, val)
	}
	return nil
}
func (tt *cardTest) fuzzCreate(t *testing.T, name, desc string) (*entitiesCard.Card, error) {
	card, err := tt.serviceCard.Create(tt.gameID, tt.collectionID, tt.deckID, CreateRequest{
		Name:        name,
		Description: desc,
		Variables: map[string]string{
			name: desc,
		},
	})
	if err != nil {
		{
			data, _ := json.MarshalIndent(err, "", "	")
			t.Log(string(data))
		}
		return nil, err
	}
	{
		data, _ := json.MarshalIndent(card, "", "	")
		t.Log("create:", string(data))
	}
	return card, nil
}
func (tt *cardTest) fuzzUpdate(t *testing.T, cardID int64, name, desc string) (*entitiesCard.Card, error) {
	card, err := tt.serviceCard.Update(tt.gameID, tt.collectionID, tt.deckID, cardID, UpdateRequest{
		Name:        name,
		Description: desc,
		Variables: map[string]string{
			name: desc,
		},
	})
	if err != nil {
		{
			data, _ := json.MarshalIndent(err, "", "	")
			t.Log(string(data))
		}
		return nil, err
	}
	{
		data, _ := json.MarshalIndent(card, "", "	")
		t.Log("update:", string(data))
	}
	return card, nil
}
func (tt *cardTest) fuzzDelete(t *testing.T, cardID int64) error {
	err := tt.serviceCard.Delete(tt.gameID, tt.collectionID, tt.deckID, cardID)
	if err != nil {
		{
			data, _ := json.MarshalIndent(err, "", "	")
			t.Log(string(data))
		}
		return err
	}
	return nil
}

func FuzzCard(f *testing.F) {
	tt := newCardTest(f)

	if err := tt.core.Init(); err != nil {
		f.Fatal(err)
	}
	defer func() {
		if err := tt.core.Drop(); err != nil {
			f.Fatal(err)
		}
	}()

	f.Fuzz(func(t *testing.T, name1, desc1, name2, desc2 string) {
		items, err := tt.serviceGame.List("", "")
		if err != nil {
			t.Fatal(err)
		}
		if len(items) == 0 {
			// Create game
			_, err := tt.serviceGame.Create(servicesGame.CreateRequest{
				Name: tt.gameID,
			})
			if err != nil {
				t.Fatal(err)
			}

			// Create collection
			_, err = tt.serviceCollection.Create(tt.gameID, servicesCollection.CreateRequest{
				Name: tt.collectionID,
			})
			if err != nil {
				t.Fatal(err)
			}

			// Create deck
			_, err = tt.serviceDeck.Create(tt.gameID, tt.collectionID, servicesDeck.CreateRequest{
				Name: tt.deckID,
			})
			if err != nil {
				t.Fatal(err)
			}
		}

		// Empty list
		err = tt.fuzzList(t, 0)
		if err != nil {
			t.Fatal(err)
		}

		// Create card
		card1, err := tt.fuzzCreate(t, name1, desc1)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}

		// List with card
		err = tt.fuzzList(t, 1)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}

		// Check item
		err = tt.fuzzItem(t, card1.ID, name1, desc1)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}

		// Update collection
		card2, err := tt.fuzzUpdate(t, card1.ID, name2, desc2)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}

		// List with card
		err = tt.fuzzList(t, 1)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}

		// Check item
		err = tt.fuzzItem(t, card2.ID, name2, desc2)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}

		// Delete card
		err = tt.fuzzDelete(t, card2.ID)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}

		// Empty list
		err = tt.fuzzList(t, 0)
		if err != nil {
			tt.fuzzCleanup() // Cleanup - just in case
			t.Fatal(err)
		}
	})
}

// assertStoredWebP checks that an uploaded image was stored as the WebP of source (ADR 027).
// Equal bytes show it is that image, not only its format.
func assertStoredWebP(t *testing.T, stored []byte, imgType string, source []byte) {
	t.Helper()
	want, err := images.ToWebP(source)
	if err != nil {
		t.Fatal(err)
	}
	if imgType != "webp" || !bytes.Equal(stored, want) {
		t.Fatalf("stored %s, %d bytes; want the WebP of the source, %d bytes", imgType, len(stored), len(want))
	}
}
