package card

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	entitiesCard "github.com/HardDie/DeckBuilder/internal/entities/card"
	"github.com/HardDie/DeckBuilder/internal/images"
	"github.com/HardDie/DeckBuilder/internal/repositories"
)

func TestNeedsWrite(t *testing.T) {
	old := &entitiesCard.Card{
		Name:        "Orc",
		Description: "green",
		Image:       "http://a/orc.png",
		Variables:   map[string]string{"hp": "2"},
		Count:       3,
	}
	same := UpdateRequest{Name: "Orc", Description: "green", Variables: map[string]string{"hp": "2"}, Count: 3}
	keep := repositories.ImageChange{URL: "http://a/orc.png"}
	tests := []struct {
		name   string
		edit   func(r *UpdateRequest)
		change repositories.ImageChange
		want   bool
	}{
		{"nothing", func(*UpdateRequest) {}, keep, false},
		{"name", func(r *UpdateRequest) { r.Name = "Elf" }, keep, true},
		{"description", func(r *UpdateRequest) { r.Description = "" }, keep, true},
		{"count", func(r *UpdateRequest) { r.Count = 4 }, keep, true},
		{"variable value", func(r *UpdateRequest) { r.Variables = map[string]string{"hp": "3"} }, keep, true},
		{"variable added", func(r *UpdateRequest) { r.Variables = map[string]string{"hp": "2", "atk": "1"} }, keep, true},
		{"variables cleared", func(r *UpdateRequest) { r.Variables = nil }, keep, true},
		{"new URL", func(*UpdateRequest) {}, repositories.ImageChange{URL: "http://a/elf.png", Data: []byte("x")}, true},
		{"new file", func(*UpdateRequest) {}, repositories.ImageChange{Data: []byte("x")}, true},
		{"image cleared", func(*UpdateRequest) {}, repositories.ImageChange{Clear: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := same
			tt.edit(&req)
			assert.Equal(t, tt.want, needsWrite(old, req, tt.change))
		})
	}
}

func TestNeedsWriteEmptyVariables(t *testing.T) {
	// nil and an empty map are the same: no variables.
	old := &entitiesCard.Card{Name: "Orc", Count: 1, Variables: map[string]string{}}
	assert.False(t, needsWrite(old, UpdateRequest{Name: "Orc", Count: 1}, repositories.ImageChange{}))
}

