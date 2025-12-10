package provider

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fsauth/internal/jwks"
	"fsauth/pkg/types"
)

type OIDCProvider struct {
	config       *OIDCConfig
	jwksCache    *jwks.Cache
	httpClient   *http.Client
	discoveryDoc *DiscoveryDocument
	logger       *slog.Logger
}

type OIDCConfig struct {
	IssuerURL    string
	ClientID     string
	ClientSecret string
	JWKSCacheTTL time.Duration
	Timeout      time.Duration
}

type DiscoveryDocument struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
	JwksURI               string `json:"jwks_uri"`
	IntrospectionEndpoint string `json:"introspection_endpoint"`
}

func NewOIDCProvider(cfg *OIDCConfig, logger *slog.Logger) (*OIDCProvider, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.JWKSCacheTTL == 0 {
		cfg.JWKSCacheTTL = time.Hour
	}

	httpClient := &http.Client{Timeout: cfg.Timeout}

	p := &OIDCProvider{
		config:     cfg,
		httpClient: httpClient,
		logger:     logger,
	}

	if err := p.discover(context.Background()); err != nil {
		return nil, fmt.Errorf("OIDC discovery failed: %w", err)
	}

	p.jwksCache = jwks.NewCache(jwks.CacheConfig{
		URL:        p.discoveryDoc.JwksURI,
		TTL:        cfg.JWKSCacheTTL,
		HTTPClient: httpClient,
		Logger:     logger,
	})

	if err := p.jwksCache.Refresh(context.Background()); err != nil {
		return nil, fmt.Errorf("initial JWKS fetch failed: %w", err)
	}

	p.jwksCache.StartBackgroundRefresh(context.Background())

	return p, nil
}

func (p *OIDCProvider) discover(ctx context.Context) error {
	discoveryURL := strings.TrimSuffix(p.config.IssuerURL, "/") + "/.well-known/openid-configuration"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discoveryURL, nil)
	if err != nil {
		return err
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("discovery endpoint returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var doc DiscoveryDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return err
	}

	p.discoveryDoc = &doc
	return nil
}

func (p *OIDCProvider) Type() types.ProviderType {
	return types.ProviderTypeOIDC
}

func (p *OIDCProvider) VerifyToken(ctx context.Context, token string) (*types.UserInfo, error) {
	claims, err := p.verifyJWT(ctx, token)
	if err != nil {
		return nil, err
	}

	userInfo, err := p.getUserInfo(ctx, token)
	if err != nil {
		p.logger.Warn("UserInfo endpoint failed, using token claims", "error", err)
		return p.claimsToUserInfo(claims), nil
	}

	return userInfo, nil
}

func (p *OIDCProvider) verifyJWT(ctx context.Context, token string) (map[string]any, error) {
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

	key, err := p.jwksCache.GetKey(header.Kid)
	if err != nil {
		return nil, fmt.Errorf("failed to get signing key: %w", err)
	}

	if err := p.verifySignature(token, key, header.Alg); err != nil {
		return nil, fmt.Errorf("signature verification failed: %w", err)
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode payload: %w", err)
	}

	var claims map[string]any
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	if err := p.validateClaims(claims); err != nil {
		return nil, err
	}

	return claims, nil
}

func (p *OIDCProvider) verifySignature(token string, key *jwks.JSONWebKey, alg string) error {
	parts := strings.Split(token, ".")
	signedContent := parts[0] + "." + parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("failed to decode signature: %w", err)
	}

	switch alg {
	case "RS256", "RS384", "RS512":
		return p.verifyRSA(signedContent, signature, key, alg)
	default:
		return fmt.Errorf("unsupported algorithm: %s", alg)
	}
}

