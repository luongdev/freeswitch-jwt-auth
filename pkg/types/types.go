package types

import (
	"context"
)

type UserInfo struct {
	UserID    string         `json:"user_id"`
	Name      string         `json:"name"`
	Extension string         `json:"extension"`
	Claims    map[string]any `json:"claims"`
}

type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresIn    int       `json:"expires_in"`
	UserInfo     *UserInfo `json:"user_info"`
}

type Provider interface {
	VerifyToken(ctx context.Context, token string) (*UserInfo, error)
	CreateToken(ctx context.Context, credentials map[string]any) (*TokenResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error)
	Type() ProviderType
}

type ProviderType string

const (
	ProviderTypeOIDC   ProviderType = "oidc"
	ProviderTypeOAuth2 ProviderType = "oauth2"
	ProviderTypeCustom ProviderType = "custom"
)

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type VerifyTokenRequest struct {
	Token    string `json:"token" validate:"required"`
	TenantID string `header:"X-Tenant"`
}

type VerifyTokenResponse struct {
	Success bool           `json:"success"`
	Data    *UserInfo      `json:"data,omitempty"`
	Error   *ErrorResponse `json:"error,omitempty"`
}
