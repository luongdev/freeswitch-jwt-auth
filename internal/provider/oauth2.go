package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fsauth/internal/jwks"
	"fsauth/pkg/types"
)

type OAuth2Provider struct {
	config     *OAuth2Config
	jwksCache  *jwks.Cache
	httpClient *http.Client
	logger     *slog.Logger
}

type OAuth2Config struct {
	JWKSURL          string
	IntrospectionURL string
	TokenURL         string
	ClientID         string
	ClientSecret     string
	Timeout          time.Duration
	JWKSCacheTTL     time.Duration
}

func NewOAuth2Provider(cfg *OAuth2Config, logger *slog.Logger) (*OAuth2Provider, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.JWKSCacheTTL == 0 {
		cfg.JWKSCacheTTL = time.Hour
	}

	httpClient := &http.Client{Timeout: cfg.Timeout}

	p := &OAuth2Provider{
		config:     cfg,
		httpClient: httpClient,
		logger:     logger,
	}

	if cfg.JWKSURL != "" {
		p.jwksCache = jwks.NewCache(jwks.CacheConfig{
			URL:        cfg.JWKSURL,
			TTL:        cfg.JWKSCacheTTL,
			HTTPClient: httpClient,
			Logger:     logger,
		})

		if err := p.jwksCache.Refresh(context.Background()); err != nil {
			logger.Warn("Initial JWKS fetch failed", "error", err)
		} else {
			p.jwksCache.StartBackgroundRefresh(context.Background())
		}
	}

	return p, nil
}

func (p *OAuth2Provider) Type() types.ProviderType {
	return types.ProviderTypeOAuth2
}

func (p *OAuth2Provider) VerifyToken(ctx context.Context, token string) (*types.UserInfo, error) {
	if p.isJWT(token) && p.jwksCache != nil {
		return p.verifyJWT(ctx, token)
	}

	if p.config.IntrospectionURL != "" {
		return p.introspect(ctx, token)
	}

	return nil, fmt.Errorf("cannot verify token: no JWKS or introspection endpoint configured")
}

func (p *OAuth2Provider) isJWT(token string) bool {
	parts := strings.Split(token, ".")
	return len(parts) == 3
}

func (p *OAuth2Provider) verifyJWT(ctx context.Context, token string) (*types.UserInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("failed to decode header: %w", err)
	}

	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("failed to parse header: %w", err)
	}

	_, err = p.jwksCache.GetKey(header.Kid)
	if err != nil {
		return nil, fmt.Errorf("failed to get signing key: %w", err)
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode payload: %w", err)
	}

	var claims map[string]any
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return nil, fmt.Errorf("token expired")
		}
	}

	return p.claimsToUserInfo(claims), nil
}

func (p *OAuth2Provider) introspect(ctx context.Context, token string) (*types.UserInfo, error) {
	data := url.Values{}
	data.Set("token", token)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.IntrospectionURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if p.config.ClientID != "" && p.config.ClientSecret != "" {
		req.SetBasicAuth(p.config.ClientID, p.config.ClientSecret)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("introspection endpoint returned status %d", resp.StatusCode)
	}

	var introspectResp struct {
		Active    bool   `json:"active"`
		Sub       string `json:"sub"`
		Username  string `json:"username"`
		Extension string `json:"extension"`
		Exp       int64  `json:"exp"`
	}
	if err := json.Unmarshal(body, &introspectResp); err != nil {
		return nil, err
	}

	if !introspectResp.Active {
		return nil, fmt.Errorf("token is not active")
	}

	var claims map[string]any
	json.Unmarshal(body, &claims)

	return &types.UserInfo{
		UserID:    introspectResp.Sub,
		Name:      introspectResp.Username,
		Extension: introspectResp.Extension,
		Claims:    claims,
	}, nil
}

func (p *OAuth2Provider) claimsToUserInfo(claims map[string]any) *types.UserInfo {
	userInfo := &types.UserInfo{
		Claims: claims,
	}

	if sub, ok := claims["sub"].(string); ok {
		userInfo.UserID = sub
	}
	if name, ok := claims["name"].(string); ok {
		userInfo.Name = name
	}
	if ext, ok := claims["extension"].(string); ok {
		userInfo.Extension = ext
	}

	return userInfo
}

func (p *OAuth2Provider) CreateToken(ctx context.Context, credentials map[string]any) (*types.TokenResponse, error) {
	if p.config.TokenURL == "" {
		return nil, fmt.Errorf("token endpoint not configured")
	}

	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", p.config.ClientID)
	data.Set("client_secret", p.config.ClientSecret)

	if username, ok := credentials["username"].(string); ok {
		data.Set("username", username)
	}
	if password, ok := credentials["password"].(string); ok {
		data.Set("password", password)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint returned status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	userInfo, _ := p.VerifyToken(ctx, tokenResp.AccessToken)

	return &types.TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
		UserInfo:     userInfo,
	}, nil
}

func (p *OAuth2Provider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	if p.config.TokenURL == "" {
		return nil, fmt.Errorf("token endpoint not configured")
	}

	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", p.config.ClientID)
	data.Set("client_secret", p.config.ClientSecret)
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint returned status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	userInfo, _ := p.VerifyToken(ctx, tokenResp.AccessToken)

	return &types.TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
		UserInfo:     userInfo,
	}, nil
}