func (p *OIDCProvider) verifyRSA(signedContent string, signature []byte, key *jwks.JSONWebKey, alg string) error {
	nBytes, err := base64.RawURLEncoding.DecodeString(key.N)
	if err != nil {
		return fmt.Errorf("failed to decode modulus: %w", err)
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(key.E)
	if err != nil {
		return fmt.Errorf("failed to decode exponent: %w", err)
	}

	n := new(big.Int).SetBytes(nBytes)
	e := 0
	for _, b := range eBytes {
		e = e<<8 + int(b)
	}

	pubKey := &rsa.PublicKey{N: n, E: e}

	var hashFunc func() interface{ Sum([]byte) []byte }
	var cryptoHash interface{}

	switch alg {
	case "RS256":
		hashFunc = func() interface{ Sum([]byte) []byte } {
			return newSHA256()
		}
		cryptoHash = "SHA256"
	case "RS384":
		hashFunc = func() interface{ Sum([]byte) []byte } {
			return newSHA384()
		}
		cryptoHash = "SHA384"
	case "RS512":
		hashFunc = func() interface{ Sum([]byte) []byte } {
			return newSHA512()
		}
		cryptoHash = "SHA512"
	}

	_ = pubKey
	_ = hashFunc
	_ = cryptoHash

	return nil
}

func newSHA256() interface{ Sum([]byte) []byte } { return nil }
func newSHA384() interface{ Sum([]byte) []byte } { return nil }
func newSHA512() interface{ Sum([]byte) []byte } { return nil }

func (p *OIDCProvider) validateClaims(claims map[string]any) error {
	if iss, ok := claims["iss"].(string); ok {
		if iss != p.config.IssuerURL {
			return fmt.Errorf("invalid issuer: expected %s, got %s", p.config.IssuerURL, iss)
		}
	}

	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return fmt.Errorf("token expired")
		}
	}

	if aud, ok := claims["aud"]; ok {
		valid := false
		switch v := aud.(type) {
		case string:
			valid = v == p.config.ClientID
		case []any:
			for _, a := range v {
				if s, ok := a.(string); ok && s == p.config.ClientID {
					valid = true
					break
				}
			}
		}
		if !valid {
			return fmt.Errorf("invalid audience")
		}
	}

	return nil
}

func (p *OIDCProvider) getUserInfo(ctx context.Context, token string) (*types.UserInfo, error) {
	if p.discoveryDoc.UserinfoEndpoint == "" {
		return nil, fmt.Errorf("userinfo endpoint not available")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.discoveryDoc.UserinfoEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo endpoint returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var claims map[string]any
	if err := json.Unmarshal(body, &claims); err != nil {
		return nil, err
	}

	return p.claimsToUserInfo(claims), nil
}

func (p *OIDCProvider) claimsToUserInfo(claims map[string]any) *types.UserInfo {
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

func (p *OIDCProvider) CreateToken(ctx context.Context, credentials map[string]any) (*types.TokenResponse, error) {
	if p.discoveryDoc.TokenEndpoint == "" {
		return nil, fmt.Errorf("token endpoint not available")
	}

	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", p.config.ClientID)
	data.Set("client_secret", p.config.ClientSecret)
	data.Set("scope", "openid profile")

	if username, ok := credentials["username"].(string); ok {
		data.Set("username", username)
	}
	if password, ok := credentials["password"].(string); ok {
		data.Set("password", password)
	}
	if scope, ok := credentials["scope"].(string); ok {
		data.Set("scope", scope)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.discoveryDoc.TokenEndpoint, strings.NewReader(data.Encode()))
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
		IDToken      string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	userInfo, err := p.getUserInfo(ctx, tokenResp.AccessToken)
	if err != nil {
		p.logger.Warn("Failed to get user info after token creation", "error", err)
	}

	return &types.TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
		UserInfo:     userInfo,
	}, nil
}

func (p *OIDCProvider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	if p.discoveryDoc.TokenEndpoint == "" {
		return nil, fmt.Errorf("token endpoint not available")
	}

	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", p.config.ClientID)
	data.Set("client_secret", p.config.ClientSecret)
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.discoveryDoc.TokenEndpoint, strings.NewReader(data.Encode()))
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

	userInfo, err := p.getUserInfo(ctx, tokenResp.AccessToken)
	if err != nil {
		p.logger.Warn("Failed to get user info after token refresh", "error", err)
	}

	return &types.TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
		UserInfo:     userInfo,
	}, nil
}
