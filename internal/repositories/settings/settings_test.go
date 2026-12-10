package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HardDie/fsentry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesSettings "github.com/HardDie/DeckBuilder/internal/entities/settings"
)

// newRepo is a settings repository in a temp data folder.
func newRepo(t *testing.T) (Settings, string) {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Get("")
	cfg.SetDataPath(dir)
	db := fsentry.New(cfg.Data, fsentry.WithPretty(), fsentry.WithNoLockFile())
	require.NoError(t, db.Init())
	return New(cfg, db), dir
}

// settingsFile is the one file Save writes in the data folder.
func settingsFile(t *testing.T, dir string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "settings*"))
	require.NoError(t, err)
	require.Len(t, matches, 1, "settings files")
	return matches[0]
}

func TestGetDefaultsWhenNothingStored(t *testing.T) {
	repo, _ := newRepo(t)
	got, err := repo.Get()
	require.NoError(t, err)
	assert.Equal(t, entitiesSettings.Default(), *got)
}

func TestSaveThenGet(t *testing.T) {
	tests := []struct {
		name  string
		saves []entitiesSettings.Settings
	}{
		{"first save creates", []entitiesSettings.Settings{{Lang: "ru", LogLevel: "debug"}}},
		{"second save updates", []entitiesSettings.Settings{
			{Lang: "ru", LogLevel: "debug"},
			{Lang: "en", LogLevel: "error"},
		}},
		// The repository stores what it gets; Settings.Normalize fixes values on read.
		{"empty values are kept", []entitiesSettings.Settings{{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newRepo(t)
			for _, s := range tt.saves {
				require.NoError(t, repo.Save(&s))
			}
			got, err := repo.Get()
			require.NoError(t, err)
			assert.Equal(t, tt.saves[len(tt.saves)-1], *got)
		})
	}
}

// Older files also hold card_size and enable_back_shadow; they moved to the game.
func TestGetIgnoresOldFields(t *testing.T) {
	repo, dir := newRepo(t)
	require.NoError(t, repo.Save(&entitiesSettings.Settings{Lang: "en", LogLevel: "info"}))
	path := settingsFile(t, dir)
	body, err := os.ReadFile(path)
	require.NoError(t, err)

	old := []byte(`"card_size": {"scaleX": 2, "scaleY": 1, "scaleZ": 2},
    "enable_back_shadow": true,
    "lang": "ru",`)
	require.Contains(t, string(body), `"lang": "en",`)
	body = []byte(strings.Replace(string(body), `"lang": "en",`, string(old), 1))
	require.NoError(t, os.WriteFile(path, body, 0o600))

	got, err := repo.Get()
	require.NoError(t, err)
	assert.Equal(t, entitiesSettings.Settings{Lang: "ru", LogLevel: "info"}, *got)
}

func TestGetBrokenFile(t *testing.T) {
	repo, dir := newRepo(t)
	require.NoError(t, repo.Save(&entitiesSettings.Settings{Lang: "en", LogLevel: "info"}))
	require.NoError(t, os.WriteFile(settingsFile(t, dir), []byte("{not json"), 0o600))

	_, err := repo.Get()
	assert.ErrorContains(t, err, "read settings")
}
