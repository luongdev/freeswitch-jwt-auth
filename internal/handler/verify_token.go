package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"fsauth/pkg/types"
)

type VerifyTokenHandler struct {
	resolver        ProviderResolver
	defaultProvider types.Provider
}

func NewVerifyTokenHandler(resolver ProviderResolver, defaultProvider types.Provider) *VerifyTokenHandler {
	return &VerifyTokenHandler{
		resolver:        resolver,
		defaultProvider: defaultProvider,
	}
}

type VerifyTokenRequest struct {
	Token string `json:"token"`
}

type VerifyTokenResponse struct {
	Success bool            `json:"success"`
	Data    *types.UserInfo `json:"data,omitempty"`
	Error   *ErrorResponse  `json:"error,omitempty"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (h *VerifyTokenHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	token := ""

	authHeader := r.Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	}

	if token == "" {
		var req VerifyTokenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
			token = req.Token
		}
	}

	if token == "" {
		slog.Warn("No token provided in request")
		resp := VerifyTokenResponse{
			Success: false,
			Error: &ErrorResponse{
				Code:    "MISSING_TOKEN",
				Message: "Token must be provided in Authorization header or request body",
			},
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
		return
	}

	tenantID := extractTenantID(r, "")
	provider := h.defaultProvider
	if h.resolver != nil && tenantID != "" {
		p, err := h.resolver.GetProvider(tenantID)
		if err != nil {
			slog.Warn("Failed to get provider for tenant, using default", "tenant", tenantID, "error", err)
		} else {
			provider = p
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
	defer cancel()

	userInfo, err := provider.VerifyToken(ctx, token)
	if err != nil {
		slog.Error("Token verification failed", "error", err)

		if ctx.Err() == context.DeadlineExceeded || strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "unavailable") {
			resp := VerifyTokenResponse{
				Success: false,
				Error: &ErrorResponse{
					Code:    "PROVIDER_UNAVAILABLE",
					Message: "Authentication provider is unavailable",
				},
			}
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(resp)
			return
		}

		resp := VerifyTokenResponse{
			Success: false,
			Error: &ErrorResponse{
				Code:    "INVALID_TOKEN",
				Message: "Token is invalid or expired",
			},
		}
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(resp)
		return
	}

	resp := VerifyTokenResponse{
		Success: true,
		Data:    userInfo,
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
