package provider

import (
	"fmt"
	"log/slog"
	"sync"

	"fsauth/internal/config"
	"fsauth/internal/tenant"
	"fsauth/pkg/types"
)

type Manager struct {
	tenantManager   *tenant.Manager
	providers       map[string]types.Provider
	defaultProvider types.Provider
	logger          *slog.Logger
	mu              sync.RWMutex
}

func NewManager(tenantManager *tenant.Manager, defaultProvider types.Provider, logger *slog.Logger) *Manager {
	return &Manager{
		tenantManager:   tenantManager,
		providers:       make(map[string]types.Provider),
		defaultProvider: defaultProvider,
		logger:          logger,
	}
}

func (m *Manager) GetProvider(tenantID string) (types.Provider, error) {
	m.mu.RLock()
	if p, ok := m.providers[tenantID]; ok {
		m.mu.RUnlock()
		return p, nil
	}
	m.mu.RUnlock()

	resolved, err := m.tenantManager.GetTenant(tenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	if resolved.IsDefault {
		return m.defaultProvider, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if p, ok := m.providers[tenantID]; ok {
		return p, nil
	}

	p, err := NewFromConfig(resolved.Provider, m.logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create provider for tenant %s: %w", tenantID, err)
	}

	m.providers[tenantID] = p
	m.logger.Info("Created provider for tenant", "tenant", tenantID, "type", resolved.Provider.Type)

	return p, nil
}

func (m *Manager) GetDefaultProvider() types.Provider {
	return m.defaultProvider
}

func (m *Manager) ReloadProviders() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.providers = make(map[string]types.Provider)
	m.logger.Info("Cleared provider cache")

	return nil
}

func InitializeDefaultProvider(cfg config.ProviderConfig, logger *slog.Logger) (types.Provider, error) {
	return NewFromConfig(cfg, logger)
}
