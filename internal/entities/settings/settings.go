package settings

import "log/slog"

// Log levels the settings dialog offers, lowest first. Debug adds the render step times.
const (
	LogLevelDebug = "debug"
	LogLevelInfo  = "info"
	LogLevelWarn  = "warn"
	LogLevelError = "error"
)

type Settings struct {
	Lang string
	// LogLevel is one of the LogLevel* values.
	LogLevel string
}

func Default() Settings {
	return Settings{
		Lang:     "en",
		LogLevel: LogLevelInfo,
	}
}

// ValidLogLevel reports whether v is a log level the settings dialog accepts.
func ValidLogLevel(v string) bool {
	switch v {
	case LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError:
		return true
	}
	return false
}

// SlogLevel is the log/slog level for LogLevel. An unknown value is Info.
func (s Settings) SlogLevel() slog.Level {
	switch s.LogLevel {
	case LogLevelDebug:
		return slog.LevelDebug
	case LogLevelWarn:
		return slog.LevelWarn
	case LogLevelError:
		return slog.LevelError
	}
	return slog.LevelInfo
}

// Normalize replaces values that cannot be valid with their defaults.
// A field missing from an older or hand-edited settings file reads as zero.
func (s Settings) Normalize() Settings {
	def := Default()
	switch s.Lang {
	case "en", "ru":
	default:
		s.Lang = def.Lang
	}
	if !ValidLogLevel(s.LogLevel) {
		s.LogLevel = def.LogLevel
	}
	return s
}
