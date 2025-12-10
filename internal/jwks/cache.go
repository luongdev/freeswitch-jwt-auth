package jwks

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type JSONWebKey struct {
	Kty string   `json:"kty"`
	Use string   `json:"use,omitempty"`
	Kid string   `json:"kid,omitempty"`
	Alg string   `json:"alg,omitempty"`
	N   string   `json:"n,omitempty"`
	E   string   `json:"e,omitempty"`
	Crv string   `json:"crv,omitempty"`
	X   string   `json:"x,omitempty"`
	Y   string   `json:"y,omitempty"`
	X5c []string `json:"x5c,omitempty"`
}

type JSONWebKeySet struct {
	Keys []JSONWebKey `json:"keys"`
}

type Cache struct {
	url           string
	keys          *JSONWebKeySet
	keyMap        map[string]*JSONWebKey
	lastUpdate    time.Time
	ttl           time.Duration
	retryInterval time.Duration
	maxRetries    int
	mu            sync.RWMutex
	httpClient    *http.Client
	logger        *slog.Logger
	stopCh        chan struct{}
	running       bool
}

type CacheConfig struct {
	URL           string
	TTL           time.Duration
	RetryInterval time.Duration
	MaxRetries    int
	HTTPClient    *http.Client
	Logger        *slog.Logger
}

func NewCache(cfg CacheConfig) *Cache {
	if cfg.TTL == 0 {
		cfg.TTL = time.Hour
	}
	if cfg.RetryInterval == 0 {
		cfg.RetryInterval = 5 * time.Minute
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	return &Cache{
		url:           cfg.URL,
		ttl:           cfg.TTL,
		retryInterval: cfg.RetryInterval,
		maxRetries:    cfg.MaxRetries,
		httpClient:    cfg.HTTPClient,
		logger:        cfg.Logger,
		keyMap:        make(map[string]*JSONWebKey),
		stopCh:        make(chan struct{}),
	}
}

func (c *Cache) GetKey(kid string) (*JSONWebKey, error) {
	c.mu.RLock()
	key, exists := c.keyMap[kid]
	c.mu.RUnlock()

	if exists {
		return key, nil
	}

	if err := c.ForceRefresh(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to refresh JWKS: %w", err)
	}

	c.mu.RLock()
	key, exists = c.keyMap[kid]
	c.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("key with kid %s not found", kid)
	}

	return key, nil
}

func (c *Cache) Refresh(ctx context.Context) error {
	return c.fetchWithRetry(ctx, false)
}

func (c *Cache) ForceRefresh(ctx context.Context) error {
	return c.fetchWithRetry(ctx, true)
}

func (c *Cache) fetchWithRetry(ctx context.Context, force bool) error {
	c.mu.RLock()
	if !force && time.Since(c.lastUpdate) < c.ttl && c.keys != nil {
		c.mu.RUnlock()
		return nil
	}
	c.mu.RUnlock()

	var lastErr error
	for i := 0; i < c.maxRetries; i++ {
		if err := c.fetch(ctx); err != nil {
			lastErr = err
			c.logger.Warn("JWKS fetch failed", "attempt", i+1, "error", err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(i+1) * time.Second):
			}
			continue
		}
		return nil
	}

	c.mu.RLock()
	hasCache := c.keys != nil
	c.mu.RUnlock()

	if hasCache {
		c.logger.Error("JWKS refresh failed after retries, using stale cache", "error", lastErr)
		return nil
	}

	return fmt.Errorf("JWKS fetch failed after %d retries: %w", c.maxRetries, lastErr)
}

func (c *Cache) fetch(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("JWKS endpoint returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	var jwks JSONWebKeySet
	if err := json.Unmarshal(body, &jwks); err != nil {
		return fmt.Errorf("failed to parse JWKS: %w", err)
	}

	keyMap := make(map[string]*JSONWebKey)
	for i := range jwks.Keys {
		key := &jwks.Keys[i]
		if key.Kid != "" {
			keyMap[key.Kid] = key
		}
	}

	c.mu.Lock()
	c.keys = &jwks
	c.keyMap = keyMap
	c.lastUpdate = time.Now()
	c.mu.Unlock()

	c.logger.Info("JWKS cache updated", "keys_count", len(jwks.Keys))
	return nil
}

func (c *Cache) StartBackgroundRefresh(ctx context.Context) {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.mu.Unlock()

	go func() {
		ticker := time.NewTicker(c.ttl)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-c.stopCh:
				return
			case <-ticker.C:
				if err := c.Refresh(ctx); err != nil {
					c.logger.Warn("Background JWKS refresh failed", "error", err)
					go c.retryRefresh(ctx)
				}
			}
		}
	}()
}

func (c *Cache) retryRefresh(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(c.retryInterval):
		if err := c.Refresh(ctx); err != nil {
			c.logger.Warn("Retry JWKS refresh failed", "error", err)
		}
	}
}

func (c *Cache) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		close(c.stopCh)
		c.running = false
	}
}

func (c *Cache) LastUpdate() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastUpdate
}

func (c *Cache) KeyCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.keys == nil {
		return 0
	}
	return len(c.keys.Keys)
}
