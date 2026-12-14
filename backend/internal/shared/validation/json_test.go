package validation

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONRejectsUnsupportedAndTrailingDocuments(t *testing.T) {
	var dst map[string]string
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"a":"b"}{"c":"d"}`))
	req.Header.Set("Content-Type", "application/json")
	if err := DecodeJSON(req, &dst, 100); err == nil {
		t.Fatal("expected trailing JSON rejection")
	}
	req = httptest.NewRequest("POST", "/", strings.NewReader(`{"a":"b"}`))
	req.Header.Set("Content-Type", "text/plain")
	if err := DecodeJSON(req, &dst, 100); err == nil {
		t.Fatal("expected media type rejection")
	}
}
