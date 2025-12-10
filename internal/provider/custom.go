package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"fsauth/pkg/types"
)

type CustomAPIProvider struct {
	config     *CustomAPIConfig
	httpClient *http.Client
	logger     *slog.Logger
}

type CustomAPIConfig struct {
	VerifyTokenURL  string
	CreateTokenURL  string
	GetUserInfoURL  string
	Timeout         time.Duration
	AuthMethod      string
	AuthCredentials map[string]string
}

func NewCustomAPIProvider(cfg *CustomAPIConfig, logger *slog.Logger) (*CustomAPIProvider, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}

	if cfg.VerifyTokenURL == "" {
		return nil, fmt.Errorf("verify_token_url is required")
	}

	return &CustomAPIProvider{
		config:     cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
		logger:     logger,
	}, nil
}

func (p *CustomAPIProvider) Type() types.ProviderType {
	return types.ProviderTypeCustom
}

func (p *CustomAPIProvider) VerifyToken(ctx context.Context, token string) (*types.UserInfo, error) {
	reqBody := map[string]any{
		"token": token,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.VerifyTokenURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	p.addAuth(req)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("verify token failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	if p.config.GetUserInfoURL != "" {
		return p.getUserInfo(ctx, token)
	}

	var result struct {
		UserID    string         `json:"user_id"`
		Name      string         `json:"name"`
		Extension string         `json:"extension"`
		Claims    map[string]any `json:"claims"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	return &types.UserInfo{
		UserID:    result.UserID,
		Name:      result.Name,
		Extension: result.Extension,
		Claims:    result.Claims,
	}, nil
}

func (p *CustomAPIProvider) getUserInfo(ctx context.Context, token string) (*types.UserInfo, error) {
	reqBody := map[string]any{
		"token": token,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.GetUserInfoURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	p.addAuth(req)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get userinfo failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		UserID    string         `json:"user_id"`
		Name      string         `json:"name"`
		Extension string         `json:"extension"`
		Claims    map[string]any `json:"claims"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	return &types.UserInfo{
		UserID:    result.UserID,
		Name:      result.Name,
		Extension: result.Extension,
		Claims:    result.Claims,
	}, nil
}

func (p *CustomAPIProvider) addAuth(req *http.Request) {
	switch p.config.AuthMethod {
	case "api_key":
		if key, ok := p.config.AuthCredentials["api_key"]; ok {
			req.Header.Set("X-API-Key", key)
		}
	case "bearer":
		if token, ok := p.config.AuthCredentials["token"]; ok {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	case "basic":
		if user, ok := p.config.AuthCredentials["username"]; ok {
			if pass, ok := p.config.AuthCredentials["password"]; ok {
				req.SetBasicAuth(user, pass)
			}
		}
	}
}

func (p *CustomAPIProvider) CreateToken(ctx context.Context, credentials map[string]any) (*types.TokenResponse, error) {
	if p.config.CreateTokenURL == "" {
		return nil, fmt.Errorf("create_token_url not configured")
	}

	reqBody := map[string]any{
		"credentials": credentials,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.CreateTokenURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	p.addAuth(req)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("create token failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	var userInfo *types.UserInfo
	if p.config.GetUserInfoURL != "" {
		userInfo, _ = p.getUserInfo(ctx, result.AccessToken)
	}

	return &types.TokenResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		UserInfo:     userInfo,
	}, nil
}

func (p *CustomAPIProvider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	if p.config.CreateTokenURL == "" {
		return nil, fmt.Errorf("create_token_url not configured")
	}

	reqBody := map[string]any{
		"refresh_token": refreshToken,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.CreateTokenURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	p.addAuth(req)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("refresh token failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	var userInfo *types.UserInfo
	if p.config.GetUserInfoURL != "" {
		userInfo, _ = p.getUserInfo(ctx, result.AccessToken)
	}

	return &types.TokenResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		UserInfo:     userInfo,
	}, nil
}
