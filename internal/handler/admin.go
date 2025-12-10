package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type RuntimeConfig interface {
	GetDebugEnabled() bool
	SetDebugEnabled(enabled bool)
	GetLogLevel() string
	SetLogLevel(level string)
	ReloadConfig() error
}

type AdminHandler struct {
	runtimeConfig RuntimeConfig
}

func NewAdminHandler(rc RuntimeConfig) *AdminHandler {
	return &AdminHandler{runtimeConfig: rc}
}

type ConfigResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func (h *AdminHandler) GetConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	data := map[string]interface{}{
		"debug": map[string]interface{}{
			"enabled": h.runtimeConfig.GetDebugEnabled(),
		},
		"log": map[string]interface{}{
			"level": h.runtimeConfig.GetLogLevel(),
		},
	}

	resp := ConfigResponse{Success: true, Data: data}
	json.NewEncoder(w).Encode(resp)
}

func (h *AdminHandler) ReloadConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := h.runtimeConfig.ReloadConfig(); err != nil {
		slog.Error("Failed to reload config", "error", err)
		resp := ConfigResponse{Success: false, Error: err.Error()}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(resp)
		return
	}

	slog.Info("Config reloaded successfully")
	resp := ConfigResponse{Success: true, Data: "Config reloaded"}
	json.NewEncoder(w).Encode(resp)
}

func (h *AdminHandler) SetConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	key := chi.URLParam(r, "key")
	if key == "" {
		resp := ConfigResponse{Success: false, Error: "Config key is required"}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
		return
	}

	var payload struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		resp := ConfigResponse{Success: false, Error: "Invalid request body"}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
		return
	}

	switch strings.ToLower(key) {
	case "debug.enabled":
		enabled := strings.ToLower(payload.Value) == "true"
		h.runtimeConfig.SetDebugEnabled(enabled)
		slog.Info("Debug mode changed", "enabled", enabled)

	case "log.level":
		level := strings.ToLower(payload.Value)
		if level != "debug" && level != "info" && level != "warn" && level != "error" {
			resp := ConfigResponse{Success: false, Error: "Invalid log level. Must be: debug, info, warn, error"}
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(resp)
			return
		}
		h.runtimeConfig.SetLogLevel(level)
		slog.Info("Log level changed", "level", level)

	default:
		resp := ConfigResponse{Success: false, Error: "Unknown config key: " + key}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
		return
	}

	resp := ConfigResponse{Success: true, Data: "Config updated"}
	json.NewEncoder(w).Encode(resp)
}
