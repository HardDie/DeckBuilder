package deck

import (
	"encoding/json"
	"testing"

	"github.com/HardDie/fsentry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	"github.com/HardDie/DeckBuilder/internal/entities/style"
	"github.com/HardDie/DeckBuilder/internal/repositories"
	repositoriesCore "github.com/HardDie/DeckBuilder/internal/repositories/core"
	repositoriesDeck "github.com/HardDie/DeckBuilder/internal/repositories/deck"
)

// A deck stores only the style fields it overrides. A save gives every copy
// of the deck in the game the same overrides: same id, name, and image link (ADR 029).
func TestDeckStyleSync(t *testing.T) {
	cfg := config.Get("")
	cfg.SetDataPath(t.TempDir())
	db := fsentry.New(cfg.Games(), fsentry.WithPretty(), fsentry.WithNoLockFile())
	require.NoError(t, db.Init())
	require.NoError(t, repositoriesCore.New(db).Init())
	for _, path := range [][]string{{"g"}, {"g", "base"}, {"g", "dlc"}, {"g", "promo"}} {
		_, err := db.CreateFolder[any](path[len(path)-1], nil, append([]string{"games"}, path[:len(path)-1]...)...)
		require.NoError(t, err)
	}
	svc := New(cfg, repositoriesDeck.New(db))
	stored := func(collection string) map[string]json.RawMessage {
		t.Helper()
		info, err := db.GetFolder[map[string]json.RawMessage]("crew", "games", "g", collection)
		require.NoError(t, err)
		return info.Data
	}
	scale := func(v float64) *float64 { return &v }
	shadow := func(v bool) *bool { return &v }

	_, err := svc.Create("g", "base", CreateRequest{Name: "crew"})
	require.NoError(t, err)
	assert.NotContains(t, stored("base"), "card_scale", "no override, no fields")
	assert.NotContains(t, stored("base"), "back_shadow")
	// A deck with the same name but another image link, written as stored.
	_, err = db.CreateFolder("crew", repositories.FolderModel{Image: "https://example.com/other.png"}, "games", "g", "promo")
	require.NoError(t, err)

	// A new copy that overrides only the scale gives it to the copy in base.
	onlyScale := style.Override{CardScale: scale(2)}
	d, err := svc.Create("g", "dlc", CreateRequest{Name: "crew", Style: onlyScale})
	require.NoError(t, err)
	assert.True(t, d.Style.Equal(onlyScale))
	base, err := svc.Item("g", "base", "crew")
	require.NoError(t, err)
	assert.True(t, base.Style.Equal(onlyScale), "the copy in base follows: %+v", base.Style)
	assert.JSONEq(t, "2", string(stored("base")["card_scale"]))
	assert.NotContains(t, stored("base"), "back_shadow", "shadow still follows the game")
	promo, err := svc.Item("g", "promo", "crew")
	require.NoError(t, err)
	assert.True(t, promo.Style.Equal(style.Override{}), "another image link is another deck")

	// Base switches to overriding only the shadow; dlc follows.
	onlyShadow := style.Override{BackShadow: shadow(true)}
	_, err = svc.Update("g", "base", "crew", UpdateRequest{Name: "crew", Style: onlyShadow})
	require.NoError(t, err)
	dlc, err := svc.Item("g", "dlc", "crew")
	require.NoError(t, err)
	assert.True(t, dlc.Style.Equal(onlyShadow), "dlc follows: %+v", dlc.Style)
	assert.NotContains(t, stored("dlc"), "card_scale")
	assert.JSONEq(t, "true", string(stored("dlc")["back_shadow"]))

	_, err = svc.Update("g", "base", "crew", UpdateRequest{Name: "crew", Style: style.Override{CardScale: scale(11)}})
	assert.ErrorIs(t, err, apperr.ErrBadCardScale)
}
