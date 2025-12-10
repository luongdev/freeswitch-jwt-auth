package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"fsauth/internal/config"
	"fsauth/internal/handler"
	"fsauth/internal/middleware"
	"fsauth/internal/provider"
	"fsauth/internal/tenant"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	debugEnabled := cfg.Debug.Enabled
	config.SetupLogger(debugEnabled)

	logger := slog.Default()

	tenantManager := tenant.NewManager(cfg, configPath)
	tenantManager.WatchConfigReload()

	defaultProv, err := provider.InitializeDefaultProvider(cfg.DefaultProvider, logger)
	if err != nil {
		slog.Warn("Failed to initialize default provider, using mock", "error", err)
		defaultProv = provider.NewMockProvider()
	}

	providerManager := provider.NewManager(tenantManager, defaultProv, logger)

	verifyHandler := handler.NewVerifyHandler(providerManager, defaultProv, debugEnabled)
	verifyTokenHandler := handler.NewVerifyTokenHandler(providerManager, defaultProv)
	tokenHandler := handler.NewTokenHandler(providerManager, defaultProv)
	refreshHandler := handler.NewRefreshHandler(providerManager, defaultProv)

	r := chi.NewRouter()

	debugLogger := middleware.NewDebugLogger(debugEnabled)
	r.Use(debugLogger.Middleware)

	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Post("/directory", verifyHandler.ServeHTTP)
	r.Get("/directory", verifyHandler.ServeHTTP)

	r.Post("/auth/verify-token", verifyTokenHandler.ServeHTTP)
	r.Post("/auth/token", tokenHandler.ServeHTTP)
	r.Post("/auth/refresh", refreshHandler.ServeHTTP)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	slog.Info("Starting Auth Service", "port", cfg.Server.Port, "debug", debugEnabled)
	log.Fatal(http.ListenAndServe(addr, r))
}
