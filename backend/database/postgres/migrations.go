package postgres

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"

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
	if up {
		err = m.Up()
	} else {
		// Controlled rollback is one migration step, never down-all.
		err = m.Steps(-1)
	}
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("postgres migration failed")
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
	return nil
}

func MigrationVersion(ctx context.Context, pool *pgxpool.Pool) (int, bool, error) {
	if pool == nil {
		return -1, false, fmt.Errorf("postgres pool is required")
	}
	rows, err := pool.Query(ctx, "SELECT version, dirty FROM schema_migrations")
	if err != nil {
		return -1, false, fmt.Errorf("postgres migration version unavailable")
	}
	defer rows.Close()
	var version int
	var dirty bool
	count := 0
	for rows.Next() {
		if err := rows.Scan(&version, &dirty); err != nil {
			return -1, false, fmt.Errorf("postgres migration metadata invalid")
		}
		count++
		if count > 1 {
			return -1, false, fmt.Errorf("postgres migration metadata invalid")
		}
	}
	if err := rows.Err(); err != nil || count != 1 || version < 0 {
		return -1, false, fmt.Errorf("postgres migration metadata invalid")
	}
	return version, dirty, nil
}

// ExpectedMigrationVersion derives the required schema version from the
// embedded migration source, keeping readiness and migration execution tied to
// the same authoritative files.
func ExpectedMigrationVersion() (int, error) {
	entries, err := fs.Glob(migrationFS, "migrations/*.up.sql")
	if err != nil || len(entries) == 0 {
		return 0, fmt.Errorf("postgres migration source unavailable")
	}
	latest := 0
	for _, entry := range entries {
		base := path.Base(entry)
		versionText := strings.SplitN(base, "_", 2)[0]
		version, err := strconv.Atoi(versionText)
		if err != nil || version <= latest {
			if err != nil {
				return 0, fmt.Errorf("postgres migration source invalid")
			}
			continue
		}
		latest = version
	}
	if latest == 0 {
		return 0, fmt.Errorf("postgres migration source invalid")
	}
	return latest, nil
}

// CheckReadiness verifies connectivity and schema compatibility without
// creating a new pool or mutating migration state.
func CheckReadiness(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("postgres database unavailable")
	}
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("postgres database unavailable")
	}
	expected, err := ExpectedMigrationVersion()
	if err != nil {
		return err
	}
	version, dirty, err := MigrationVersion(ctx, pool)
	if err != nil || dirty || version != expected {
		return fmt.Errorf("postgres schema is not ready")
	}
	return nil
}
