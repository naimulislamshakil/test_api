package database

import "testing"

func TestLoadConfigDisabledWithoutPath(t *testing.T) {
	cfg, err := LoadConfig(func(string) string { return "" })
	if err != nil || cfg.Enabled {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestEnabledRequiresPath(t *testing.T) {
	_, err := LoadConfig(func(key string) string {
		if key == "LOCAL_DATABASE_ENABLED" {
			return "true"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected path validation error")
	}
}

func TestRejectsInvalidBusyTimeout(t *testing.T) {
	_, err := LoadConfig(func(key string) string {
		if key == "LOCAL_DATABASE_ENABLED" {
			return "true"
		}
		if key == "LOCAL_DATABASE_PATH" {
			return "database-data/local.sqlite3"
		}
		if key == "LOCAL_DATABASE_BUSY_TIMEOUT" {
			return "0"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected busy timeout error")
	}
}
