package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadSharedDefaultsAndOverrides(t *testing.T) {
	env := map[string]string{"APP_ENV": "test", "HTTP_READ_TIMEOUT": "2s", "HTTP_MAX_BODY_BYTES": "2048"}
	c, err := LoadShared(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if c.Environment != "test" || c.ReadTimeout != 2*time.Second || c.MaxRequestBodyBytes != 2048 {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestLoadSharedRejectsUnsafeValues(t *testing.T) {
	for key, value := range map[string]string{"APP_ENV": "unknown", "HTTP_READ_TIMEOUT": "-1s", "HTTP_MAX_BODY_BYTES": "0"} {
		_, err := LoadShared(func(k string) string {
			if k == key {
				return value
			}
			return ""
		})
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Fatalf("%s: expected validation error, got %v", key, err)
		}
	}
}

func TestValidateTrustedProxies(t *testing.T) {
	if err := ValidateTrustedProxies([]string{"127.0.0.1", "10.0.0.0/8"}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTrustedProxies([]string{"not-an-ip"}); err == nil {
		t.Fatal("expected invalid proxy error")
	}
}
