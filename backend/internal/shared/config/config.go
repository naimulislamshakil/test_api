// Package config contains validated, dependency-free runtime configuration.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultAppName = "api-testing-platform"
	DefaultEnv     = "development"
)

// Shared is configuration common to local and cloud runtimes.
type Shared struct {
	AppName             string
	Environment         string
	LogLevel            string
	LogFormat           string
	ReadHeaderTimeout   time.Duration
	ReadTimeout         time.Duration
	WriteTimeout        time.Duration
	IdleTimeout         time.Duration
	MaxRequestBodyBytes int64
	MaxHeaderBytes      int
	ShutdownTimeout     time.Duration
}

// LoadShared loads configuration from getenv and validates it deterministically.
func LoadShared(getenv func(string) string) (Shared, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	c := Shared{
		AppName:             value(getenv, "APP_NAME", DefaultAppName),
		Environment:         strings.ToLower(value(getenv, "APP_ENV", DefaultEnv)),
		LogLevel:            strings.ToLower(value(getenv, "APP_LOG_LEVEL", "info")),
		LogFormat:           strings.ToLower(value(getenv, "APP_LOG_FORMAT", "json")),
		ReadHeaderTimeout:   5 * time.Second,
		ReadTimeout:         10 * time.Second,
		WriteTimeout:        10 * time.Second,
		IdleTimeout:         60 * time.Second,
		MaxRequestBodyBytes: 1 << 20,
		MaxHeaderBytes:      1 << 20,
		ShutdownTimeout:     10 * time.Second,
	}
	var err error
	if c.ReadHeaderTimeout, err = duration(getenv, "HTTP_READ_HEADER_TIMEOUT", c.ReadHeaderTimeout); err != nil {
		return Shared{}, err
	}
	if c.ReadTimeout, err = duration(getenv, "HTTP_READ_TIMEOUT", c.ReadTimeout); err != nil {
		return Shared{}, err
	}
	if c.WriteTimeout, err = duration(getenv, "HTTP_WRITE_TIMEOUT", c.WriteTimeout); err != nil {
		return Shared{}, err
	}
	if c.IdleTimeout, err = duration(getenv, "HTTP_IDLE_TIMEOUT", c.IdleTimeout); err != nil {
		return Shared{}, err
	}
	if c.ShutdownTimeout, err = duration(getenv, "HTTP_SHUTDOWN_TIMEOUT", c.ShutdownTimeout); err != nil {
		return Shared{}, err
	}
	if c.MaxRequestBodyBytes, err = int64Value(getenv, "HTTP_MAX_BODY_BYTES", c.MaxRequestBodyBytes); err != nil {
		return Shared{}, err
	}
	if c.MaxHeaderBytes, err = intValue(getenv, "HTTP_MAX_HEADER_BYTES", c.MaxHeaderBytes); err != nil {
		return Shared{}, err
	}
	if err := c.Validate(); err != nil {
		return Shared{}, err
	}
	return c, nil
}

func value(getenv func(string) string, key, fallback string) string {
	if v := strings.TrimSpace(getenv(key)); v != "" {
		return v
	}
	return fallback
}

func duration(getenv func(string) string, key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(getenv(key))
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration", key)
	}
	return d, nil
}

func int64Value(getenv func(string) string, key string, fallback int64) (int64, error) {
	v := strings.TrimSpace(getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return n, nil
}

func intValue(getenv func(string) string, key string, fallback int) (int, error) {
	v := strings.TrimSpace(getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return n, nil
}

func (c Shared) Validate() error {
	if strings.TrimSpace(c.AppName) == "" {
		return fmt.Errorf("APP_NAME must not be empty")
	}
	switch c.Environment {
	case "development", "test", "staging", "production":
	default:
		return fmt.Errorf("APP_ENV has an unsupported value")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("APP_LOG_LEVEL has an unsupported value")
	}
	switch c.LogFormat {
	case "json", "text":
	default:
		return fmt.Errorf("APP_LOG_FORMAT has an unsupported value")
	}
	for name, d := range map[string]time.Duration{"HTTP_READ_HEADER_TIMEOUT": c.ReadHeaderTimeout, "HTTP_READ_TIMEOUT": c.ReadTimeout, "HTTP_WRITE_TIMEOUT": c.WriteTimeout, "HTTP_IDLE_TIMEOUT": c.IdleTimeout, "HTTP_SHUTDOWN_TIMEOUT": c.ShutdownTimeout} {
		if d <= 0 || d > 10*time.Minute {
			return fmt.Errorf("%s must be greater than zero and no more than ten minutes", name)
		}
	}
	if c.MaxRequestBodyBytes < 1 || c.MaxRequestBodyBytes > 64<<20 {
		return fmt.Errorf("HTTP_MAX_BODY_BYTES must be between 1 and 67108864")
	}
	if c.MaxHeaderBytes < 4<<10 || c.MaxHeaderBytes > 16<<20 {
		return fmt.Errorf("HTTP_MAX_HEADER_BYTES must be between 4096 and 16777216")
	}
	return nil
}

// ValidateTrustedProxies validates IP and CIDR entries without configuring trust.
func ValidateTrustedProxies(values []string) error {
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if net.ParseIP(v) == nil {
			if _, network, err := net.ParseCIDR(v); err != nil {
				return fmt.Errorf("invalid trusted proxy entry")
			} else if ones, _ := network.Mask.Size(); ones == 0 {
				return fmt.Errorf("catch-all trusted proxy is not allowed")
			}
		}
	}
	return nil
}
