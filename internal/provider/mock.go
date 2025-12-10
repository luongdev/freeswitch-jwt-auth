package provider

import (
	"context"
	"errors"
	"fmt"

	"fsauth/pkg/types"
)

type MockProvider struct {
	users map[string]*types.UserInfo
}

func NewMockProvider() *MockProvider {
	return &MockProvider{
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
			"test-token-no-ext": {
				UserID: "user3",
				Name:   "Test User 3",
				Claims: map[string]any{
					"sub": "user3",
				},
			},
		},
	}
}

func (m *MockProvider) VerifyToken(ctx context.Context, token string) (*types.UserInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if token == "" {
		return nil, errors.New("empty token")
	}

	if token == "invalid-token" {
		return nil, errors.New("invalid token")
	}

	user, exists := m.users[token]
	if !exists {
		return nil, fmt.Errorf("token not found: %s", token)
	}

	return &types.UserInfo{
		UserID:    user.UserID,
		Extension: user.Extension,
		Name:      user.Name,
		Claims:    user.Claims,
	}, nil
}

func (m *MockProvider) CreateToken(ctx context.Context, credentials map[string]any) (*types.TokenResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, errors.New("not implemented")
}

func (m *MockProvider) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, errors.New("not implemented")
}

func (m *MockProvider) Type() types.ProviderType {
	return "mock"
}
