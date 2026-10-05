package game

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/HardDie/fsentry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	"github.com/HardDie/DeckBuilder/internal/entities/style"
	"github.com/HardDie/DeckBuilder/internal/repositories"
	repositoriesCore "github.com/HardDie/DeckBuilder/internal/repositories/core"
	repositoriesGame "github.com/HardDie/DeckBuilder/internal/repositories/game"
)

// A game stores both style fields in its .info.json (ADR 029).
// A missing field is the default; an old game without them reads as the default.
func TestGameStyle(t *testing.T) {
	cfg := config.Get("")
	cfg.SetDataPath(t.TempDir())
	db := fsentry.New(cfg.Games(), fsentry.WithPretty(), fsentry.WithNoLockFile())
	require.NoError(t, db.Init())
	require.NoError(t, repositoriesCore.New(db).Init())
	svc := New(cfg, repositoriesGame.New(db))
	stored := func(id string) map[string]json.RawMessage {
		t.Helper()
		info, err := db.GetFolder[map[string]json.RawMessage](id, "games")
		require.NoError(t, err)
		return info.Data
	}

	g, err := svc.Create(CreateRequest{Name: "plain"})
	require.NoError(t, err)
	assert.Equal(t, style.Default(), g.Style)
	data := stored(g.ID)
	assert.JSONEq(t, "1", string(data["card_scale"]), "a new game stores the default scale")
	assert.JSONEq(t, "false", string(data["back_shadow"]), "a new game stores the default shadow")

	g, err = svc.Update(g.ID, UpdateRequest{Name: "plain", Style: &style.Style{CardScale: 2.5, BackShadow: true}})
	require.NoError(t, err)
	assert.Equal(t, style.Style{CardScale: 2.5, BackShadow: true}, g.Style)
	g, err = svc.Item(g.ID)
	require.NoError(t, err)
	assert.Equal(t, style.Style{CardScale: 2.5, BackShadow: true}, g.Style, "the style reads back")

	for _, bad := range []float64{0, 0.05, 10.5, -1, math.NaN(), math.Inf(1)} {
		_, err = svc.Update(g.ID, UpdateRequest{Name: "plain", Style: &style.Style{CardScale: bad}})
		assert.ErrorIs(t, err, apperr.ErrBadCardScale, "scale %v", bad)
		_, err = svc.Create(CreateRequest{Name: "bad", Style: &style.Style{CardScale: bad}})
		assert.ErrorIs(t, err, apperr.ErrBadCardScale, "scale %v", bad)
	}
	g, err = svc.Item(g.ID)
	require.NoError(t, err)
	assert.Equal(t, 2.5, g.Style.CardScale, "a rejected update saves nothing")

	// A game made by an older version has no style fields.
	_, err = db.CreateFolder("old", repositories.FolderModel{}, "games")
	require.NoError(t, err)
	g, err = svc.Item("old")
	require.NoError(t, err)
	assert.Equal(t, style.Default(), g.Style)
}
