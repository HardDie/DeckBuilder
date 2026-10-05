package game

import (
	"time"

	"github.com/HardDie/DeckBuilder/internal/entities/style"
)

// ImageFormatWebP marks a game whose images are all WebP (ADR 027).
const ImageFormatWebP = "webp"

type Game struct {
	ID          string
	Name        string
	Description string
	Image       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// ImageFormat is ImageFormatWebP once every image in the game is WebP (ADR 027).
	// "" is a game from an older version or an archive, not converted yet.
	ImageFormat string
	// Style is the card scale and back shadow every deck gets unless its
	// collection or the deck overrides it (ADR 029).
	Style style.Style

	// ImageError is set by create / update when the new image was not applied.
	// It is never stored.
	ImageError error
}

func (e Game) GetName() string {
	return e.Name
}
func (e Game) GetCreatedAt() time.Time {
	return e.CreatedAt
}
