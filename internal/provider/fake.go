package provider

import (
	"context"
	"errors"
	"fmt"

	"fsauth/pkg/types"
)

type FakeProvider struct {
	users map[string]*types.UserInfo
}

func NewFakeProvider() *FakeProvider {
	return &FakeProvider{
		users: map[string]*types.UserInfo{
			"test-token-1001": {
				UserID:    "user1",
				Extension: "1001",
				Name:      "Test User 1",
				Claims: map[string]any{
					"sub": "user1",
					"ext": "1001",
				},
			},
			"test-token-1002": {
				UserID:    "user2",
				Extension: "1002",
				Name:      "Test User 2",
				Claims: map[string]any{
					"sub": "user2",
					"ext": "1002",
				},
			},
		},
	}
}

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
	}: %s", token)
	}

	return &types.UserInfo{
		UserID:    user.UserID,
		Extension: user.Extension,
		Email:     user.Email,
		Name:      user.Name,
		Claims:    user.Claims,
	}, nil
}

func (f *FakeProvider) CreateToken(ctx context.Context, credentials map[string
func (f *FakeProvider) CreateToken(ctx context.Context, credentials map[string]interface{}) (*types.TokenResponse, error) {
	return nil, errors.New("not implemented")
}

// RefreshToken refreshes a fake token (not implemented for now)
func (f *FakeProvider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	return nil, errors.New("not implemented")
}*types.TokenResponse, error) {
	return nil, errors.New("not implemented")
}

func (f *FakeProvider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	return nil, errors.New("not imented")
}

func (f *FakeProvider) Type() types.ProviderType {
	return "fake"
}