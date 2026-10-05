package gameimages

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/HardDie/fsentry"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	"github.com/HardDie/DeckBuilder/internal/fs"
	"github.com/HardDie/DeckBuilder/internal/images/webp"
)

const (
	gamesPath = "games"
	// backupFolder holds the migration's copies under config.Backups().
	backupFolder = "webp"
)

type gameImages struct {
	cfg *config.Config
	db  *fsentry.DB
}

func New(cfg *config.Config, db *fsentry.DB) GameImages {
	return &gameImages{cfg: cfg, db: db}
}

func (r *gameImages) List(gameID string) ([]Ref, error) {
	if _, err := r.db.GetFolder[any](gameID, gamesPath); err != nil {
		if errors.Is(err, fsentry.ErrNotExist) {
			return nil, apperr.ErrGameNotFound
		}
		return nil, fmt.Errorf("read game %q: %w", gameID, err)
	}
	var refs []Ref
	if err := r.walk(gameID, nil, &refs); err != nil {
		return nil, err
	}
	return refs, nil
}

// walk adds the binaries of the folder at path, then its subfolders, sorted by name.
func (r *gameImages) walk(gameID string, path []string, refs *[]Ref) error {
	list, err := r.db.List(r.fsPath(gameID, path)...)
	if err != nil {
		return fmt.Errorf("list %s: %w", Ref{GameID: gameID, Path: path}, err)
	}
	slices.Sort(list.Binaries)
	slices.Sort(list.Folders)
	for _, name := range list.Binaries {
		*refs = append(*refs, Ref{GameID: gameID, Path: slices.Clone(path), Name: name})
	}
	for _, folder := range list.Folders {
		if err := r.walk(gameID, append(slices.Clone(path), folder), refs); err != nil {
			return err
		}
	}
	return nil
}

func (r *gameImages) Size(ref Ref) (int64, error) {
	info, err := os.Stat(r.filePath(ref))
	if err != nil {
		return 0, fmt.Errorf("size of %s: %w", ref, err)
	}
	return info.Size(), nil
}

func (r *gameImages) IsWebP(ref Ref) (bool, error) {
	file, err := os.Open(r.filePath(ref))
	if err != nil {
		return false, fmt.Errorf("open %s: %w", ref, err)
	}
	defer file.Close()
	header := make([]byte, 12)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, fmt.Errorf("read %s: %w", ref, err)
	}
	return webp.IsWebP(header[:n]), nil
}

// filePath is the image's file on disk (fsentry layout: <id>.bin).
func (r *gameImages) filePath(ref Ref) string {
	parts := append([]string{r.cfg.Games(), ref.GameID}, ref.Path...)
	return filepath.Join(append(parts, ref.Name+".bin")...)
}

func (r *gameImages) Read(ref Ref) ([]byte, error) {
	data, err := r.db.GetBinary(ref.Name, nil, r.fsPath(ref.GameID, ref.Path)...)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ref, err)
	}
	return data, nil
}

func (r *gameImages) Replace(ref Ref, data []byte) error {
	if err := r.db.UpdateBinary(ref.Name, data, r.fsPath(ref.GameID, ref.Path)...); err != nil {
		return fmt.Errorf("replace %s: %w", ref, err)
	}
	return nil
}

func (r *gameImages) Backup(ref Ref, data []byte, ext string) (string, error) {
	dir := filepath.Join(append([]string{r.BackupDir(ref.GameID)}, ref.Path...)...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("backup folder for %s: %w", ref, err)
	}
	path := filepath.Join(dir, ref.Name+"."+ext)
	if err := fs.WriteAtomic(path, func(tmp string) error { return writeSynced(tmp, data) }); err != nil {
		return "", fmt.Errorf("backup %s: %w", ref, err)
	}
	return path, nil
}

// writeSynced writes data and fsyncs it. The migration replaces the original
// only after its backup returns, so the backup must already be on the disk.
func writeSynced(path string, data []byte) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	if _, err := file.Write(data); err != nil {
		return err
	}
	return file.Sync()
}

func (r *gameImages) BackupDir(gameID string) string {
	return filepath.Join(r.cfg.Backups(), backupFolder, gameID)
}

func (r *gameImages) fsPath(gameID string, path []string) []string {
	return append([]string{gamesPath, gameID}, path...)
}
