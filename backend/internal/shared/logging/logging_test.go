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
