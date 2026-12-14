package config

import (
	shared "example.invalid/api-testing-platform/backend/internal/shared/config"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Shared         shared.Shared
	Host           string
	Port           int
	TrustedProxies []string
}

func Load(getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	common, err := shared.LoadShared(getenv)
	if err != nil {
		return Config{}, err
	}
	c := Config{Shared: common, Host: value(getenv, "CLOUD_HTTP_HOST", "127.0.0.1"), Port: 8080, TrustedProxies: split(getenv("CLOUD_TRUSTED_PROXIES"))}
	if raw := strings.TrimSpace(getenv("CLOUD_HTTP_PORT")); raw != "" {
		c.Port, err = strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("CLOUD_HTTP_PORT must be an integer")
		}
	}
	if err := c.Validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}
func value(getenv func(string) string, key, fallback string) string {
	if v := strings.TrimSpace(getenv(key)); v != "" {
		return v
	}
	return fallback
}
func split(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return strings.Split(v, ",")
}
func (c Config) Validate() error {
	if err := c.Shared.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(c.Host) == "" {
		return fmt.Errorf("CLOUD_HTTP_HOST must not be empty")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("CLOUD_HTTP_PORT must be between 1 and 65535")
	}
	return shared.ValidateTrustedProxies(c.TrustedProxies)
}
