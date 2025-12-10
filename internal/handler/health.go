package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

type HealthChecker interface {
	CheckHealth() map[string]ComponentHealth
}

type ComponentHealth struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Latency string `json:"latency,omitempty"`
}

type HealthResponse struct {
	Status     string                     `json:"status"`
	Timestamp  string                     `json:"timestamp"`
	Components map[string]ComponentHealth `json:"components"`
}

type HealthHandler struct {
	checkers map[string]func() ComponentHealth
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{
		checkers: make(map[string]func() ComponentHealth),
	}
}

func (h *HealthHandler) RegisterChecker(name string, checker func() ComponentHealth) {
	h.checkers[name] = checker
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	components := make(map[string]ComponentHealth)
	overallStatus := "healthy"

	for name, checker := range h.checkers {
		health := checker()
		components[name] = health
		if health.Status != "healthy" {
			overallStatus = "degraded"
		}
	}

	if len(components) == 0 {
		components["service"] = ComponentHealth{Status: "healthy"}
	}

	resp := HealthResponse{
		Status:     overallStatus,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Components: components,
	}

	if overallStatus != "healthy" {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	json.NewEncoder(w).Encode(resp)
}
