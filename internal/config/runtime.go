package config

import (
	"log/slog"
	"os"
	"sync"
)

type RuntimeConfig struct {
	mu           sync.RWMutex
	debugEnabled bool
	logLevel     string
	configPath   string
	config       *Config
}

func NewRuntimeConfig(cfg *Config, configPath string) *RuntimeConfig {
	return &RuntimeConfig{
		debugEnabled: cfg.Debug.Enabled,
		logLevel:     cfg.Logging.Level,
		configPath:   configPath,
		config:       cfg,
	}
}

func (rc *RuntimeConfig) GetDebugEnabled() bool {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.debugEnabled
}

func (rc *RuntimeConfig) SetDebugEnabled(enabled bool) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.debugEnabled = enabled
}

func (rc *RuntimeConfig) GetLogLevel() string {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.logLevel
}

func (rc *RuntimeConfig) SetLogLevel(level string) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.logLevel = level

	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "info":
		slogLevel = slog.LevelInfo
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel})
	slog.SetDefault(slog.New(handler))
}

func (rc *RuntimeConfig) ReloadConfig() error {
	cfg, err := Load(rc.configPath)
	if err != nil {
		return err
	}

	rc.mu.Lock()
	defer rc.mu.Unlock()

	rc.config = cfg
	rc.debugEnabled = cfg.Debug.Enabled
	rc.logLevel = cfg.Logging.Level

	return nil
}

func (rc *RuntimeConfig) GetConfig() *Config {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.config
}
