package main

import (
	"log"
	"log/slog"
	"net/http"

	"fsauth/internal/config"
	"fsauth/internal/handler"
	"fsauth/internal/middleware"
	"fsauth/internal/provider"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	debugEnabled := config.IsDebugEnabled()
	config.SetupLogger(debugEnabled)

	mockProvider := provider.NewMockProvider()
	verifyHandler := handler.NewVerifyHandler(mockProvider, debugEnabled)
	verifyTokenHandler := handler.NewVerifyTokenHandler(mockProvider)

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

	slog.Info("Starting Auth Service", "port", 8081, "debug", debugEnabled)
	log.Fatal(http.ListenAndServe(":8081", r))
}
