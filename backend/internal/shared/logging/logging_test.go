package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactAttrs(t *testing.T) {
	attrs := RedactAttrs(slog.String("Authorization", "secret-token"), slog.Group("nested", slog.String("password", "pw")))
	var b bytes.Buffer
	New("info", "json", &b).LogAttrs(nil, slog.LevelInfo, "request", attrs...)
	if strings.Contains(b.String(), "secret-token") || strings.Contains(b.String(), "pw") {
		t.Fatalf("sensitive value leaked: %s", b.String())
	}
	if !strings.Contains(b.String(), Redacted) {
		t.Fatalf("redaction marker missing: %s", b.String())
	}
}

func TestLoggerAutomaticallyRedactsNestedAndVariantFields(t *testing.T) {
	variants := []string{"authorization", "proxy_authorization", "proxy-authorization", "set_cookie", "accessToken", "refreshToken", "apiKey", "sessionToken", "credentials", "PaSsWoRd"}
	for _, format := range []string{"json", "text"} {
		var b bytes.Buffer
		logger := New("debug", format, &b)
		logger.Info("safe message", "safe_field", "visible", "authorization", "sentinel-direct")
		logger.Error("error event", "secret", "sentinel-error")
		with := logger.With("token", "sentinel-with").WithGroup("nested")
		with.Info("group event", "apiKey", "sentinel-group", "safe", "readable")
		logger.LogAttrs(nil, slog.LevelInfo, "attrs", RedactAttrs(slog.String("private_key", "sentinel-attrs"))...)
		output := b.String()
		for _, sentinel := range []string{"sentinel-direct", "sentinel-error", "sentinel-with", "sentinel-group", "sentinel-attrs"} {
			if strings.Contains(output, sentinel) {
				t.Fatalf("%s output leaked %s: %s", format, sentinel, output)
			}
		}
		for _, key := range variants {
			logger.Info("variant", slog.String(key, "sentinel-variant"))
		}
		if strings.Contains(b.String(), "sentinel-variant") || !strings.Contains(b.String(), "visible") || !strings.Contains(b.String(), "readable") {
			t.Fatalf("redaction or safe field handling failed for %s: %s", format, b.String())
		}
	}
}
