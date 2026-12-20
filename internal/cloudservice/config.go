package cloudservice

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

type Config struct {
	ListenAddr        string
	DatabaseURL       string
	SetupToken        string
	ProvisioningToken string
}

type LookupEnv func(string) (string, bool)

func LoadConfig(lookup LookupEnv) (Config, error) {
	cfg := Config{ListenAddr: "127.0.0.1:8081"}
	if value, ok := lookup("PHOTOBOOTH_CLOUD_LISTEN_ADDR"); ok && strings.TrimSpace(value) != "" {
		cfg.ListenAddr = strings.TrimSpace(value)
	}
	if _, _, err := net.SplitHostPort(cfg.ListenAddr); err != nil {
		return Config{}, fmt.Errorf("PHOTOBOOTH_CLOUD_LISTEN_ADDR must be host:port: %w", err)
	}
	value, ok := lookup("PHOTOBOOTH_CLOUD_DATABASE_URL")
	if !ok || strings.TrimSpace(value) == "" {
		return Config{}, fmt.Errorf("PHOTOBOOTH_CLOUD_DATABASE_URL is required")
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return Config{}, fmt.Errorf("PHOTOBOOTH_CLOUD_DATABASE_URL must be a valid postgres URL")
	}
	cfg.DatabaseURL = value
	cfg.SetupToken, _ = lookup("PHOTOBOOTH_CLOUD_SETUP_TOKEN")
	if cfg.SetupToken != "" && len(cfg.SetupToken) < 32 {
		return Config{}, fmt.Errorf("PHOTOBOOTH_CLOUD_SETUP_TOKEN must contain at least 32 characters")
	}
	cfg.ProvisioningToken, _ = lookup("PHOTOBOOTH_CLOUD_PROVISIONING_TOKEN")
	if cfg.ProvisioningToken != "" && len(cfg.ProvisioningToken) < 32 {
		return Config{}, fmt.Errorf("PHOTOBOOTH_CLOUD_PROVISIONING_TOKEN must contain at least 32 characters")
	}
	return cfg, nil
}
