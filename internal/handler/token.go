package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"fsauth/pkg/types"
)

type TokenHandler struct {
	resolver        ProviderResolver
	defaultProvider types.Provider
}

func NewTokenHandler(resolver ProviderResolver, defaultProvider types.Provider) *TokenHandler {
	return &TokenHandler{
		resolver:        resolver,
		defaultProvider: defaultProvider,
	}
}

type CreateTokenRequest struct {
	GrantType    string `json:"grant_type"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

type TokenAPIResponse struct {
	Success bool                 `json:"success"`
	Data    *types.TokenResponse `json:"data,omitempty"`
	Error   *ErrorResponse       `json:"error,omitempty"`
}

func (h *TokenHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CreateTokenRequest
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

	if req.GrantType == "" {
		req.GrantType = "password"
	}

	if req.Username == "" || req.Password == "" {
		resp := TokenAPIResponse{
			Success: false,
			Error: &ErrorResponse{
				Code:    "MISSING_CREDENTIALS",
				Message: "Username and password are required",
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

	credentials := map[string]any{
		"grant_type": req.GrantType,
		"username":   req.Username,
		"password":   req.Password,
	}
	if req.ClientID != "" {
		credentials["client_id"] = req.ClientID
	}
	if req.ClientSecret != "" {
		credentials["client_secret"] = req.ClientSecret
	}
	if req.Scope != "" {
		credentials["scope"] = req.Scope
	}

	tokenResp, err := provider.CreateToken(ctx, credentials)
	if err != nil {
		slog.Error("Token creation failed", "error", err)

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
				Code:    "AUTHENTICATION_FAILED",
				Message: "Invalid credentials",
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
