//go:build integration

package database

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPostgresNativeTLS(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_TLS_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_TLS_URL is required for native TLS verification")
	}
	cfg := integrationConfig(url)
	cfg.Environment = "production"
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := OpenPool(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var ssl bool
	var version, user string
	if err := pool.QueryRow(ctx, `SELECT ssl, COALESCE(version, ''), current_user FROM pg_stat_ssl WHERE pid = pg_backend_pid()`).Scan(&ssl, &version, &user); err != nil {
		t.Fatal(err)
	}
	if !ssl || (version != "TLSv1.2" && version != "TLSv1.3") {
		t.Fatalf("unexpected negotiated TLS state: ssl=%v version=%q", ssl, version)
	}
	if user != "api_runtime" {
		t.Fatalf("unexpected runtime identity: %q", user)
	}

	for name, rejectedURL := range map[string]string{
		"untrusted CA":      os.Getenv("TEST_DATABASE_TLS_UNTRUSTED_URL"),
		"hostname mismatch": os.Getenv("TEST_DATABASE_TLS_BAD_HOST_URL"),
	} {
		t.Run(name, func(t *testing.T) {
			if rejectedURL == "" {
				t.Fatal("required negative TLS URL is missing")
			}
			negative := integrationConfig(rejectedURL)
			negative.Environment = "production"
			negative.StartupTimeout = 2 * time.Second
			pool, err := OpenPool(ctx, negative)
			if err == nil {
				t.Cleanup(pool.Close)
				t.Fatal("invalid TLS connection unexpectedly succeeded")
			}
			if !errors.Is(err, ErrTLSVerification) {
				t.Fatalf("TLS rejection was not certificate verification failure: %v", err)
			}
			if strings.Contains(err.Error(), "change-me") || strings.Contains(err.Error(), "sslrootcert") {
				t.Fatalf("TLS error leaked sensitive configuration: %v", err)
			}
		})
	}
}

func integrationConfig(url string) Config {
	return Config{Enabled: true, URL: url, Environment: "development", MinConns: 1, MaxConns: 2, MaxConnLifetime: time.Minute, MaxConnIdleTime: time.Minute, HealthCheckPeriod: time.Second, ConnectionTimeout: 5 * time.Second, StartupTimeout: 10 * time.Second, TransactionCleanupTimeout: 5 * time.Second}
}
