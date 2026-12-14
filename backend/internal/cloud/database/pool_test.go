package database

import (
	"context"
	"crypto/x509"
	"errors"
	"testing"
	"time"
)

func TestTLSVerificationClassificationIsSafeAndSpecific(t *testing.T) {
	if !isTLSVerificationFailure(&x509.HostnameError{Host: "db.example.invalid"}) {
		t.Fatal("hostname verification failure was not classified")
	}
	if errors.Is(ErrTLSVerification, context.Canceled) {
		t.Fatal("TLS sentinel unexpectedly aliases context cancellation")
	}
}

func TestOpenPoolDisabledReturnsNil(t *testing.T) {
	cfg, err := LoadConfig(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	pool, err := OpenPool(context.Background(), cfg)
	if err != nil || pool != nil {
		t.Fatalf("pool=%v err=%v", pool, err)
	}
}

func TestOpenPoolRejectsMalformedAndUnreachableEndpoints(t *testing.T) {
	base := Config{Enabled: true, Environment: "test", MinConns: 1, MaxConns: 1, MaxConnLifetime: time.Second, MaxConnIdleTime: time.Second, HealthCheckPeriod: time.Second, ConnectionTimeout: 20 * time.Millisecond, StartupTimeout: 20 * time.Millisecond, TransactionCleanupTimeout: time.Second}
	for name, raw := range map[string]string{
		"malformed":   "not-a-postgres-url",
		"unreachable": "postgres://user:pass@127.0.0.1:1/app?sslmode=disable",
	} {
		t.Run(name, func(t *testing.T) {
			cfg := base
			cfg.URL = raw
			pool, err := OpenPool(context.Background(), cfg)
			if err == nil {
				if pool != nil {
					pool.Close()
				}
				t.Fatal("expected pool initialization failure")
			}
			if pool != nil {
				pool.Close()
				t.Fatal("failed pool must be closed")
			}
		})
	}
}

func TestHealthCheckRejectsNilPool(t *testing.T) {
	if err := HealthCheck(context.Background(), nil); err == nil {
		t.Fatal("expected disabled database error")
	}
}

func TestWithTransactionConfiguredRejectsInvalidCleanupTimeout(t *testing.T) {
	if err := WithTransactionConfigured(context.Background(), nil, Config{}, nil); err == nil {
		t.Fatal("expected invalid cleanup timeout")
	}
}
