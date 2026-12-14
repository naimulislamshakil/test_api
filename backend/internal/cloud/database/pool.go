package database

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrTLSVerification identifies a rejected TLS certificate or protocol without
// exposing connection strings, credentials, or low-level driver diagnostics.
var ErrTLSVerification = errors.New("database TLS verification failed")

func isTLSVerificationFailure(err error) bool {
	var unknownAuthority *x509.UnknownAuthorityError
	var hostname *x509.HostnameError
	var invalid *x509.CertificateInvalidError
	var roots *x509.SystemRootsError
	if errors.As(err, &unknownAuthority) || errors.As(err, &hostname) ||
		errors.As(err, &invalid) || errors.As(err, &roots) {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "tls") || strings.Contains(message, "certificate")
}

func OpenPool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return nil, nil
	}
	parsed, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("database configuration is invalid")
	}
	parsed.MinConns = cfg.MinConns
	parsed.MaxConns = cfg.MaxConns
	parsed.MaxConnLifetime = cfg.MaxConnLifetime
	parsed.MaxConnIdleTime = cfg.MaxConnIdleTime
	parsed.HealthCheckPeriod = cfg.HealthCheckPeriod
	parsed.ConnConfig.ConnectTimeout = cfg.ConnectionTimeout
	if cfg.Environment == "production" && (parsed.ConnConfig.TLSConfig == nil || parsed.ConnConfig.TLSConfig.InsecureSkipVerify || parsed.ConnConfig.TLSConfig.ServerName == "") {
		return nil, fmt.Errorf("production cloud database TLS verification is not enabled")
	}
	if cfg.Environment == "production" {
		parsed.ConnConfig.TLSConfig.MinVersion = tls.VersionTLS12
	}
	pool, err := pgxpool.NewWithConfig(ctx, parsed)
	if err != nil {
		return nil, fmt.Errorf("database pool could not be created")
	}
	pingCtx, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		if cfg.Environment == "production" && isTLSVerificationFailure(err) {
			return nil, ErrTLSVerification
		}
		return nil, fmt.Errorf("database health check failed")
	}
	return pool, nil
}

func HealthCheck(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("database is disabled")
	}
	return pool.Ping(ctx)
}

func WithTransaction(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) (err error) {
	return withTransactionTimeout(ctx, pool, 5*time.Second, fn)
}

func WithTransactionConfigured(ctx context.Context, pool *pgxpool.Pool, cfg Config, fn func(pgx.Tx) error) (err error) {
	if cfg.TransactionCleanupTimeout <= 0 {
		return fmt.Errorf("transaction cleanup timeout is invalid")
	}
	return withTransactionTimeout(ctx, pool, cfg.TransactionCleanupTimeout, fn)
}

func withTransactionTimeout(ctx context.Context, pool *pgxpool.Pool, cleanupTimeout time.Duration, fn func(pgx.Tx) error) (err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("database transaction unavailable")
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()
		if rollbackErr := tx.Rollback(cleanupCtx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, fmt.Errorf("database transaction rollback failed"))
		}
	}()
	if err = fn(tx); err != nil {
		return fmt.Errorf("database transaction callback failed")
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("database transaction commit failed")
	}
	return nil
}
