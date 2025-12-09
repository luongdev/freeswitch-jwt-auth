package provider

import (
	"context"
	"errors"
	"fmt"

	"fsauth/pkg/types"
)

// FakeProvider is a simple mock provider for testing
type FakeProvider struct {
	users map[string]*types.UserInfo
}

// NewFakeProvider creates a new fake provider with test users
func NewFakeProvider() *FakeProvider {
	return &FakeProvider{
		users: map[string]*types.UserInfo{
			"test-token-1001": {
				UserID:    "user1",
				Extension: "1001",
				Email:     "user1@example.com",
				Name:      "Test User 1",
				Claims: map[string]interface{}{
					"sub": "user1",
					"ext": "1001",
				},
			},
			"test-token-1002": {
				UserID:    "user2",
				Extension: "1002",
				Email:     "user2@example.com",
				Name:      "Test User 2",
				Claims: map[string]interface{}{
					"sub": "user2",
					"ext": "1002",
				},
			},
			"test-token-no-ext": {
				UserID: "user3",
				Email:  "user3@example.com",
				Name:   "Test User 3 (No Extension)",
				Claims: map[string]interface{}{
					"sub": "user3",
				},
			},
		},
	}
}

// VerifyToken validates a fake token and returns user info
func (f *FakeProvider) VerifyToken(ctx context.Context, token string) (*types.UserInfo, error) {
	if token == "" {
		return nil, errors.New("empty token")
	}

	if token == "invalid-token" {
		return nil, errors.New("invalid token")
	}

	user, exists := f.users[token]
	if !exists {
		return nil, fmt.Errorf("token not found: %s", token)
	}

	// Return a copy to avoid modification
	return &types.UserInfo{
		UserID:    user.UserID,
		Extension: user.Extension,
		Email:     user.Email,
		Name:      user.Name,
		Claims:    user.Claims,
	}, nil
}

// CreateToken creates a fake token (not implemented for now)
func (f *FakeProvider) CreateToken(ctx context.Context, credentials map[string]interface{}) (*types.TokenResponse, error) {
	return nil, errors.New("not implemented")
}

// RefreshToken refreshes a fake token (not implemented for now)
func (f *FakeProvider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	return nil, errors.New("not implemented")
}

// Type returns the provider type
func (f *FakeProvider) Type() types.ProviderType {
	return "fake"
}
