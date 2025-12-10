package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"fsauth/internal/config"

	"github.com/spf13/cobra"
)

var (
	checkConfigPath string
	endpoint        string
	configKey       string
	configValue     string
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configuration management commands",
	Long:  "Commands for checking, reloading, and setting configuration",
}

var configCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate config file syntax and semantics",
	Long:  "Check if the config file is valid YAML and contains all required fields",
	Run:   runConfigCheck,
}

var configReloadCmd = &cobra.Command{
	Use:   "reload",
	Short: "Reload config on running service",
	Long:  "Send reload signal to running Auth Service via API",
	Run:   runConfigReload,
}

var configSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set config value at runtime",
	Long:  "Set a specific config value on running Auth Service via API",
	Run:   runConfigSet,
}

func init() {
	configCheckCmd.Flags().StringVarP(&checkConfigPath, "config", "c", "", "Path to config file to check")
	configCheckCmd.MarkFlagRequired("config")

	configReloadCmd.Flags().StringVarP(&endpoint, "endpoint", "e", "http://localhost:8080", "Auth Service endpoint")

	configSetCmd.Flags().StringVarP(&endpoint, "endpoint", "e", "http://localhost:8080", "Auth Service endpoint")
	configSetCmd.Flags().StringVarP(&configKey, "key", "k", "", "Config key to set (e.g., debug.enabled, log.level)")
	configSetCmd.Flags().StringVarP(&configValue, "value", "v", "", "Config value to set")
	configSetCmd.MarkFlagRequired("key")
	configSetCmd.MarkFlagRequired("value")

	configCmd.AddCommand(configCheckCmd)
	configCmd.AddCommand(configReloadCmd)
	configCmd.AddCommand(configSetCmd)
}

func runConfigCheck(cmd *cobra.Command, args []string) {
	fmt.Printf("Checking config file: %s\n", checkConfigPath)

	if _, err := os.Stat(checkConfigPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: config file not found: %s\n", checkConfigPath)
		os.Exit(1)
	}

	cfg, err := config.Load(checkConfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid config: %v\n", err)
		os.Exit(1)
	}

	if err := validateConfig(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: config validation failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Config file is valid")
}

func validateConfig(cfg *config.Config) error {
	if cfg.Server.Port == 0 {
		return fmt.Errorf("server.port is required")
	}

	if cfg.DefaultProvider.Type == "" {
		return fmt.Errorf("default_provider.type is required")
	}

	validTypes := map[string]bool{"oidc": true, "oauth2": true, "custom": true, "mock": true}
	if !validTypes[cfg.DefaultProvider.Type] {
		return fmt.Errorf("default_provider.type must be one of: oidc, oauth2, custom, mock")
	}

	switch cfg.DefaultProvider.Type {
	case "oidc":
		if cfg.DefaultProvider.IssuerURL == "" {
			return fmt.Errorf("default_provider.issuer_url is required for OIDC provider")
		}
		if cfg.DefaultProvider.ClientID == "" {
			return fmt.Errorf("default_provider.client_id is required for OIDC provider")
		}
	case "oauth2":
		if cfg.DefaultProvider.JWKSURL == "" && cfg.DefaultProvider.IntrospectionURL == "" {
			return fmt.Errorf("default_provider.jwks_url or introspection_url is required for OAuth2 provider")
		}
	case "custom":
		if cfg.DefaultProvider.VerifyTokenURL == "" {
			return fmt.Errorf("default_provider.verify_token_url is required for Custom provider")
		}
	}

	for i, t := range cfg.TenantOverrides {
		if t.ID == "" {
			return fmt.Errorf("tenant_overrides[%d].id is required", i)
		}
		if t.Provider.Type == "" {
			return fmt.Errorf("tenant_overrides[%d].provider.type is required", i)
		}
		if !validTypes[t.Provider.Type] {
			return fmt.Errorf("tenant_overrides[%d].provider.type must be one of: oidc, oauth2, custom, mock", i)
		}
	}

	return nil
}

func runConfigReload(cmd *cobra.Command, args []string) {
	url := fmt.Sprintf("%s/admin/config/reload", endpoint)
	fmt.Printf("Reloading config on %s\n", endpoint)

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to connect to service: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Error: reload failed (status %d): %s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}

	fmt.Println("Config reloaded successfully")
}

func runConfigSet(cmd *cobra.Command, args []string) {
	url := fmt.Sprintf("%s/admin/config/%s", endpoint, configKey)
	fmt.Printf("Setting %s=%s on %s\n", configKey, configValue, endpoint)

	payload := map[string]string{"value": configValue}
	jsonData, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create request: %v\n", err)
		os.Exit(1)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to connect to service: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Error: set config failed (status %d): %s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}

	fmt.Printf("Config %s set successfully\n", configKey)
}
