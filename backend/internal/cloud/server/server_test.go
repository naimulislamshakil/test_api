package server

import (
	cloudconfig "example.invalid/api-testing-platform/backend/internal/cloud/config"
	sharedconfig "example.invalid/api-testing-platform/backend/internal/shared/config"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCloudHealthIsPublicAndSafe(t *testing.T) {
	common, _ := sharedconfig.LoadShared(func(string) string { return "" })
	app, err := New(cloudconfig.Config{Shared: common, Host: "127.0.0.1", Port: 0}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Listener.Close()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	app.HTTP.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security header missing")
	}
	app.Readiness.SetReady(false)
	rec = httptest.NewRecorder()
	app.HTTP.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/ready", nil))
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("unexpected not-ready response: %d %q", rec.Code, rec.Body.String())
	}
}
