package server

import (
	"context"
	cloudconfig "example.invalid/api-testing-platform/backend/internal/cloud/config"
	sharedconfig "example.invalid/api-testing-platform/backend/internal/shared/config"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCloudDatabaseReadinessStartsFalse(t *testing.T) {
	common, _ := sharedconfig.LoadShared(func(string) string { return "" })
	app, err := NewWithReadiness(cloudconfig.Config{Shared: common, Host: "127.0.0.1", Port: 18082}, nil, func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	defer app.Listener.Close()
	if app.Readiness.Ready() {
		t.Fatal("database-dependent app started ready before its first check")
	}
}

func TestCloudHealthIsPublicAndSafe(t *testing.T) {
	common, _ := sharedconfig.LoadShared(func(string) string { return "" })
	app, err := New(cloudconfig.Config{Shared: common, Host: "127.0.0.1", Port: 18081}, nil)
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
	app.Readiness.SetReady(true)
	rec = httptest.NewRecorder()
	app.HTTP.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/health", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET" {
		t.Fatalf("unexpected 405 response: %d allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestCloudConstructorValidatesDirectConfig(t *testing.T) {
	common, _ := sharedconfig.LoadShared(func(string) string { return "" })
	_, err := New(cloudconfig.Config{Shared: common, Host: "0.0.0.0", Port: 0}, nil)
	if err == nil {
		t.Fatal("expected direct config validation failure")
	}
}
