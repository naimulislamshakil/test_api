package database

import (
	"testing"
	"time"
)

func TestLoadConfigDefaultsDisabled(t *testing.T) {
	cfg, err := LoadConfig(func(string) string { return "" })
	if err != nil || cfg.Enabled {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestProductionRequiresVerifiedTLS(t *testing.T) {
	_, err := LoadConfig(func(key string) string {
		values := map[string]string{
			"APP_ENV":                "production",
			"CLOUD_DATABASE_ENABLED": "true",
			"CLOUD_DATABASE_URL":     "postgres://user:pass@db/app?sslmode=require",
		}
		return values[key]
	})
	if err == nil {
		t.Fatal("expected production TLS validation error")
	}
}

func TestEnabledRequiresPostgresURL(t *testing.T) {
	_, err := LoadConfig(func(key string) string {
		if key == "CLOUD_DATABASE_ENABLED" {
			return "true"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected URL validation error")
	}
}

func TestProductionVerifiedTLSAndPoolBounds(t *testing.T) {
	cfg, err := LoadConfig(func(key string) string {
		values := map[string]string{
			"APP_ENV":                           "production",
			"CLOUD_DATABASE_ENABLED":            "true",
			"CLOUD_DATABASE_URL":                "postgres://user:pass@db/app?sslmode=verify-full",
			"CLOUD_DATABASE_CONNECTION_TIMEOUT": "2s",
		}
		return values[key]
	})
	if err != nil || !cfg.Enabled || cfg.ConnectionTimeout != 2*time.Second {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestRejectsInvalidDurationAndPool(t *testing.T) {
	_, err := LoadConfig(func(key string) string {
		if key == "CLOUD_DATABASE_CONNECTION_TIMEOUT" {
			return "not-a-duration"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected duration error")
	}
	cfg := Config{MinConns: 2, MaxConns: 1, MaxConnLifetime: time.Second, MaxConnIdleTime: time.Second, HealthCheckPeriod: time.Second, ConnectionTimeout: time.Second, StartupTimeout: time.Second, TransactionCleanupTimeout: time.Second}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected pool bounds error")
	}
}

func TestConfigRejectsInvalidEnvironmentAndBoolean(t *testing.T) {
	for key, value := range map[string]string{
		"APP_ENV":                "unknown",
		"CLOUD_DATABASE_ENABLED": "not-bool",
	} {
		_, err := LoadConfig(func(candidate string) string {
			if candidate == key {
				return value
			}
			return ""
		})
		if err == nil {
			t.Fatalf("expected %s=%q to be rejected", key, value)
		}
	}
}

func TestConfigRejectsMalformedURLsAndDuplicateTLSParameters(t *testing.T) {
	cases := []string{
		"http://user:pass@db/app",
		"postgres://user:pass@db:not-a-port/app",
		"postgres://user:pass@db/app?sslmode=verify-full&sslmode=disable",
	}
	for _, raw := range cases {
		_, err := LoadConfig(func(key string) string {
			if key == "CLOUD_DATABASE_ENABLED" {
				return "true"
			}
			if key == "CLOUD_DATABASE_URL" {
				return raw
			}
			return ""
		})
		if err == nil {
			t.Fatalf("expected URL %q to be rejected", raw)
		}
	}
}

func TestConfigRejectsProductionDisabledAndInvalidBounds(t *testing.T) {
	_, err := LoadConfig(func(key string) string {
		if key == "APP_ENV" {
			return "production"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected production database requirement")
	}
	base := Config{Enabled: true, URL: "postgres://u:p@db/app", Environment: "test", MinConns: 0, MaxConns: 1, MaxConnLifetime: time.Second, MaxConnIdleTime: time.Second, HealthCheckPeriod: time.Second, ConnectionTimeout: time.Second, StartupTimeout: time.Second, TransactionCleanupTimeout: time.Second}
	for name, mutate := range map[string]func(*Config){
		"max connections":    func(c *Config) { c.MaxConns = 0 },
		"negative minimum":   func(c *Config) { c.MinConns = -1 },
		"zero lifetime":      func(c *Config) { c.MaxConnLifetime = 0 },
		"zero idle":          func(c *Config) { c.MaxConnIdleTime = 0 },
		"zero health period": func(c *Config) { c.HealthCheckPeriod = 0 },
		"zero startup":       func(c *Config) { c.StartupTimeout = 0 },
		"zero cleanup":       func(c *Config) { c.TransactionCleanupTimeout = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := base
			mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatal("expected invalid configuration")
			}
		})
	}
}
