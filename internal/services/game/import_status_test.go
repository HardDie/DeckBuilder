package game

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
	repositoriesGame "github.com/HardDie/DeckBuilder/internal/repositories/game"
)

// importRepo reports the given steps, then returns err.
type importRepo struct {
	repositoriesGame.Game
	steps []repositoriesGame.ImportProgress
	err   error
	seen  []ImportStatus
	read  string
	svc   Game
}

func (r *importRepo) Import(zr io.Reader, _ string, progress func(repositoriesGame.ImportProgress)) (*entitiesGame.Game, error) {
	data, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	r.read = string(data)
	r.seen = append(r.seen, r.svc.ImportStatus())
	for _, p := range r.steps {
		progress(p)
		r.seen = append(r.seen, r.svc.ImportStatus())
	}
	if r.err != nil {
		return nil, r.err
	}
	return &entitiesGame.Game{ID: "g"}, nil
}

func TestImportStatus(t *testing.T) {
	steps := []repositoriesGame.ImportProgress{
		{FilesTotal: 2, BytesTotal: 30},
		{Files: 1, FilesTotal: 2, Bytes: 10, BytesTotal: 30},
		{Files: 2, FilesTotal: 2, Bytes: 30, BytesTotal: 30},
	}
	want := []ImportStatus{
		{Active: true},
		{Active: true, FilesTotal: 2, BytesTotal: 30},
		{Active: true, Files: 1, FilesTotal: 2, Bytes: 10, BytesTotal: 30},
		{Active: true, Files: 2, FilesTotal: 2, Bytes: 30, BytesTotal: 30},
	}
	tests := []struct {
		name string
		err  error
	}{
		{name: "success"},
		{name: "failure", err: errors.New("disk full")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &importRepo{steps: steps, err: tt.err}
			svc := New(config.Get(""), repo)
			repo.svc = svc

			path := filepath.Join(t.TempDir(), "game.zip")
			assert.NoError(t, os.WriteFile(path, []byte("zip bytes"), 0o600))

			assert.Equal(t, ImportStatus{}, svc.ImportStatus())
			_, err := svc.Import(path, "")
			assert.Equal(t, tt.err, err)
			assert.Equal(t, "zip bytes", repo.read, "the file reaches the repository")
			assert.Equal(t, want, repo.seen)
			assert.Equal(t, ImportStatus{}, svc.ImportStatus(), "idle after the import")
		})
	}
}

func TestImportBadPath(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name string
		path string
		msg  string
	}{
		{name: "no file chosen", path: "", msg: "choose a game archive (.zip) to import"},
		{name: "missing file", path: filepath.Join(dir, "gone.zip"), msg: "the archive cannot be opened"},
		{name: "folder", path: dir, msg: "the archive is not a file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &importRepo{}
			svc := New(config.Get(""), repo)
			repo.svc = svc

			_, err := svc.Import(tt.path, "")
			assert.ErrorIs(t, err, apperr.ErrBadArchive)
			assert.Equal(t, tt.msg, apperr.Message(err))
			assert.Nil(t, repo.seen, "the repository is not called")
			assert.Equal(t, ImportStatus{}, svc.ImportStatus())
		})
	}
}
