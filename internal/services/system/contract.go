package system

import (
	entitiesSettings "github.com/HardDie/DeckBuilder/internal/entities/settings"
)

type System interface {
	GetSettings() (*entitiesSettings.Settings, error)
	UpdateSettings(req UpdateSettingsRequest) (*entitiesSettings.Settings, error)
	// PreviewImage returns the WebP a save would store (ADR 027): imageURL is
	// downloaded when set, otherwise data is used. A bad image fails before save.
	PreviewImage(imageURL string, data []byte) ([]byte, error)
}

// UpdateSettingsRequest replaces the settings the dialog edits.
// An empty or unknown Lang keeps the stored language.
// An empty or unknown LogLevel keeps the stored log level.
type UpdateSettingsRequest struct {
	Lang             string
	EnableBackShadow bool
	CardScale        float64
	LogLevel         string
}
