package config

import "testing"

func TestLoadValidatesTrustedProxies(t *testing.T) {
	_, err := Load(func(key string) string {
		if key == "CLOUD_TRUSTED_PROXIES" {
			return "untrusted-value"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected trusted proxy validation error")
	}
}
