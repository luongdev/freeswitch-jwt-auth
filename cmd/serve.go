package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"fsauth/internal/config"
	"fsauth/internal/handler"
	"fsauth/internal/metrics"
	"fsauth/internal/middleware"
	"fsauth/internal/provider"
	"fsauth/internal/tenant"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/spf13/cobra"
)

var (
	configPath string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Auth Service server",
	Long:  "Start the Auth Service HTTP server with the specified configuration",
	Run:   runServe,
}

func init() {
	serveCmd.Flags().StringVarP(&configPath, "config", "c", "", "Path to config file")
}

func resolveConfigPath() string {
	if configPath != "" {
		return configPath
	}

	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		return envPath
	}

	defaultPaths := []string{
		"config.yaml",
		"/etc/fsauth/config.yaml",
	}

	for _, p := range defaultPaths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	return "config.yaml"
}

func runServe(cmd *cobra.Command, args []string) {
	cfgPath := resolveConfigPath()
	slog.Info("Loading config", "path", cfgPath)

	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	debugEnabled := cfg.Debug.Enabled
	config.SetupLogger(debugEnabled)

	logger := slog.Default()

	runtimeConfig := config.NewRuntimeConfig(cfg, cfgPath)

	tenantManager := tenant.NewManager(cfg, cfgPath)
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
	adminHandler := handler.NewAdminHandler(runtimeConfig)

	r := chi.NewRouter()

	debugLogger := middleware.NewDebugLogger(debugEnabled)
	r.Use(debugLogger.Middleware)

	r.Use(middleware.RequestIDMiddleware)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.MetricsMiddleware)

	r.Get("/metrics", metrics.Handler().ServeHTTP)

	healthHandler := handler.NewHealthHandler()
	r.Get("/health", healthHandler.ServeHTTP)

	r.Post("/directory", verifyHandler.ServeHTTP)
	r.Get("/directory", verifyHandler.ServeHTTP)

	r.Post("/auth/verify-token", verifyTokenHandler.ServeHTTP)
	r.Post("/auth/token", tokenHandler.ServeHTTP)
	r.Post("/auth/refresh", refreshHandler.ServeHTTP)

	r.Route("/admin", func(r chi.Router) {
		r.Get("/config", adminHandler.GetConfig)
		r.Post("/config/reload", adminHandler.ReloadConfig)
		r.Put("/config/{key}", adminHandler.SetConfig)
	})

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	slog.Info("Starting Auth Service", "port", cfg.Server.Port, "debug", debugEnabled, "config", cfgPath)
	log.Fatal(http.ListenAndServe(addr, r))
}
