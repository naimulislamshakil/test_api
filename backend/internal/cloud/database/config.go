package database

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Enabled                   bool
	URL                       string
	Environment               string
	MinConns                  int32
	MaxConns                  int32
	MaxConnLifetime           time.Duration
	MaxConnIdleTime           time.Duration
	HealthCheckPeriod         time.Duration
	ConnectionTimeout         time.Duration
	StartupTimeout            time.Duration
	TransactionCleanupTimeout time.Duration
}

func LoadConfig(getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	c := Config{
		Environment:               strings.ToLower(value(getenv, "APP_ENV", "development")),
		MinConns:                  1,
		MaxConns:                  4,
		MaxConnLifetime:           time.Hour,
		MaxConnIdleTime:           30 * time.Minute,
		HealthCheckPeriod:         30 * time.Second,
		ConnectionTimeout:         10 * time.Second,
		StartupTimeout:            10 * time.Second,
		TransactionCleanupTimeout: 5 * time.Second,
	}
	if raw := strings.TrimSpace(getenv("CLOUD_DATABASE_MIN_CONNS")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return Config{}, fmt.Errorf("CLOUD_DATABASE_MIN_CONNS must be an integer")
		}
		c.MinConns = int32(value)
	}
	if raw := strings.TrimSpace(getenv("CLOUD_DATABASE_MAX_CONNS")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return Config{}, fmt.Errorf("CLOUD_DATABASE_MAX_CONNS must be an integer")
		}
		c.MaxConns = int32(value)
	}
	for _, item := range []struct {
		key string
		dst *time.Duration
	}{
		{"CLOUD_DATABASE_MAX_CONN_LIFETIME", &c.MaxConnLifetime},
		{"CLOUD_DATABASE_MAX_CONN_IDLE_TIME", &c.MaxConnIdleTime},
		{"CLOUD_DATABASE_HEALTH_CHECK_PERIOD", &c.HealthCheckPeriod},
	} {
		if raw := strings.TrimSpace(getenv(item.key)); raw != "" {
			value, err := time.ParseDuration(raw)
			if err != nil {
				return Config{}, fmt.Errorf("%s must be a duration", item.key)
			}
			*item.dst = value
		}
	}
	c.URL = strings.TrimSpace(getenv("CLOUD_DATABASE_URL"))
	raw := strings.TrimSpace(getenv("CLOUD_DATABASE_ENABLED"))
	if raw == "" {
		c.Enabled = c.URL != ""
	} else {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("CLOUD_DATABASE_ENABLED must be a boolean")
		}
		c.Enabled = v
	}
	for _, item := range []struct {
		key string
		dst *time.Duration
	}{
		{"CLOUD_DATABASE_CONNECTION_TIMEOUT", &c.ConnectionTimeout},
		{"CLOUD_DATABASE_STARTUP_TIMEOUT", &c.StartupTimeout},
		{"CLOUD_DATABASE_TRANSACTION_CLEANUP_TIMEOUT", &c.TransactionCleanupTimeout},
	} {
		if raw := strings.TrimSpace(getenv(item.key)); raw != "" {
			value, err := time.ParseDuration(raw)
			if err != nil {
				return Config{}, fmt.Errorf("%s must be a duration", item.key)
			}
			*item.dst = value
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
	switch c.Environment {
	case "development", "test", "staging", "production":
	default:
		return fmt.Errorf("APP_ENV is unsupported")
	}
	if c.Environment == "production" && !c.Enabled {
		return fmt.Errorf("cloud database is required in production")
	}
	if c.Enabled {
		if c.URL == "" {
			return fmt.Errorf("cloud database URL is required when enabled")
		}
		parsed, err := url.Parse(c.URL)
		if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") || parsed.Host == "" {
			return fmt.Errorf("cloud database URL must use PostgreSQL")
		}
		query := parsed.Query()
		if len(query["sslmode"]) > 1 {
			return fmt.Errorf("database URL must not contain duplicate sslmode parameters")
		}
		if c.Environment == "production" && query.Get("sslmode") != "verify-full" {
			return fmt.Errorf("production cloud database requires sslmode=verify-full")
		}
	}
	if c.MinConns < 0 || c.MaxConns < 1 || c.MinConns > c.MaxConns {
		return fmt.Errorf("cloud database pool limits are invalid")
	}
	if c.MaxConnLifetime <= 0 || c.MaxConnIdleTime <= 0 || c.HealthCheckPeriod <= 0 || c.ConnectionTimeout <= 0 || c.StartupTimeout <= 0 || c.TransactionCleanupTimeout <= 0 {
		return fmt.Errorf("cloud database pool durations are invalid")
	}
	return nil
}
