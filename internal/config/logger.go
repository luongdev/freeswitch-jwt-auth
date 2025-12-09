package config

import (
	"log/slog"
	"os"
)

// SetupLogger configures structured JSON logging
func SetupLogger() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	slog.SetDefault(logger)
}