// TestCardUpdateImage runs the public Update: the image rules of
// CLAUDE.md "Domain model" item 8, and that an unchanged card is not written.
func TestCardUpdateImage(t *testing.T) {
	orc, err := images.ImageToPng(images.CreateImage(10, 10))
	require.NoError(t, err)
	elf, err := images.ImageToPng(images.CreateImage(12, 8))
	require.NoError(t, err)

	var downloads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downloads.Add(1)
		switch r.URL.Path {
		case "/orc.png":
			_, _ = w.Write(orc)
		case "/elf.png":
			_, _ = w.Write(elf)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	orcURL, elfURL, brokenURL := srv.URL+"/orc.png", srv.URL+"/elf.png", srv.URL+"/missing.png"

	tests := []struct {
		name   string
		create CreateRequest
		update UpdateRequest

		wantName     string
		wantURL      string
		wantHasImage bool
		// wantImageErr: the new image was refused; the card says why.
		wantImageErr bool
		// wantNewImage: the stored image bytes differ from before.
		wantNewImage bool
		// wantWritten: the card itself was saved again (updatedAt moved).
		wantWritten bool
		// wantDownloads: requests to the image server during Update.
		wantDownloads int32
	}{
		{
			name:         "nothing changed",
			create:       CreateRequest{Name: "Orc", Count: 1, ImageFile: orc},
			update:       UpdateRequest{Name: "Orc", Count: 1},
			wantName:     "Orc",
			wantHasImage: true,
		},
		{
			name:         "rename only",
			create:       CreateRequest{Name: "Orc", Count: 1, ImageFile: orc},
			update:       UpdateRequest{Name: "Elf", Count: 1},
			wantName:     "Elf",
			wantHasImage: true,
			wantWritten:  true,
		},
		{
			name:         "new file",
			create:       CreateRequest{Name: "Orc", Count: 1, ImageFile: orc},
			update:       UpdateRequest{Name: "Orc", Count: 1, ImageFile: elf},
			wantName:     "Orc",
			wantHasImage: true,
			wantNewImage: true,
			wantWritten:  true,
		},
		{
			name:         "bad file keeps the old image",
			create:       CreateRequest{Name: "Orc", Count: 1, ImageFile: orc},
			update:       UpdateRequest{Name: "Elf", Count: 1, ImageFile: []byte("not an image")},
			wantName:     "Elf",
			wantHasImage: true,
			wantImageErr: true,
			wantWritten:  true,
		},
		{
			name:          "new URL",
			create:        CreateRequest{Name: "Orc", Count: 1},
			update:        UpdateRequest{Name: "Orc", Count: 1, Image: orcURL},
			wantName:      "Orc",
			wantURL:       orcURL,
			wantHasImage:  true,
			wantNewImage:  true,
			wantWritten:   true,
			wantDownloads: 1,
		},
		{
			name:          "URL swapped",
			create:        CreateRequest{Name: "Orc", Count: 1, Image: orcURL},
			update:        UpdateRequest{Name: "Orc", Count: 1, Image: elfURL},
			wantName:      "Orc",
			wantURL:       elfURL,
			wantHasImage:  true,
			wantNewImage:  true,
			wantWritten:   true,
			wantDownloads: 1,
		},
		{
			name:         "same URL is not downloaded again",
			create:       CreateRequest{Name: "Orc", Count: 1, Image: orcURL},
			update:       UpdateRequest{Name: "Orc", Count: 1, Image: orcURL},
			wantName:     "Orc",
			wantURL:      orcURL,
			wantHasImage: true,
		},
		{
			name:          "broken URL keeps the old URL and image",
			create:        CreateRequest{Name: "Orc", Count: 1, Image: orcURL},
			update:        UpdateRequest{Name: "Orc", Count: 1, Image: brokenURL},
			wantName:      "Orc",
			wantURL:       orcURL,
			wantHasImage:  true,
			wantImageErr:  true,
			wantDownloads: 1,
		},
		{
			name:         "image cleared",
			create:       CreateRequest{Name: "Orc", Count: 1, Image: orcURL},
			update:       UpdateRequest{Name: "Orc", Count: 1},
			wantName:     "Orc",
			wantHasImage: false,
			wantNewImage: true,
			wantWritten:  true,
		},
		{
			name:         "file replaces a URL",
			create:       CreateRequest{Name: "Orc", Count: 1, Image: orcURL},
			update:       UpdateRequest{Name: "Orc", Count: 1, Image: orcURL, ImageFile: elf},
			wantName:     "Orc",
			wantHasImage: true,
			wantNewImage: true,
			wantWritten:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := initCard(t, "card_update_image")
			gameID, collectionID, deckID := e.createParents(t, "game", "collection", "deck")
			before, err := e.card.Create(gameID, collectionID, deckID, tt.create)
			require.NoError(t, err)
			require.NoError(t, before.ImageError)
			beforeImage, _, _ := e.card.GetImage(gameID, collectionID, deckID, before.ID)
			// updatedAt is stored to the nanosecond; make a new write visible.
			time.Sleep(2 * time.Millisecond)
			downloads.Store(0)

			got, err := e.card.Update(gameID, collectionID, deckID, before.ID, tt.update)
			require.NoError(t, err)

			assert.Equal(t, tt.wantDownloads, downloads.Load(), "downloads")
			assert.Equal(t, tt.wantName, got.Name)
			assert.Equal(t, tt.wantURL, got.Image)
			assert.Equal(t, tt.wantHasImage, got.HasImage)
			if tt.wantImageErr {
				assert.Error(t, got.ImageError)
			} else {
				assert.NoError(t, got.ImageError)
			}
			assert.Equal(t, tt.wantWritten, !got.UpdatedAt.Equal(before.UpdatedAt), "written")

			// What is on disk, read back.
			stored, err := e.card.GetByID(gameID, collectionID, deckID, before.ID)
			require.NoError(t, err)
			assert.Equal(t, tt.wantName, stored.Name)
			assert.Equal(t, tt.wantURL, stored.Image)
			assert.Equal(t, tt.wantHasImage, stored.HasImage)
			afterImage, _, _ := e.card.GetImage(gameID, collectionID, deckID, before.ID)
			assert.Equal(t, tt.wantNewImage, string(afterImage) != string(beforeImage), "image changed")
		})
	}
}

func TestCardUpdateNotFound(t *testing.T) {
	e := initCard(t, "card_update_not_found")
	gameID, collectionID, deckID := e.createParents(t, "game", "collection", "deck")
	_, err := e.card.Update(gameID, collectionID, deckID, 42, UpdateRequest{Name: "Orc", Count: 1})
	assert.ErrorIs(t, err, apperr.ErrCardNotFound)
}
