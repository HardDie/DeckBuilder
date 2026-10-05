// Package style is how a deck's cards look: TTS card scale and back shadow.
// A game sets them; a deck may override either one (ADR 029).
package style

import "math"

// Card scale limits for the edit dialog. TTS itself has no documented limit.
const (
	MinCardScale = 0.1
	MaxCardScale = 10
)

// Style is the resolved look of a deck.
type Style struct {
	// CardScale is the size of spawned cards and decks. 1 is the TTS default.
	// TTS scales a card in width and length only, so it goes to X and Z; Y stays 1.
	CardScale float64
	// BackShadow darkens the back in the hidden cell of every sheet.
	BackShadow bool
}

// Override is what a deck sets. A nil field follows the game.
type Override struct {
	CardScale  *float64
	BackShadow *bool
}

// Default is a game that sets nothing.
func Default() Style {
	return Style{CardScale: 1, BackShadow: false}
}

// Apply returns s with the fields o sets.
func (s Style) Apply(o Override) Style {
	if o.CardScale != nil {
		s.CardScale = *o.CardScale
	}
	if o.BackShadow != nil {
		s.BackShadow = *o.BackShadow
	}
	return s
}

// Full is s as an override that sets both fields: how a game stores its style.
func (s Style) Full() Override {
	return Override{CardScale: &s.CardScale, BackShadow: &s.BackShadow}
}

// Normalize drops a stored card scale that cannot be valid, so it follows the
// parent, and clamps one out of range. A hand-edited file may hold anything;
// a card scale of 0 would make TTS spawn invisible cards.
func (o Override) Normalize() Override {
	if o.CardScale == nil {
		return o
	}
	v := *o.CardScale
	switch {
	case math.IsNaN(v) || v <= 0:
		o.CardScale = nil
		return o
	case v < MinCardScale:
		v = MinCardScale
	case v > MaxCardScale:
		v = MaxCardScale
	}
	o.CardScale = &v
	return o
}

// Valid reports whether every field o sets is one the edit dialog accepts.
func (o Override) Valid() bool {
	return o.CardScale == nil || ValidCardScale(*o.CardScale)
}

// Equal reports whether o and p set the same fields to the same values.
func (o Override) Equal(p Override) bool {
	return equalPtr(o.CardScale, p.CardScale) && equalPtr(o.BackShadow, p.BackShadow)
}

func equalPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// ValidCardScale reports whether v is a card scale the edit dialog accepts.
func ValidCardScale(v float64) bool {
	return v >= MinCardScale && v <= MaxCardScale
}
