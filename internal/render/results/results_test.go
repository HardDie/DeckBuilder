package results

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func writeString(s string) func(tmp string) error {
	return func(tmp string) error { return os.WriteFile(tmp, []byte(s), 0o600) }
}

func readString(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestOpen(t *testing.T) {
	root := t.TempDir()
	// Left by versions before per-game folders.
	if err := os.WriteFile(filepath.Join(root, "old.json"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other")
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}

	f, err := Open(root, "raid")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "raid"); f.Dir() != want {
		t.Fatalf("Dir = %q, want %q", f.Dir(), want)
	}
	if got := names(t, root); !slices.Equal(got, []string{"other", "raid"}) {
		t.Fatalf("result folder holds %v, want [other raid]", got)
	}

	// A second Open keeps what the first render left.
	if err := os.WriteFile(filepath.Join(f.Dir(), "a.jpg"), []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err = Open(root, "raid")
	if err != nil {
		t.Fatal(err)
	}
	if got := names(t, f.Dir()); !slices.Equal(got, []string{"a.jpg"}) {
		t.Fatalf("game folder holds %v, want [a.jpg]", got)
	}
}

func TestReuse(t *testing.T) {
	f, err := Open(t.TempDir(), "raid")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(f.Dir(), "deck_1_abc.jpg")

	reused, err := f.Reuse(path, writeString("first"))
	if err != nil || reused {
		t.Fatalf("new file: reused=%v err=%v, want false, nil", reused, err)
	}
	reused, err = f.Reuse(path, writeString("second"))
	if err != nil || !reused {
		t.Fatalf("existing file: reused=%v err=%v, want true, nil", reused, err)
	}
	if got := readString(t, path); got != "first" {
		t.Fatalf("file holds %q, want the first write", got)
	}
}

func TestWriteReplaces(t *testing.T) {
	f, err := Open(t.TempDir(), "raid")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(f.Dir(), "raid.json")
	for _, s := range []string{"old", "new"} {
		if err := f.Write(path, writeString(s)); err != nil {
			t.Fatal(err)
		}
	}
	if got := readString(t, path); got != "new" {
		t.Fatalf("file holds %q, want new", got)
	}
}

func TestFailedWriteLeavesNoFile(t *testing.T) {
	boom := errors.New("boom")
	half := func(tmp string) error {
		_ = os.WriteFile(tmp, []byte("half"), 0o600)
		return boom
	}
	tests := []struct {
		name string
		call func(f Folder, path string) error
	}{
		{"Reuse", func(f Folder, path string) error { _, err := f.Reuse(path, half); return err }},
		{"Write", func(f Folder, path string) error { return f.Write(path, half) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := Open(t.TempDir(), "raid")
			if err != nil {
				t.Fatal(err)
			}
			if err := tt.call(f, filepath.Join(f.Dir(), "a.jpg")); !errors.Is(err, boom) {
				t.Fatalf("err = %v, want boom", err)
			}
			if got := names(t, f.Dir()); len(got) != 0 {
				t.Fatalf("folder holds %v, want nothing", got)
			}
		})
	}
}

func TestRemoveStale(t *testing.T) {
	root := t.TempDir()
	f, err := Open(root, "raid")
	if err != nil {
		t.Fatal(err)
	}
	dir := f.Dir()
	// The previous render: two sheets, a back, the JSON, and a sub-folder.
	for _, n := range []string{"deck_1_old.jpg", "deck_2_same.jpg", "backside_deck_old.png", "raid.json"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "keep-me"), 0o755); err != nil {
		t.Fatal(err)
	}

	// This render reuses one sheet, draws a new one, and rewrites the JSON.
	f, err = Open(root, "raid")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Reuse(filepath.Join(dir, "deck_2_same.jpg"), writeString("x")); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Reuse(filepath.Join(dir, "deck_1_new.jpg"), writeString("x")); err != nil {
		t.Fatal(err)
	}
	if err := f.Write(filepath.Join(dir, "raid.json"), writeString("{}")); err != nil {
		t.Fatal(err)
	}
	f.RemoveStale()

	want := []string{"deck_1_new.jpg", "deck_2_same.jpg", "keep-me", "raid.json"}
	if got := names(t, dir); !slices.Equal(got, want) {
		t.Fatalf("folder holds %v, want %v", got, want)
	}
}

func TestRemoveStaleMissingFolder(t *testing.T) {
	f, err := Open(t.TempDir(), "raid")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.Dir()); err != nil {
		t.Fatal(err)
	}
	f.RemoveStale() // logs, does not panic
}

func TestClear(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  int64
	}{
		{"missing folder", nil, 0},
		{"empty folder", map[string]string{}, 0},
		{"two games", map[string]string{"raid/a.jpg": "12345", "raid/raid.json": "{}", "dune/b.png": "abc"}, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "result")
			if tt.files != nil {
				if err := os.Mkdir(root, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for name, body := range tt.files {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			size, err := Clear(root)
			if err != nil {
				t.Fatal(err)
			}
			if size != tt.want {
				t.Fatalf("freed %d bytes, want %d", size, tt.want)
			}
			if _, err := os.Stat(root); !os.IsNotExist(err) {
				t.Fatal("result folder still exists:", err)
			}
		})
	}
}

func TestHas(t *testing.T) {
	root := t.TempDir()
	f, err := Open(root, "raid")
	if err != nil {
		t.Fatal(err)
	}
	dir := f.Dir()
	for _, n := range []string{"there.jpg", "stale.jpg"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f, err = Open(root, "raid")
	if err != nil {
		t.Fatal(err)
	}
	if !f.Has(filepath.Join(dir, "there.jpg")) {
		t.Fatal("Has(there.jpg) = false")
	}
	if f.Has(filepath.Join(dir, "new.jpg")) {
		t.Fatal("Has(new.jpg) = true")
	}
	f.RemoveStale()
	// Has keeps what it was asked about; the stale file goes.
	if got := names(t, dir); !slices.Equal(got, []string{"there.jpg"}) {
		t.Fatalf("folder holds %v, want [there.jpg]", got)
	}
}

// Writes from several goroutines are all kept (run with -race).
func TestConcurrentWrites(t *testing.T) {
	f, err := Open(t.TempDir(), "raid")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			path := filepath.Join(f.Dir(), fmt.Sprintf("deck_%d.jpg", i))
			if err := f.Write(path, writeString("x")); err != nil {
				t.Error(err)
			}
			f.Has(path)
		})
	}
	wg.Wait()
	f.RemoveStale()
	if got := names(t, f.Dir()); len(got) != 8 {
		t.Fatalf("folder holds %v, want 8 files", got)
	}
}
