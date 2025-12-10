package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server          ServerConfig    `yaml:"server"`
	Debug           DebugConfig     `yaml:"debug"`
	DefaultProvider ProviderConfig  `yaml:"default_provider"`
	TenantOverrides []TenantConfig  `yaml:"tenant_overrides"`
	RateLimiting    RateLimitConfig `yaml:"rate_limiting"`
	Logging         LoggingConfig   `yaml:"logging"`
	Metrics         MetricsConfig   `yaml:"metrics"`
}

type ServerConfig struct {
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

type DebugConfig struct {
	Enabled bool `yaml:"enabled"`
}

type ProviderConfig struct {
	Type             string            `yaml:"type"`
	IssuerURL        string            `yaml:"issuer_url"`
	ClientID         string            `yaml:"client_id"`
	ClientSecret     string            `yaml:"client_secret"`
	JWKSURL          string            `yaml:"jwks_url"`
	JWKSCacheTTL     int               `yaml:"jwks_cache_ttl"`
	IntrospectionURL string            `yaml:"introspection_url"`
	TokenURL         string            `yaml:"token_url"`
	VerifyTokenURL   string            `yaml:"verify_token_url"`
	CreateTokenURL   string            `yaml:"create_token_url"`
	GetUserInfoURL   string            `yaml:"get_userinfo_url"`
	Timeout          time.Duration     `yaml:"timeout"`
	AuthMethod       string            `yaml:"auth_method"`
	AuthCredentials  map[string]string `yaml:"auth_credentials"`
}

type TenantConfig struct {
	ID       string         `yaml:"id"`
	Name     string         `yaml:"name"`
	Provider ProviderConfig `yaml:"provider"`
}

type RateLimitConfig struct {
	Enabled           bool `yaml:"enabled"`
	RequestsPerMinute int  `yaml:"requests_per_minute"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type MetricsConfig struct {
	Enabled bool   `yaml:"enabled"`
	Path    string `yaml:"path"`
}

func expandEnvWithDefaults(s string) string {
	return os.Expand(s, func(key string) string {
		if idx := len(key) - 1; idx > 0 {
			for i := 0; i < len(key); i++ {
				if key[i] == ':' && i+1 < len(key) && key[i+1] == '-' {
					envKey := key[:i]
					defaultVal := key[i+2:]
					if val := os.Getenv(envKey); val != "" {
						return val
					}
					return defaultVal
				}
			}
		}
		return os.Getenv(key)
	})
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	data = []byte(expandEnvWithDefaults(string(data)))

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	cfg.ApplyDefaults()

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.DefaultProvider.Type == "" {
		return fmt.Errorf("default_provider.type is required")
	}

	switch c.DefaultProvider.Type {
	case "oidc":
		if c.DefaultProvider.IssuerURL == "" {
			return fmt.Errorf("default_provider.issuer_url is required for OIDC")
		}
	case "oauth2":
		if c.DefaultProvider.JWKSURL == "" && c.DefaultProvider.IntrospectionURL == "" {
			return fmt.Errorf("default_provider requires jwks_url or introspection_url for OAuth2")
		}
	case "custom":
		if c.DefaultProvider.VerifyTokenURL == "" {
			return fmt.Errorf("default_provider.verify_token_url is required for Custom API")
		}
	case "mock":
	default:
		return fmt.Errorf("invalid provider type: %s", c.DefaultProvider.Type)
	}

	for i, tenant := range c.TenantOverrides {
		if tenant.ID == "" {
			return fmt.Errorf("tenant_overrides[%d].id is required", i)
		}
		if tenant.Provider.Type == "" {
			return fmt.Errorf("tenant_overrides[%d].provider.type is required", i)
		}
	}

	return nil
}

func (c *Config) ApplyDefaults() {
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 10 * time.Second
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 10 * time.Second
	}
	if c.DefaultProvider.JWKSCacheTTL == 0 {
		c.DefaultProvider.JWKSCacheTTL = 3600
	}
	if c.DefaultProvider.Timeout == 0 {
		c.DefaultProvider.Timeout = 5 * time.Second
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "json"
	}
	if c.Metrics.Path == "" {
		c.Metrics.Path = "/metrics"
	}
}
