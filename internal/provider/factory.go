package provider

import (
	"fmt"
	"log/slog"
	"time"

	"fsauth/internal/config"
	"fsauth/pkg/types"
)

func NewFromConfig(cfg config.ProviderConfig, logger *slog.Logger) (types.Provider, error) {
	switch cfg.Type {
	case "oidc":
		return NewOIDCProvider(&OIDCConfig{
			IssuerURL:    cfg.IssuerURL,
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			JWKSCacheTTL: time.Duration(cfg.JWKSCacheTTL) * time.Second,
			Timeout:      cfg.Timeout,
		}, logger)

	case "oauth2":
		return NewOAuth2Provider(&OAuth2Config{
			JWKSURL:          cfg.JWKSURL,
			IntrospectionURL: cfg.IntrospectionURL,
			TokenURL:         cfg.TokenURL,
			ClientID:         cfg.ClientID,
			ClientSecret:     cfg.ClientSecret,
			Timeout:          cfg.Timeout,
			JWKSCacheTTL:     time.Duration(cfg.JWKSCacheTTL) * time.Second,
		}, logger)

	case "custom":
		return NewCustomAPIProvider(&CustomAPIConfig{
			VerifyTokenURL:  cfg.VerifyTokenURL,
			CreateTokenURL:  cfg.CreateTokenURL,
			GetUserInfoURL:  cfg.GetUserInfoURL,
			Timeout:         cfg.Timeout,
			AuthMethod:      cfg.AuthMethod,
			AuthCredentials: cfg.AuthCredentials,
		}, logger)

	case "mock":
		return NewMockProvider(), nil

	default:
		return nil, fmt.Errorf("unknown provider type: %s", cfg.Type)
	}
}
