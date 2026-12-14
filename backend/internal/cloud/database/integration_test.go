//go:build integration

package database

import (
	"context"
	"os"
	"testing"
	"time"

	postgresdb "example.invalid/api-testing-platform/backend/database/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	if err := runtimePool.QueryRow(ctx, "SELECT version, dirty FROM app.schema_migrations LIMIT 1").Scan(&version, &dirty); err != nil || dirty {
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
	var canSelect, canInsert, canUpdate, canDelete, canTruncate, canReferences, canTrigger bool
	if err := runtimePool.QueryRow(ctx, `SELECT
		has_table_privilege(current_user, 'app.schema_migrations', 'SELECT'),
		has_table_privilege(current_user, 'app.schema_migrations', 'INSERT'),
		has_table_privilege(current_user, 'app.schema_migrations', 'UPDATE'),
		has_table_privilege(current_user, 'app.schema_migrations', 'DELETE'),
		has_table_privilege(current_user, 'app.schema_migrations', 'TRUNCATE'),
		has_table_privilege(current_user, 'app.schema_migrations', 'REFERENCES'),
		has_table_privilege(current_user, 'app.schema_migrations', 'TRIGGER')`).Scan(&canSelect, &canInsert, &canUpdate, &canDelete, &canTruncate, &canReferences, &canTrigger); err != nil {
		t.Fatal("runtime table privileges could not be inspected")
	}
	if !canSelect || canInsert || canUpdate || canDelete || canTruncate || canReferences || canTrigger {
		t.Fatalf("unexpected runtime table privileges: select=%v insert=%v update=%v delete=%v truncate=%v references=%v trigger=%v", canSelect, canInsert, canUpdate, canDelete, canTruncate, canReferences, canTrigger)
	}
	var grantInsert, grantUpdate bool
	if err := runtimePool.QueryRow(ctx, `SELECT
		has_table_privilege(current_user, 'app.schema_migrations', 'INSERT WITH GRANT OPTION'),
		has_table_privilege(current_user, 'app.schema_migrations', 'UPDATE WITH GRANT OPTION')`).Scan(&grantInsert, &grantUpdate); err != nil {
		t.Fatal("runtime grant options could not be inspected")
	}
	if grantInsert || grantUpdate {
		t.Fatal("runtime identity has unauthorized grant options")
	}
	var owner string
	if err := runtimePool.QueryRow(ctx, `SELECT pg_get_userbyid(c.relowner) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'app' AND c.relname = 'schema_migrations'`).Scan(&owner); err != nil || owner == "api_runtime" {
		t.Fatalf("runtime identity owns migration metadata: owner=%q err=%v", owner, err)
	}
	var memberMigrator, memberAdmin bool
	if err := runtimePool.QueryRow(ctx, `SELECT pg_has_role(current_user, 'api_migrator', 'MEMBER'), pg_has_role(current_user, 'api_admin', 'MEMBER')`).Scan(&memberMigrator, &memberAdmin); err != nil {
		t.Fatal("runtime role membership could not be inspected")
	}
	if memberMigrator || memberAdmin {
		t.Fatal("runtime identity has an elevated role membership")
	}
	grantErr := func() error {
		_, err := runtimePool.Exec(ctx, "GRANT INSERT ON TABLE app.schema_migrations TO api_runtime")
		return err
	}()
	if grantErr != nil {
		pgErr, ok := grantErr.(*pgconn.PgError)
		if !ok || pgErr.Code != "42501" {
			t.Fatalf("runtime GRANT returned unexpected error: %T %v", grantErr, grantErr)
		}
	}
	var afterGrantInsert, afterGrantOption bool
	if err := runtimePool.QueryRow(ctx, `SELECT
		has_table_privilege(current_user, 'app.schema_migrations', 'INSERT'),
		has_table_privilege(current_user, 'app.schema_migrations', 'INSERT WITH GRANT OPTION')`).Scan(&afterGrantInsert, &afterGrantOption); err != nil {
		t.Fatal("runtime privileges after GRANT could not be inspected")
	}
	if afterGrantInsert || afterGrantOption {
		t.Fatal("runtime GRANT attempt acquired unauthorized privileges")
	}
	var afterGrantOwner string
	if err := runtimePool.QueryRow(ctx, `SELECT pg_get_userbyid(c.relowner) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'app' AND c.relname = 'schema_migrations'`).Scan(&afterGrantOwner); err != nil || afterGrantOwner != owner {
		t.Fatalf("migration metadata ownership changed: before=%q after=%q err=%v", owner, afterGrantOwner, err)
	}
	if _, err := runtimePool.Exec(ctx, "INSERT INTO app.schema_migrations(version, dirty) VALUES (999, false)"); err == nil {
		t.Fatal("runtime identity unexpectedly inserted migration metadata")
	} else if pgErr, ok := err.(*pgconn.PgError); !ok || pgErr.Code != "42501" {
		t.Fatalf("runtime INSERT had unexpected error: %T %v", err, err)
	}
	var afterVersion int
	var afterDirty bool
	if err := runtimePool.QueryRow(ctx, "SELECT version, dirty FROM app.schema_migrations").Scan(&afterVersion, &afterDirty); err != nil || afterVersion != version || afterDirty != dirty {
		t.Fatalf("migration metadata changed after GRANT attempt: before=%d/%v after=%d/%v err=%v", version, dirty, afterVersion, afterDirty, err)
	}
	for _, statement := range []string{
		"INSERT INTO app.schema_migrations(version, dirty) VALUES (999, false)",
		"UPDATE app.schema_migrations SET dirty = true",
		"DELETE FROM app.schema_migrations",
		"TRUNCATE app.schema_migrations",
		"ALTER TABLE app.schema_migrations ADD COLUMN forbidden text",
		"DROP TABLE app.schema_migrations",
		"CREATE ROLE forbidden LOGIN",
	} {
		if _, err := runtimePool.Exec(ctx, statement); err == nil {
			t.Fatalf("runtime identity unexpectedly executed %q", statement)
		} else if pgErr, ok := err.(*pgconn.PgError); !ok || pgErr.Code != "42501" {
			t.Fatalf("runtime identity denial for %q had unexpected error: %T %v", statement, err, err)
		}
	}
	if err := postgresdb.RunMigrations(ctx, migrationPool, false); err != nil {
		t.Fatal(err)
	}
}
