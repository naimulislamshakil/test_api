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
		return fmt.Errorf("postgres migration driver unavailable")
	}
	source, err := iofs.New(migrationFS, "migrations")
	if err != nil {
		return fmt.Errorf("postgres migration source unavailable")
	}
	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return fmt.Errorf("postgres migrator unavailable")
	}
	defer func() { _, _ = m.Close() }()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres migration connection failed")
	}
	if _, err := db.ExecContext(ctx, `DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'api_runtime') THEN
    EXECUTE format('REVOKE ALL ON TABLE %I.schema_migrations FROM api_runtime', current_schema());
    EXECUTE format('GRANT SELECT ON TABLE %I.schema_migrations TO api_runtime', current_schema());
  END IF;
END $$;`); err != nil {
		return fmt.Errorf("postgres migration metadata protection failed")
	}
	if up {
		err = m.Up()
	} else {
		// Controlled rollback is one migration step, never down-all.
		err = m.Steps(-1)
	}
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("postgres migration failed")
	}
	return nil
}

func MigrationVersion(ctx context.Context, pool *pgxpool.Pool) (int, bool, error) {
	if pool == nil {
		return -1, false, fmt.Errorf("postgres pool is required")
	}
	var version int
	var dirty bool
	err := pool.QueryRow(ctx, "SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&version, &dirty)
	if err != nil {
		return -1, false, fmt.Errorf("postgres migration version unavailable")
	}
	return version, dirty, nil
}
