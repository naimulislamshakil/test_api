//go:build sqlcipher

package database

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"time"

	"example.invalid/api-testing-platform/backend/database/sqlite"
	shared "example.invalid/api-testing-platform/backend/internal/shared/database"
	"github.com/gofrs/flock"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

const migrationTable = "schema_migrations"

// RunMigrations applies embedded migrations to the already-keyed SQLCipher
// connection. It never opens a second database connection.
func RunMigrations(ctx context.Context, db *sql.DB, up bool) error {
	if db == nil {
		return fmt.Errorf("SQLCipher database is required")
	}
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("SQLCipher migration connection failed")
	}
	source, err := iofs.New(sqlite.MigrationFS, "migrations")
	if err != nil {
		return fmt.Errorf("SQLCipher migration source unavailable")
	}
	driver, err := newMigrationDriver(ctx, db)
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", source, "sqlcipher", driver)
	if err != nil {
		return fmt.Errorf("SQLCipher migrator unavailable")
	}
	defer func() { _, _ = m.Close() }()
	if up {
		err = m.Up()
	} else {
		// Controlled rollback is exactly one migration step, never down-all.
		err = m.Steps(-1)
	}
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("SQLCipher migration failed")
	}
	return nil
}

type migrationDriver struct {
	db   *sql.DB
	lock *flock.Flock
	ctx  context.Context
}

func newMigrationDriver(ctx context.Context, db *sql.DB) (database.Driver, error) {
	var dbPath string
	if err := db.QueryRow(`SELECT file FROM pragma_database_list WHERE name = 'main'`).Scan(&dbPath); err != nil || dbPath == "" {
		return nil, fmt.Errorf("SQLCipher migrations require a file-backed database")
	}
	lockPath := shared.MigrationLockPath(dbPath)
	if info, err := os.Lstat(lockPath); err == nil && (info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular()) {
		return nil, fmt.Errorf("SQLCipher migration lock has an unsafe file type")
	}
	d := &migrationDriver{db: db, lock: flock.New(lockPath), ctx: ctx}
	locked, err := d.lock.TryLockContext(ctx, time.Second)
	if err != nil || !locked {
		return nil, database.ErrLocked
	}
	if err := os.Chmod(lockPath, 0600); err != nil {
		_ = d.lock.Unlock()
		return nil, fmt.Errorf("SQLCipher migration lock permissions cannot be enforced")
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER NOT NULL, dirty BOOLEAN NOT NULL)`); err != nil {
		_ = d.lock.Unlock()
		return nil, fmt.Errorf("SQLCipher migration metadata unavailable")
	}
	if err := d.lock.Unlock(); err != nil {
		return nil, database.ErrNotLocked
	}
	return d, nil
}

func (*migrationDriver) Open(string) (database.Driver, error) {
	return nil, fmt.Errorf("SQLCipher migration driver requires an initialized connection")
}
func (d *migrationDriver) Close() error {
	if d.lock != nil && d.lock.Locked() {
		return d.lock.Unlock()
	}
	return nil
}
func (d *migrationDriver) Lock() error {
	locked, err := d.lock.TryLockContext(d.ctx, time.Second)
	if err != nil {
		return fmt.Errorf("SQLCipher migration lock failed")
	}
	if !locked {
		return database.ErrLocked
	}
	return nil
}
func (d *migrationDriver) Unlock() error {
	if !d.lock.Locked() {
		return database.ErrNotLocked
	}
	return d.lock.Unlock()
}
func (d *migrationDriver) Run(r io.Reader) error {
	query, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	tx, err := d.db.BeginTx(d.ctx, nil)
	if err != nil {
		return fmt.Errorf("SQLCipher migration transaction unavailable")
	}
	if _, err = tx.Exec(string(query)); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("SQLCipher migration statement failed")
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("SQLCipher migration commit failed")
	}
	return nil
}
func (d *migrationDriver) SetVersion(version int, dirty bool) error {
	tx, err := d.db.BeginTx(d.ctx, nil)
	if err != nil {
		return fmt.Errorf("SQLCipher migration metadata transaction unavailable")
	}
	if _, err = tx.Exec(`DELETE FROM schema_migrations`); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("SQLCipher migration metadata update failed")
	}
	if version >= 0 || dirty {
		if _, err = tx.Exec(`INSERT INTO schema_migrations(version, dirty) VALUES (?, ?)`, version, dirty); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("SQLCipher migration metadata insert failed")
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("SQLCipher migration metadata commit failed")
	}
	return nil
}
func (d *migrationDriver) Version() (int, bool, error) {
	var version int
	var dirty bool
	rows, err := d.db.QueryContext(d.ctx, `SELECT version, dirty FROM schema_migrations`)
	if err != nil {
		return database.NilVersion, false, fmt.Errorf("SQLCipher migration version unavailable")
	}
	defer rows.Close()
	count := 0
	if rows.Next() {
		if err := rows.Scan(&version, &dirty); err != nil {
			return database.NilVersion, false, fmt.Errorf("SQLCipher migration metadata invalid")
		}
		count++
	}
	if rows.Next() || rows.Err() != nil || count > 1 || version < 0 {
		return database.NilVersion, false, fmt.Errorf("SQLCipher migration metadata invalid")
	}
	if count == 0 {
		return database.NilVersion, false, nil
	}
	return version, dirty, nil
}
func (d *migrationDriver) Drop() error {
	return fmt.Errorf("destructive SQLCipher drop is not exposed")
}
