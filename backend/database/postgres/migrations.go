package postgres

import (
	"context"
	"embed"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// RunMigrations applies the embedded infrastructure migrations explicitly.
// Application startup must call this only from an operator-controlled command.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, up bool) error {
	if pool == nil {
		return fmt.Errorf("postgres pool is required")
	}
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("postgres migration driver: %w", err)
	}
	source, err := iofs.New(migrationFS, "migrations")
	if err != nil {
		return fmt.Errorf("postgres migration source: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return fmt.Errorf("postgres migrator: %w", err)
	}
	defer func() { _, _ = m.Close() }()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres migration connection: %w", err)
	}
	if up {
		err = m.Up()
	} else {
		err = m.Down()
	}
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("postgres migration: %w", err)
	}
	return nil
}
