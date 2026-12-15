package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// DB is the single SQLite adapter. The application runs a single-writer,
// single-process model; one pooled connection avoids lock races and keeps
// PRAGMA state deterministic.
type DB struct {
	*sql.DB
	path string
	mu   sync.Mutex
}

func Open(ctx context.Context, path string) (*DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(abs) + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	d := &DB{DB: sqlDB, path: abs}
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	var journal string
	if err := sqlDB.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		sqlDB.Close()
		return nil, err
	}
	if journal != "wal" {
		sqlDB.Close()
		return nil, fmt.Errorf("sqlite journal_mode=%q, want wal", journal)
	}
	var fk int
	if err := sqlDB.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk); err != nil {
		sqlDB.Close()
		return nil, err
	}
	if fk != 1 {
		sqlDB.Close()
		return nil, fmt.Errorf("sqlite foreign_keys=%d, want 1", fk)
	}
	return d, nil
}

func (d *DB) Path() string { return d.path }

// CloseCheckpoint flushes WAL contents before closing (best effort).
func (d *DB) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = d.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
	return d.DB.Close()
}

// WithWrite serialises writer transactions in-process. All mutating use cases
// should use this helper so reads and writes cannot interleave inside one tx.
func (d *DB) WithWrite(ctx context.Context, fn func(*sql.Tx) error) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// BackupTo writes a transactionally consistent database copy via VACUUM INTO.
// Callers must pass a non-existing target path inside the app data directory.
func (d *DB) BackupTo(ctx context.Context, target string) error {
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf("backup target already exists")
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	// VACUUM INTO does not accept a bound parameter in all SQLite builds, so
	// escape a literal using SQL string quoting (the path is internal).
	q := "VACUUM INTO '" + strings.ReplaceAll(filepath.ToSlash(abs), "'", "''") + "'"
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err = d.ExecContext(ctx, q)
	if err != nil {
		_ = os.Remove(abs)
		return fmt.Errorf("vacuum into: %w", err)
	}
	return nil
}
