package config

import (
	"log/slog"
	"os"
)

func SetupLogger(debugEnabled bool) {
	level := slog.LevelInfo
	if debugEnabled {
		level = slog.LevelDebug
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))

	slog.SetDefault(logger)
}

func IsDebugEnabled() bool {
	return os.Getenv("DEBUG") == "true"
}
