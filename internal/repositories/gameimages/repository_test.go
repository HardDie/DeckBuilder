package gameimages

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/HardDie/fsentry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	repositoriesCore "github.com/HardDie/DeckBuilder/internal/repositories/core"
)

func newRepo(t *testing.T) (GameImages, *fsentry.DB, *config.Config) {
	t.Helper()
	cfg := config.Get("")
	cfg.SetDataPath(t.TempDir())
	db := fsentry.New(cfg.Data, fsentry.WithNoLockFile())
	require.NoError(t, db.Init())
	require.NoError(t, repositoriesCore.New(db).Init())
	return New(cfg, db), db, cfg
}

func TestGameImages(t *testing.T) {
	r, db, cfg := newRepo(t)
	_, err := r.List("missing")
	assert.ErrorIs(t, err, apperr.ErrGameNotFound)

	// game/image, game/b/image, game/b/d/image, game/b/d/cards/{1,2}, game/a (no images)
	for _, path := range [][]string{{"g"}, {"g", "b"}, {"g", "b", "d"}, {"g", "b", "d", "cards"}, {"g", "a"}} {
		_, err := db.CreateFolder[any](path[len(path)-1], nil, append([]string{"games"}, path[:len(path)-1]...)...)
		require.NoError(t, err)
	}
	put := func(name, data string, path ...string) {
		require.NoError(t, db.CreateBinary(name, []byte(data), append([]string{"games", "g"}, path...)...))
	}
	put("image", "G")
	put("image", "B", "b")
	put("image", "D", "b", "d")
	put("2", "C2", "b", "d", "cards")
	put("1", "C1", "b", "d", "cards")

	refs, err := r.List("g")
	require.NoError(t, err)
	var places []string
	for _, ref := range refs {
		assert.Equal(t, "g", ref.GameID)
		places = append(places, ref.String())
	}
	assert.Equal(t, []string{"image", "b/image", "b/d/image", "b/d/cards/1", "b/d/cards/2"}, places,
		"every image, binaries before subfolders, sorted")

	card := refs[3]
	size, err := r.Size(card)
	require.NoError(t, err)
	assert.EqualValues(t, 2, size)
	data, err := r.Read(card)
	require.NoError(t, err)
	assert.Equal(t, []byte("C1"), data)

	require.NoError(t, r.Replace(card, []byte("RIFF-new")))
	data, err = r.Read(card)
	require.NoError(t, err)
	assert.Equal(t, []byte("RIFF-new"), data)

	path, err := r.Backup(card, []byte("C1"), "jpeg")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(cfg.Backups(), "webp", "g", "b", "d", "cards", "1.jpeg"), path)
	assert.Equal(t, filepath.Join(cfg.Backups(), "webp", "g"), r.BackupDir("g"))
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, []byte("C1"), got)
	assert.NoFileExists(t, path+".tmp")
}
