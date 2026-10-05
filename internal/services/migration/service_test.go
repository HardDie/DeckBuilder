package migration

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HardDie/fsentry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
	"github.com/HardDie/DeckBuilder/internal/images"
	"github.com/HardDie/DeckBuilder/internal/images/webp"
	"github.com/HardDie/DeckBuilder/internal/repositories"
	repositoriesCore "github.com/HardDie/DeckBuilder/internal/repositories/core"
	repositoriesGame "github.com/HardDie/DeckBuilder/internal/repositories/game"
	"github.com/HardDie/DeckBuilder/internal/repositories/gameimages"
)

type env struct {
	cfg   *config.Config
	db    *fsentry.DB
	games repositoriesGame.Game
	m     *migration
}

func newEnv(t *testing.T) env {
	t.Helper()
	cfg := config.Get("")
	cfg.SetDataPath(t.TempDir())
	db := fsentry.New(cfg.Data, fsentry.WithNoLockFile())
	require.NoError(t, db.Init())
	require.NoError(t, repositoriesCore.New(db).Init())
	games := repositoriesGame.New(db)
	m := New(cfg, games, gameimages.New(cfg, db)).(*migration)
	return env{cfg: cfg, db: db, games: games, m: m}
}

func picture(c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 24, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, uint8(x * 10), 255})
		}
	}
	return img
}

func encoded(t *testing.T, f func(*bytes.Buffer) error) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, f(&buf))
	return buf.Bytes()
}

// oldGame is a game as an older version stored it: no marker, images as uploaded.
// It returns each image's place in the game and its original bytes.
func (e env) oldGame(t *testing.T, id string) map[string][]byte {
	t.Helper()
	pngImg := encoded(t, func(b *bytes.Buffer) error { return png.Encode(b, picture(color.NRGBA{R: 200})) })
	jpgImg := encoded(t, func(b *bytes.Buffer) error {
		return jpeg.Encode(b, picture(color.NRGBA{G: 200}), &jpeg.Options{Quality: 95})
	})
	gifImg := encoded(t, func(b *bytes.Buffer) error { return gif.Encode(b, picture(color.NRGBA{R: 90, G: 90}), nil) })

	_, err := e.db.CreateFolder(id, repositories.FolderModel{}, "games")
	require.NoError(t, err)
	_, err = e.db.CreateFolder("base", repositories.FolderModel{}, "games", id)
	require.NoError(t, err)
	_, err = e.db.CreateFolder("monsters", repositories.FolderModel{}, "games", id, "base")
	require.NoError(t, err)
	_, err = e.db.CreateFolder("cards", map[string]any{}, "games", id, "base", "monsters")
	require.NoError(t, err)
	files := map[string][]byte{
		"image":                    pngImg,
		"base/monsters/image":      jpgImg,
		"base/monsters/cards/1":    jpgImg,
		"base/monsters/cards/2":    gifImg,
		"base/monsters/cards/1000": pngImg,
	}
	for place, data := range files {
		require.NoError(t, e.db.CreateBinary(path.Base(place), data, placeDir(id, place)...))
	}
	return files
}

// placeDir is the fsentry folder of an image place such as "base/monsters/cards/1".
func placeDir(gameID, place string) []string {
	dir := []string{"games", gameID}
	if d := path.Dir(place); d != "." {
		dir = append(dir, strings.Split(d, "/")...)
	}
	return dir
}

func (e env) stored(t *testing.T, gameID, place string) []byte {
	t.Helper()
	data, err := e.db.GetBinary(path.Base(place), nil, placeDir(gameID, place)...)
	require.NoError(t, err)
	return data
}

