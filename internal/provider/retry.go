package provider

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"fsauth/pkg/types"
)

type RetryProvider struct {
	provider   types.Provider
	maxRetries int
	baseDelay  time.Duration
	logger     *slog.Logger
}

type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	Logger     *slog.Logger
}

func NewRetryProvider(provider types.Provider, cfg RetryConfig) *RetryProvider {
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.BaseDelay == 0 {
		cfg.BaseDelay = time.Second
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	return &RetryProvider{
		provider:   provider,
		maxRetries: cfg.MaxRetries,
		baseDelay:  cfg.BaseDelay,
		logger:     cfg.Logger,
	}
}

func (r *RetryProvider) Type() types.ProviderType {
	return r.provider.Type()
}

func (r *RetryProvider) VerifyToken(ctx context.Context, token string) (*types.UserInfo, error) {
	var lastErr error

	for attempt := 0; attempt <= r.maxRetries; attempt++ {
		if attempt > 0 {
			delay := r.calculateDelay(attempt, lastErr)
			r.logger.Debug("Retrying VerifyToken", "attempt", attempt, "delay", delay)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		userInfo, err := r.provider.VerifyToken(ctx, token)
		if err == nil {
			return userInfo, nil
		}

		lastErr = err

		if !r.isRetryable(err) {
			return nil, err
		}

		r.logger.Warn("VerifyToken failed", "attempt", attempt, "error", err)
	}

	return nil, lastErr
}

func (r *RetryProvider) CreateToken(ctx context.Context, credentials map[string]any) (*types.TokenResponse, error) {
	var lastErr error

	for attempt := 0; attempt <= r.maxRetries; attempt++ {
		if attempt > 0 {
			delay := r.calculateDelay(attempt, lastErr)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		resp, err := r.provider.CreateToken(ctx, credentials)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		if !r.isRetryable(err) {
			return nil, err
		}

		r.logger.Warn("CreateToken failed", "attempt", attempt, "error", err)
	}

	return nil, lastErr
}

func (r *RetryProvider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	var lastErr error

	for attempt := 0; attempt <= r.maxRetries; attempt++ {
		if attempt > 0 {
			delay := r.calculateDelay(attempt, lastErr)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		resp, err := r.provider.RefreshToken(ctx, refreshToken)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		if !r.isRetryable(err) {
			return nil, err
		}

		r.logger.Warn("RefreshToken failed", "attempt", attempt, "error", err)
	}

	return nil, lastErr
}

func (r *RetryProvider) isRetryable(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return false
	}

	errStr := err.Error()
	if contains(errStr, "5") && (contains(errStr, "status 5") || contains(errStr, "500") || contains(errStr, "502") || contains(errStr, "503") || contains(errStr, "504")) {
		return true
	}

	if contains(errStr, "timeout") || contains(errStr, "connection refused") || contains(errStr, "no such host") {
		return true
	}

	return false
}

func (r *RetryProvider) isRateLimited(err error) bool {
	return contains(err.Error(), "429") || contains(err.Error(), "rate limit")
}

func (r *RetryProvider) calculateDelay(attempt int, err error) time.Duration {
	delay := r.baseDelay * time.Duration(1<<uint(attempt-1))

	if r.isRateLimited(err) {
		delay = delay * 2
	}

	maxDelay := 30 * time.Second
	if delay > maxDelay {
		delay = maxDelay
	}

	return delay
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && searchString(s, substr)))
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

var _ types.Provider = (*RetryProvider)(nil)

type HTTPError struct {
	StatusCode int
	Message    string
}

func (e *HTTPError) Error() string {
	return e.Message
}

func IsServerError(statusCode int) bool {
	return statusCode >= http.StatusInternalServerError
}

func IsRateLimitError(statusCode int) bool {
	return statusCode == http.StatusTooManyRequests
}
