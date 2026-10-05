package settings

import (
	"log/slog"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   Settings
		want Settings
	}{
		{"valid_kept", Settings{Lang: "ru", LogLevel: LogLevelDebug}, Settings{Lang: "ru", LogLevel: LogLevelDebug}},
		{"all_missing", Settings{}, Default()},
		{"unknown_lang", Settings{Lang: "fr", LogLevel: LogLevelInfo}, Settings{Lang: "en", LogLevel: LogLevelInfo}},
		{"missing_log_level", Settings{Lang: "en"}, Default()},
		{"unknown_log_level", Settings{Lang: "en", LogLevel: "trace"}, Default()},
		{"warn_kept", Settings{Lang: "en", LogLevel: LogLevelWarn}, Settings{Lang: "en", LogLevel: LogLevelWarn}},
		{"error_kept", Settings{Lang: "en", LogLevel: LogLevelError}, Settings{Lang: "en", LogLevel: LogLevelError}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.Normalize(); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSlogLevel(t *testing.T) {
	for in, want := range map[string]slog.Level{
		LogLevelDebug: slog.LevelDebug,
		LogLevelInfo:  slog.LevelInfo,
		LogLevelWarn:  slog.LevelWarn,
		LogLevelError: slog.LevelError,
		"":            slog.LevelInfo,
		"trace":       slog.LevelInfo,
	} {
		if got := (Settings{LogLevel: in}).SlogLevel(); got != want {
			t.Errorf("SlogLevel(%q) = %v, want %v", in, got, want)
		}
	}
}
