package types

import (
	"context"
)

// UserInfo represents user information returned by providers
type UserInfo struct {
	UserID    string                 `json:"user_id"`
	Name      string                 `json:"name"`
	Extension string                 `json:"extension"`
	Claims    map[string]interface{} `json:"claims"`
}

// TokenResponse represents token creation/refresh response
type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresIn    int       `json:"expires_in"`
	UserInfo     *UserInfo `json:"user_info"`
}

// Provider interface for authentication providers
type Provider interface {
	// VerifyToken validates a token and returns user info
	VerifyToken(ctx context.Context, token string) (*UserInfo, error)

	// CreateToken creates a new token with credentials
	CreateToken(ctx context.Context, credentials map[string]interface{}) (*TokenResponse, error)

	// RefreshToken refreshes an existing token
	RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error)

	// Type returns the provider type
	Type() ProviderType
}

// ProviderType represents different provider types
type ProviderType string

const (
	ProviderTypeOIDC   ProviderType = "oidc"
	ProviderTypeOAuth2 ProviderType = "oauth2"
	ProviderTypeCustom ProviderType = "custom"
)

// ErrorResponse represents API error response
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// VerifyTokenRequest represents verify token request
type VerifyTokenRequest struct {
	Token    string `token" validate:"required"`
	TenantID string `header:"X-TID"`
}

// VerifyTokenResponse represents verify token response
type VerifyTokenResponse struct {
	Success bool           `json:"success"`
	Data    *UserInfo      `json:"data,omitempty"`
	Error   *ErrorResponse `json:"error,omitempty"`
}
