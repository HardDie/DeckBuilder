package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGetDataFolder(t *testing.T) {
	cfg := Get("v1.2.3")
	if cfg.Version != "v1.2.3" {
		t.Fatalf("Version = %q", cfg.Version)
	}
	want := "DeckBuilderData"
	if runtime.GOOS == "darwin" {
		// A .app bundle is not writable, so macOS keeps data in the home folder.
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		want = filepath.Join(home, want)
	}
	if cfg.Data != want {
		t.Fatalf("Data = %q, want %q", cfg.Data, want)
	}
}

func TestFolders(t *testing.T) {
	cfg := Get("")
	root := t.TempDir()
	cfg.SetDataPath(root)
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Games", cfg.Games(), filepath.Join(root, "games")},
		{"Results", cfg.Results(), filepath.Join(root, "result")},
		{"Backups", cfg.Backups(), filepath.Join(root, "backup")},
		{"Logs", cfg.Logs(), filepath.Join(root, "logs")},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

// The image paths are the HTTP routes of CLAUDE.md "HTTP contract".
func TestImagePaths(t *testing.T) {
	cfg := Get("")
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"game", fmt.Sprintf(cfg.GameImagePath, "g"), "/api/games/g/image"},
		{"collection", fmt.Sprintf(cfg.CollectionImagePath, "g", "c"), "/api/games/g/collections/c/image"},
		{"deck", fmt.Sprintf(cfg.DeckImagePath, "g", "c", "d"), "/api/games/g/collections/c/decks/d/image"},
		{"card", fmt.Sprintf(cfg.CardImagePath, "g", "c", "d", int64(7)), "/api/games/g/collections/c/decks/d/cards/7/image"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

// A TTS Custom Deck page is at most 10×7; the last cell holds the back.
func TestSheetLimits(t *testing.T) {
	if MaxCount != 69 {
		t.Fatalf("MaxCount = %d, want 69", MaxCount)
	}
	if MinWidth > MaxWidth || MinHeight > MaxHeight {
		t.Fatal("min above max")
	}
}
