package apperror

import (
	"errors"
	"net/http"
	"testing"
)

func TestErrorMappingAndSafeFallback(t *testing.T) {
	if New(PayloadTooLarge, "PAYLOAD_TOO_LARGE", "too large").Status() != http.StatusRequestEntityTooLarge {
		t.Fatal("payload mapping failed")
	}
	fallback := From(errors.New("secret internal path"))
	if fallback.Code != "INTERNAL_ERROR" || fallback.Message == "secret internal path" {
		t.Fatalf("unsafe fallback: %+v", fallback)
	}
}
