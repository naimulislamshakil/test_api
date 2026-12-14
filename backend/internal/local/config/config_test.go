package config

import "testing"

func TestLoadRejectsNonLoopback(t *testing.T) {
	_, err := Load(func(key string) string {
		if key == "LOCAL_HTTP_HOST" {
			return "0.0.0.0"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected non-loopback rejection")
	}
}
func TestLoadAcceptsDynamicPort(t *testing.T) {
	c, err := Load(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if c.Host != "127.0.0.1" || c.Port != 0 {
		t.Fatalf("unexpected local config: %+v", c)
	}
}
func TestLoadRejectsInvalidBootstrapBoolean(t *testing.T) {
	_, err := Load(func(key string) string {
		if key == "LOCAL_BOOTSTRAP" {
			return "maybe"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected boolean validation error")
	}
}
