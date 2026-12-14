// Package logging provides structured logging and centralized field redaction.
package logging

import (
	"io"
	"log/slog"
	"strings"
)

const Redacted = "[REDACTED]"

var sensitive = map[string]struct{}{"authorization": {}, "proxy-authorization": {}, "cookie": {}, "set-cookie": {}, "password": {}, "secret": {}, "token": {}, "access token": {}, "refresh token": {}, "api key": {}, "session token": {}, "ai provider key": {}, "client secret": {}, "private key": {}}

func normalized(key string) string {
	key = strings.ToLower(strings.TrimSpace(key))
	key = strings.NewReplacer("_", "", "-", "", " ", "").Replace(key)
	return key
}
func IsSensitive(key string) bool {
	key = normalized(key)
	for candidate := range sensitive {
		if normalized(candidate) == key {
			return true
		}
	}
	if _, ok := map[string]struct{}{"passwd": {}, "credentials": {}}[key]; ok {
		return true
	}
	return false
}
func Redact(key string, value any) any {
	if IsSensitive(key) {
		return Redacted
	}
	return value
}
func RedactAttrs(attrs ...slog.Attr) []slog.Attr {
	out := make([]slog.Attr, 0, len(attrs))
	for _, a := range attrs {
		if IsSensitive(a.Key) {
			out = append(out, slog.String(a.Key, Redacted))
			continue
		}
		if a.Value.Kind() == slog.KindGroup {
			out = append(out, slog.Attr{Key: a.Key, Value: slog.GroupValue(RedactAttrs(a.Value.Group()...)...)})
			continue
		}
		out = append(out, a)
	}
	return out
}

func replaceAttr(_ []string, a slog.Attr) slog.Attr {
	if IsSensitive(a.Key) {
		return slog.String(a.Key, Redacted)
	}
	return a
}

func New(level, format string, w io.Writer) *slog.Logger {
	var lv slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{Level: lv, ReplaceAttr: replaceAttr}
	if strings.EqualFold(format, "text") {
		return slog.New(slog.NewTextHandler(w, opts))
	}
	return slog.New(slog.NewJSONHandler(w, opts))
}
