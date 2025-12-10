package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"fsauth/pkg/types"
)

type RefreshHandler struct {
	resolver        ProviderResolver
	defaultProvider types.Provider
}

func NewRefreshHandler(resolver ProviderResolver, defaultProvider types.Provider) *RefreshHandler {
	return &RefreshHandler{
		resolver:        resolver,
		defaultProvider: defaultProvider,
	}
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *RefreshHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		resp := TokenAPIResponse{
			Success: false,
			Error: &ErrorResponse{
				Code:    "INVALID_REQUEST",
				Message: "Invalid request body",
			},
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
		return
	}

	if req.RefreshToken == "" {
		resp := TokenAPIResponse{
			Success: false,
			Error: &ErrorResponse{
				Code:    "MISSING_REFRESH_TOKEN",
				Message: "Refresh token is required",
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

	tokenResp, err := provider.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		slog.Error("Token refresh failed", "error", err)

		if ctx.Err() == context.DeadlineExceeded || strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "unavailable") {
			resp := TokenAPIResponse{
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

		resp := TokenAPIResponse{
			Success: false,
			Error: &ErrorResponse{
				Code:    "INVALID_REFRESH_TOKEN",
				Message: "Refresh token is invalid or expired",
			},
		}
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(resp)
		return
	}

	if tokenResp.UserInfo != nil && tokenResp.UserInfo.Extension == "" {
		resp := TokenAPIResponse{
			Success: false,
			Error: &ErrorResponse{
				Code:    "NO_EXTENSION",
				Message: "User does not have a SIP extension assigned",
			},
		}
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(resp)
		return
	}

	resp := TokenAPIResponse{
		Success: true,
		Data:    tokenResp,
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
