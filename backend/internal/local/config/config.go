package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	shared "example.invalid/api-testing-platform/backend/internal/shared/config"
)

type Config struct {
	Shared           shared.Shared
	Host             string
	Port             int
	Bootstrap        bool
	BootstrapVersion string
}

func Load(getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	common, err := shared.LoadShared(getenv)
	if err != nil {
		return Config{}, err
	}
	rawBootstrap := strings.TrimSpace(getenv("LOCAL_BOOTSTRAP"))
	bootstrap := false
	if rawBootstrap != "" {
		switch strings.ToLower(rawBootstrap) {
		case "true", "1":
			bootstrap = true
		case "false", "0":
		default:
			return Config{}, fmt.Errorf("LOCAL_BOOTSTRAP must be a boolean")
		}
	}
	c := Config{Shared: common, Host: value(getenv, "LOCAL_HTTP_HOST", "127.0.0.1"), Port: 0, Bootstrap: bootstrap, BootstrapVersion: "1"}
	if raw := strings.TrimSpace(getenv("LOCAL_HTTP_PORT")); raw != "" {
		c.Port, err = strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("LOCAL_HTTP_PORT must be an integer")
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
func (c Config) Validate() error {
	if err := c.Shared.Validate(); err != nil {
		return err
	}
	if c.Host != "127.0.0.1" {
		return fmt.Errorf("LOCAL_HTTP_HOST must be exactly 127.0.0.1")
	}
	if c.Port < 0 || c.Port > 65535 {
		return fmt.Errorf("LOCAL_HTTP_PORT must be between 0 and 65535")
	}
	return nil
}