func (e env) run(t *testing.T) Status {
	t.Helper()
	require.NoError(t, e.m.Start())
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if st := e.m.Status(); st.State == StateDone {
			return st
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("migration did not finish")
	return Status{}
}

func TestMigrationConvertsBacksUpAndMarks(t *testing.T) {
	e := newEnv(t)
	files := e.oldGame(t, "old")
	_, err := e.games.Create(repositoriesGame.CreateRequest{Name: "new"})
	require.NoError(t, err)

	pending, err := e.m.Pending()
	require.NoError(t, err)
	require.Len(t, pending, 1, "a game made by this version is already marked")
	assert.Equal(t, "old", pending[0].ID)
	assert.Equal(t, len(files), pending[0].Images)

	st := e.run(t)
	assert.Empty(t, st.Failed)
	assert.Empty(t, st.Skipped)
	assert.Equal(t, 1, st.GamesDone)
	assert.Equal(t, len(files), st.Converted)

	for place, original := range files {
		want, err := images.ToWebP(original)
		require.NoError(t, err)
		assert.Equal(t, want, e.stored(t, "old", place), "%s is stored as WebP", place)

		ext, err := images.ImageType(original)
		require.NoError(t, err)
		backup := filepath.Join(st.BackupDir, "old", filepath.FromSlash(place)+"."+ext)
		got, err := os.ReadFile(backup)
		require.NoError(t, err, "backup of %s", place)
		assert.Equal(t, original, got, "the backup is the original, byte for byte")
		assert.NoFileExists(t, backup+".tmp")
	}
	var total int64
	for _, data := range files {
		total += int64(len(data))
	}
	assert.Equal(t, total, st.BackupBytes)

	g, err := e.games.GetByID("old")
	require.NoError(t, err)
	assert.Equal(t, entitiesGame.ImageFormatWebP, g.ImageFormat)
	pending, err = e.m.Pending()
	require.NoError(t, err)
	assert.Empty(t, pending)
}

// A run stopped midway left some images converted: they are skipped, not backed up again.
func TestMigrationResumes(t *testing.T) {
	e := newEnv(t)
	files := e.oldGame(t, "old")
	done, err := images.ToWebP(files["base/monsters/cards/1"])
	require.NoError(t, err)
	require.NoError(t, e.db.UpdateBinary("1", done, "games", "old", "base", "monsters", "cards"))

	st := e.run(t)
	assert.Empty(t, st.Failed)
	assert.Equal(t, len(files)-1, st.Converted, "the converted image is not counted again")
	assert.Equal(t, done, e.stored(t, "old", "base/monsters/cards/1"), "it is not encoded twice")
	assert.NoFileExists(t, filepath.Join(st.BackupDir, "old", "base", "monsters", "cards", "1.jpeg"))
	g, err := e.games.GetByID("old")
	require.NoError(t, err)
	assert.Equal(t, entitiesGame.ImageFormatWebP, g.ImageFormat)
}

// A broken image keeps its file; the others convert; the game stays pending.
func TestMigrationFailureKeepsFileAndGamePending(t *testing.T) {
	e := newEnv(t)
	files := e.oldGame(t, "old")
	broken := []byte("not an image")
	require.NoError(t, e.db.UpdateBinary("2", broken, "games", "old", "base", "monsters", "cards"))

	st := e.run(t)
	require.Len(t, st.Failed, 1)
	assert.Equal(t, "base/monsters/cards/2", st.Failed[0].Image)
	assert.Equal(t, "old", st.Failed[0].GameID)
	assert.Equal(t, apperr.ErrUnsupportedImage.Error(), st.Failed[0].Message)
	assert.Equal(t, broken, e.stored(t, "old", "base/monsters/cards/2"), "the broken file is unchanged")
	assert.True(t, webp.IsWebP(e.stored(t, "old", "base/monsters/cards/1")), "the others are converted")
	assert.Equal(t, len(files)-1, st.Converted)

	pending, err := e.m.Pending()
	require.NoError(t, err)
	require.Len(t, pending, 1, "a game with a failed image is not marked")

	// The next run tries again; the converted images are skipped.
	st = e.run(t)
	assert.Len(t, st.Failed, 1)
	assert.Zero(t, st.Converted)
}

func TestMigrationNeedsDiskSpace(t *testing.T) {
	e := newEnv(t)
	files := e.oldGame(t, "old")
	e.m.freeSpace = func(string) (uint64, error) { return 1024, nil }

	st := e.run(t)
	require.Len(t, st.Skipped, 1)
	assert.Equal(t, "old", st.Skipped[0].GameID)
	assert.Greater(t, st.Skipped[0].Need, st.Skipped[0].Free)
	assert.Zero(t, st.Converted)
	for place, original := range files {
		assert.Equal(t, original, e.stored(t, "old", place), "%s is untouched", place)
	}
	g, err := e.games.GetByID("old")
	require.NoError(t, err)
	assert.Empty(t, g.ImageFormat)
}

func TestMigrationRunsOnce(t *testing.T) {
	e := newEnv(t)
	e.oldGame(t, "old")
	release := make(chan struct{})
	e.m.freeSpace = func(string) (uint64, error) {
		<-release
		return 1 << 40, nil
	}
	require.NoError(t, e.m.Start())
	assert.ErrorIs(t, e.m.Start(), apperr.ErrMigrationInProgress)
	assert.Equal(t, StateRunning, e.m.Status().State)
	close(release)
	for e.m.Status().State != StateDone {
		time.Sleep(5 * time.Millisecond)
	}
}

// Stop before a game starts: nothing is converted and the game stays pending.
func TestMigrationStopBeforeGame(t *testing.T) {
	e := newEnv(t)
	files := e.oldGame(t, "old")
	release := make(chan struct{})
	e.m.freeSpace = func(string) (uint64, error) {
		<-release
		return 1 << 40, nil
	}
	require.NoError(t, e.m.Start())
	e.m.Stop()
	close(release)
	st := waitDone(t, e.m)
	assert.True(t, st.Stopped)
	assert.Zero(t, st.Converted)
	for place, original := range files {
		assert.Equal(t, original, e.stored(t, "old", place), "%s is untouched", place)
	}
	g, err := e.games.GetByID("old")
	require.NoError(t, err)
	assert.Empty(t, g.ImageFormat)

	e.m.Stop() // idle: no-op
	assert.Equal(t, StateDone, e.m.Status().State)
}

// blockingImages holds every Read until released, so a test can Stop while
// one batch of images is in progress and the rest still wait in the queue.
type blockingImages struct {
	gameimages.GameImages
	once    sync.Once
	reading chan struct{}
	release chan struct{}
}

func (b *blockingImages) Read(ref gameimages.Ref) ([]byte, error) {
	b.once.Do(func() { close(b.reading) })
	<-b.release
	return b.GameImages.Read(ref)
}

// Stop mid-game: images in progress finish whole; the rest keep their old files;
// the game gets no marker; a later run finishes it.
func TestMigrationStopMidGame(t *testing.T) {
	e := newEnv(t)
	files := e.oldGame(t, "old")
	// More images than workers, so some are still queued when Stop comes.
	extra := encoded(t, func(b *bytes.Buffer) error { return png.Encode(b, picture(color.NRGBA{B: 200})) })
	for i := range runtime.GOMAXPROCS(0) + 4 {
		place := fmt.Sprintf("base/monsters/cards/%d", 2000+i)
		require.NoError(t, e.db.CreateBinary(path.Base(place), extra, placeDir("old", place)...))
		files[place] = extra
	}
	blocking := &blockingImages{GameImages: e.m.images, reading: make(chan struct{}), release: make(chan struct{})}
	e.m.images = blocking

	require.NoError(t, e.m.Start())
	<-blocking.reading
	e.m.Stop()
	close(blocking.release)
	st := waitDone(t, e.m)
	assert.True(t, st.Stopped)
	assert.LessOrEqual(t, st.Converted, runtime.GOMAXPROCS(0), "only the batch in progress finished")
	assert.Less(t, st.Converted, len(files), "the queued images were not started")
	for place, original := range files {
		got := e.stored(t, "old", place)
		if !webp.IsWebP(got) {
			assert.Equal(t, original, got, "%s is either converted or untouched", place)
		}
	}
	g, err := e.games.GetByID("old")
	require.NoError(t, err)
	assert.Empty(t, g.ImageFormat, "a game left part-way is not marked")

	st = e.run(t)
	assert.False(t, st.Stopped)
	g, err = e.games.GetByID("old")
	require.NoError(t, err)
	assert.Equal(t, entitiesGame.ImageFormatWebP, g.ImageFormat, "the next run finishes it")
}

func waitDone(t *testing.T, m *migration) Status {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if st := m.Status(); st.State == StateDone {
			return st
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("migration did not finish")
	return Status{}
}

// The render check: a marked game passes; old images are listed by catalog level;
// a game whose images were all replaced by WebP is marked and passes.
func TestEnsureConverted(t *testing.T) {
	e := newEnv(t)
	files := e.oldGame(t, "old")

	got, err := e.m.EnsureConverted("old")
	require.NoError(t, err)
	byPlace := map[string]NotConverted{}
	for _, n := range got {
		byPlace[n.Place] = n
	}
	assert.Len(t, got, len(files))
	assert.Equal(t, NotConverted{Place: "image"}, byPlace["image"], "the game image")
	assert.Equal(t, NotConverted{Collection: "base", Deck: "monsters", Place: "base/monsters/image"}, byPlace["base/monsters/image"], "a deck back")
	assert.Equal(t, NotConverted{Collection: "base", Deck: "monsters", CardID: 1000, Place: "base/monsters/cards/1000"},
		byPlace["base/monsters/cards/1000"], "a card")
	g, err := e.games.GetByID("old")
	require.NoError(t, err)
	assert.Empty(t, g.ImageFormat, "not marked while images are old")

	// The user replaced every image with WebP by hand: the game is marked at render.
	for place, original := range files {
		converted, err := images.ToWebP(original)
		require.NoError(t, err)
		require.NoError(t, e.db.UpdateBinary(path.Base(place), converted, placeDir("old", place)...))
	}
	got, err = e.m.EnsureConverted("old")
	require.NoError(t, err)
	assert.Empty(t, got)
	g, err = e.games.GetByID("old")
	require.NoError(t, err)
	assert.Equal(t, entitiesGame.ImageFormatWebP, g.ImageFormat)

	// A marked game that holds another format (a hand-made archive, a file replaced
	// by hand) loses its marker: it needs converting like a game from an older version.
	webpImage := e.stored(t, "old", "image")
	require.NoError(t, e.db.UpdateBinary("image", files["image"], "games", "old"))
	got, err = e.m.EnsureConverted("old")
	require.NoError(t, err)
	assert.Equal(t, []NotConverted{{Place: "image"}}, got)
	g, err = e.games.GetByID("old")
	require.NoError(t, err)
	assert.Empty(t, g.ImageFormat, "the wrong marker is removed")
	pending, err := e.m.Pending()
	require.NoError(t, err)
	assert.Len(t, pending, 1, "the startup conversion offers it again")

	// Once that file is WebP again, the game is marked again.
	require.NoError(t, e.db.UpdateBinary("image", webpImage, "games", "old"))
	got, err = e.m.EnsureConverted("old")
	require.NoError(t, err)
	assert.Empty(t, got)
	g, err = e.games.GetByID("old")
	require.NoError(t, err)
	assert.Equal(t, entitiesGame.ImageFormatWebP, g.ImageFormat)

	_, err = e.m.EnsureConverted("missing")
	assert.ErrorIs(t, err, apperr.ErrGameNotFound)
}
