//go:build sqlcipher

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"example.invalid/api-testing-platform/backend/database/sqlite"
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
		return fmt.Errorf("SQLCipher migration connection: %w", err)
	}
	source, err := iofs.New(sqlite.MigrationFS, "migrations")
	if err != nil {
		return fmt.Errorf("SQLCipher migration source: %w", err)
	}
	driver, err := newMigrationDriver(ctx, db)
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", source, "sqlcipher", driver)
	if err != nil {
		return fmt.Errorf("SQLCipher migrator: %w", err)
	}
	defer func() { _, _ = m.Close() }()
	if up {
		err = m.Up()
	} else {
		// Controlled rollback is exactly one migration step, never down-all.
		err = m.Steps(-1)
	}
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("SQLCipher migration: %w", err)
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
	lockPath := filepath.Join(filepath.Dir(dbPath), "."+filepath.Base(dbPath)+".migrate.lock")
	if info, err := os.Lstat(lockPath); err == nil && (info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular()) {
		return nil, fmt.Errorf("SQLCipher migration lock has an unsafe file type")
	}
	d := &migrationDriver{db: db, lock: flock.New(lockPath), ctx: ctx}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER NOT NULL, dirty BOOLEAN NOT NULL)`); err != nil {
		return nil, fmt.Errorf("SQLCipher migration metadata: %w", err)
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
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	if _, err = tx.Exec(string(query)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
func (d *migrationDriver) SetVersion(version int, dirty bool) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM schema_migrations`); err != nil {
		_ = tx.Rollback()
		return err
	}
	if version >= 0 || dirty {
		if _, err = tx.Exec(`INSERT INTO schema_migrations(version, dirty) VALUES (?, ?)`, version, dirty); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}
func (d *migrationDriver) Version() (int, bool, error) {
	var version int
	var dirty bool
	err := d.db.QueryRow(`SELECT version, dirty FROM schema_migrations LIMIT 1`).Scan(&version, &dirty)
	if errors.Is(err, sql.ErrNoRows) {
		return database.NilVersion, false, nil
	}
	return version, dirty, err
}
func (d *migrationDriver) Drop() error {
	return fmt.Errorf("destructive SQLCipher drop is not exposed")
}
