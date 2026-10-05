package dto

type Game struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Image       string `json:"image"`
	CachedImage string `json:"cachedImage,omitempty"`
	// ImageFormat is "webp" once every image is WebP; "" is a game not converted
	// yet, which cannot be rendered (ADR 027). The list marks it.
	ImageFormat string `json:"imageFormat"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}
