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

func TestConfigRejectsInvalidBooleanAndInteger(t *testing.T) {
	for key, value := range map[string]string{
		"LOCAL_DATABASE_ENABLED":      "not-bool",
		"LOCAL_DATABASE_BUSY_TIMEOUT": "not-int",
	} {
		_, err := LoadConfig(func(candidate string) string {
			if candidate == key {
				return value
			}
			if candidate == "LOCAL_DATABASE_ENABLED" {
				return "true"
			}
			if candidate == "LOCAL_DATABASE_PATH" {
				return "database-data/local.sqlite3"
			}
			return ""
		})
		if err == nil {
			t.Fatalf("expected %s=%q to be rejected", key, value)
		}
	}
}

func TestConfigValidationBoundaries(t *testing.T) {
	if err := (Config{}).Validate(); err != nil {
		t.Fatalf("disabled config should be valid: %v", err)
	}
	valid := Config{Enabled: true, Root: "root", Path: "root/local.sqlite3", BusyTimeout: 1}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*Config){
		"missing path":     func(c *Config) { c.Path = "" },
		"missing root":     func(c *Config) { c.Root = "" },
		"zero timeout":     func(c *Config) { c.BusyTimeout = 0 },
		"negative timeout": func(c *Config) { c.BusyTimeout = -1 },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := valid
			mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatal("expected invalid configuration")
			}
		})
	}
}
