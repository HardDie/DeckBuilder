package results

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/HardDie/DeckBuilder/internal/fs"
)

type folder struct {
	dir string

	mu   sync.Mutex
	keep map[string]struct{}
}

// Open prepares results/<gameID> for a render and returns it.
// Files a previous render left there stay until RemoveStale.
// Loose files directly in results are removed: before per-game folders,
// every render wrote there.
func Open(results, gameID string) (Folder, error) {
	removeLegacyFiles(results)
	dir := filepath.Join(results, gameID)
	if err := fs.CreateFolder(dir); err != nil {
		return nil, err
	}
	return &folder{dir: dir, keep: make(map[string]struct{})}, nil
}

func (f *folder) Dir() string {
	return f.dir
}

// mark records that this render uses path.
func (f *folder) mark(path string) {
	f.mu.Lock()
	f.keep[filepath.Base(path)] = struct{}{}
	f.mu.Unlock()
}

func (f *folder) Has(path string) bool {
	f.mark(path)
	return fs.FileExists(path)
}

func (f *folder) Reuse(path string, write func(tmp string) error) (bool, error) {
	if f.Has(path) {
		return true, nil
	}
	return false, fs.WriteAtomic(path, write)
}

func (f *folder) Write(path string, write func(tmp string) error) error {
	f.mark(path)
	return fs.WriteAtomic(path, write)
}

func (f *folder) RemoveStale() {
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		slog.Warn("list stale render files", "dir", f.dir, "err", err)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, e := range entries {
		if _, ok := f.keep[e.Name()]; ok || e.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(f.dir, e.Name())); err != nil {
			slog.Warn("remove stale render file", "file", e.Name(), "err", err)
		}
	}
}

// Clear removes results and everything in it, and returns the bytes freed.
// A missing folder frees 0 bytes and is not an error.
// The caller makes sure no render runs meanwhile.
func Clear(results string) (int64, error) {
	var size int64
	err := filepath.WalkDir(results, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info, err := d.Info(); err == nil && info.Mode().IsRegular() {
			size += info.Size()
		}
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read result folder: %w", err)
	}
	if err := fs.RemoveFolder(results); err != nil {
		return 0, err
	}
	return size, nil
}

// removeLegacyFiles deletes files directly in results; folders stay.
func removeLegacyFiles(results string) {
	entries, err := os.ReadDir(results)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(results, e.Name())); err != nil {
			slog.Warn("remove old result file", "file", e.Name(), "err", err)
		}
	}
}
