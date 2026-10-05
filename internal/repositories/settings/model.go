package settings

// model is the stored settings file. Older files also hold enable_back_shadow
// and card_size; those moved to the game (style) and are ignored here.
type model struct {
	Lang     string `json:"lang"`
	LogLevel string `json:"log_level"`
}
