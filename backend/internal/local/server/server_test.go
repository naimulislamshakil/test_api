package server

import (
	"bytes"
	"context"
	localconfig "example.invalid/api-testing-platform/backend/internal/local/config"
	sharedconfig "example.invalid/api-testing-platform/backend/internal/shared/config"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testConfig() localconfig.Config {
	common, _ := sharedconfig.LoadShared(func(string) string { return "" })
	return localconfig.Config{Shared: common, Host: "127.0.0.1", Port: 0, BootstrapVersion: "1"}
}

func TestLocalRuntimeAuthAndHealth(t *testing.T) {
	app, err := New(testConfig(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Listener.Close()
	go app.Serve()
	time.Sleep(10 * time.Millisecond)
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/health", nil)
	req.Host = app.Address()
	rec := httptest.NewRecorder()
	app.HTTP.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("without token: got %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/health", nil)
	req.Host = app.Address()
	req.Header.Set("Authorization", "Bearer "+app.Token)
	rec = httptest.NewRecorder()
	app.HTTP.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("with token: got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestLocalLoopbackListenerServesAuthenticatedRequest(t *testing.T) {
	app, err := New(testConfig(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer app.HTTP.Close()
	go app.Serve()
	req, err := http.NewRequest(http.MethodGet, "http://"+app.Address()+"/api/v1/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+app.Token)
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Request-ID") == "" {
		t.Fatalf("unexpected runtime response: %d headers=%v", resp.StatusCode, resp.Header)
	}
}

func TestLocalRunReturnsUnexpectedServeFailure(t *testing.T) {
	app, err := New(testConfig(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err = app.Run(ctx, time.Second)
	if err == nil {
		t.Fatal("expected serve failure")
	}
	if app.Readiness.Ready() {
		t.Fatal("failed runtime remained ready")
	}
}

func TestLocalShutdownTransitionsReadiness(t *testing.T) {
	app, err := New(testConfig(), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, time.Second) }()
	time.Sleep(10 * time.Millisecond)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if app.Readiness.Ready() {
		t.Fatal("expected not ready")
	}
}
