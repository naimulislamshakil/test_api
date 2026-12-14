//go:build integration

package database

import (
	"context"
	"os"
	"testing"
	"time"

	postgresdb "example.invalid/api-testing-platform/backend/database/postgres"
	"github.com/jackc/pgx/v5"
)

func TestPostgresIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	migrationURL := os.Getenv("TEST_MIGRATION_DATABASE_URL")
	if url == "" || migrationURL == "" {
		t.Fatal("TEST_DATABASE_URL and TEST_MIGRATION_DATABASE_URL are required; integration tests do not silently skip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	runtimeCfg := Config{Enabled: true, URL: url, Environment: "development", MinConns: 1, MaxConns: 2, MaxConnLifetime: time.Minute, MaxConnIdleTime: time.Minute, HealthCheckPeriod: time.Second, ConnectionTimeout: 5 * time.Second, StartupTimeout: 10 * time.Second, TransactionCleanupTimeout: 5 * time.Second}
	runtimePool, err := OpenPool(ctx, runtimeCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer runtimePool.Close()
	if err := HealthCheck(ctx, runtimePool); err != nil {
		t.Fatal(err)
	}
	if err := WithTransaction(ctx, runtimePool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "SELECT 1")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := runtimePool.Exec(ctx, "CREATE TABLE unauthorized_runtime_table (id integer)"); err == nil {
		t.Fatal("runtime identity unexpectedly created a table")
	}

	migrationCfg := runtimeCfg
	migrationCfg.URL = migrationURL
	migrationPool, err := OpenPool(ctx, migrationCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer migrationPool.Close()
	if err := postgresdb.RunMigrations(ctx, migrationPool, true); err != nil {
		t.Fatal(err)
	}
	if _, dirty, err := postgresdb.MigrationVersion(ctx, migrationPool); err != nil || dirty {
		t.Fatalf("migration version dirty=%v err=%v", dirty, err)
	}
	var version int
	var dirty bool
	if err := runtimePool.QueryRow(ctx, "SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&version, &dirty); err != nil || dirty {
		t.Fatalf("runtime migration status inspection failed: version=%d dirty=%v err=%v", version, dirty, err)
	}
	var superuser, createRole, createDB, bypassRLS bool
	if err := runtimePool.QueryRow(ctx, `SELECT rolsuper, rolcreaterole, rolcreatedb, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&superuser, &createRole, &createDB, &bypassRLS); err != nil {
		t.Fatal("runtime role attributes could not be inspected")
	}
	if superuser || createRole || createDB || bypassRLS {
		t.Fatalf("runtime role has excessive attributes: superuser=%v createrole=%v createdb=%v bypassrls=%v", superuser, createRole, createDB, bypassRLS)
	}
	var canCreate bool
	if err := runtimePool.QueryRow(ctx, "SELECT has_schema_privilege(current_user, 'app', 'CREATE')").Scan(&canCreate); err != nil || canCreate {
		t.Fatal("runtime role can create objects in app schema")
	}
	for _, statement := range []string{
		"INSERT INTO schema_migrations(version, dirty) VALUES (999, false)",
		"UPDATE schema_migrations SET dirty = true",
		"DELETE FROM schema_migrations",
		"TRUNCATE schema_migrations",
		"ALTER TABLE schema_migrations ADD COLUMN forbidden text",
		"DROP TABLE schema_migrations",
		"CREATE ROLE forbidden LOGIN",
		"GRANT ALL ON schema_migrations TO current_user",
	} {
		if _, err := runtimePool.Exec(ctx, statement); err == nil {
			t.Fatalf("runtime identity unexpectedly executed %q", statement)
		}
	}
	if err := postgresdb.RunMigrations(ctx, migrationPool, false); err != nil {
		t.Fatal(err)
	}
}
