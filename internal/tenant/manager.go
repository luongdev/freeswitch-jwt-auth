package tenant

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"fsauth/internal/config"
)

type Manager struct {
	configPath      string
	defaultProvider config.ProviderConfig
	overrides       map[string]config.TenantConfig
	mu              sync.RWMutex
}

type ResolvedTenant struct {
	ID        string
	Name      string
	Provider  config.ProviderConfig
	IsDefault bool
}

func NewManager(cfg *config.Config, configPath string) *Manager {
	m := &Manager{
		configPath:      configPath,
		defaultProvider: cfg.DefaultProvider,
		overrides:       make(map[string]config.TenantConfig),
	}

	for _, t := range cfg.TenantOverrides {
		m.overrides[t.ID] = t
	}

	return m
}

func (m *Manager) GetTenant(tenantID string) (*ResolvedTenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if override, ok := m.overrides[tenantID]; ok {
		return &ResolvedTenant{
			ID:        override.ID,
			Name:      override.Name,
			Provider:  override.Provider,
			IsDefault: false,
		}, nil
	}

	return &ResolvedTenant{
		ID:        tenantID,
		Name:      tenantID,
		Provider:  m.defaultProvider,
		IsDefault: true,
	}, nil
}

func (m *Manager) GetTenantByDomain(domain string) (*ResolvedTenant, error) {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid domain format")
	}
	tenantID := parts[0]
	return m.GetTenant(tenantID)
}

func (m *Manager) ReloadConfig() error {
	cfg, err := config.Load(m.configPath)
	if err != nil {
		return fmt.Errorf("failed to reload config: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.defaultProvider = cfg.DefaultProvider
	m.overrides = make(map[string]config.TenantConfig)
	for _, t := range cfg.TenantOverrides {
		m.overrides[t.ID] = t
	}

	return nil
}

func (m *Manager) WatchConfigReload() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGHUP)

	go func() {
		for range sigChan {
			if err := m.ReloadConfig(); err != nil {
				fmt.Fprintf(os.Stderr, "config reload failed: %v\n", err)
			}
		}
	}()
}

func (m *Manager) ListTenants() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tenants := make([]string, 0, len(m.overrides))
	for id := range m.overrides {
		tenants = append(tenants, id)
	}
	return tenants
}
