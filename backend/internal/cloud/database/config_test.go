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
