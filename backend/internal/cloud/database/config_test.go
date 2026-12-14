package database

import "testing"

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
