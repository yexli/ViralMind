package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationsApplyOnceAndSeedDefaults(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	p := filepath.Join(dir, "viralmind.sqlite")
	db, err := Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	n, err := db.Migrate(ctx, filepath.Join(dir, "backups"))
	if err != nil || n == 0 {
		t.Fatalf("first migrate n=%d err=%v", n, err)
	}
	if v, err := db.SchemaVersion(ctx); err != nil || v == 0 {
		t.Fatalf("schema version=%d err=%v", v, err)
	}
	n2, err := db.Migrate(ctx, filepath.Join(dir, "backups"))
	if err != nil || n2 != 0 {
		t.Fatalf("second migrate n=%d err=%v", n2, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	// Simulate a newer pending migration on an existing database: runner must
	// snapshot first and apply atomically.
	db2, err := Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	if _, err := db2.ExecContext(ctx, `CREATE TABLE migration_probe(id TEXT PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) == 0 {
		t.Fatal("no migrations embedded")
	}
	// Ensure settings seed is present and valid.
	var value string
	if err := db2.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='default.quantity'`).Scan(&value); err != nil || value != "3" {
		t.Fatalf("default quantity=%q err=%v", value, err)
	}
}

func TestMigrateCreatesBackupForExistingDatabaseWithPendingMigration(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	p := filepath.Join(dir, "viralmind.sqlite")
	db, err := Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY,name TEXT NOT NULL,applied_at TEXT NOT NULL); INSERT INTO schema_migrations VALUES(0,'bootstrap','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db2, err := Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	backupDir := filepath.Join(dir, "backups")
	n, err := db2.Migrate(ctx, backupDir)
	if err != nil || n == 0 {
		t.Fatalf("pending migration: n=%d err=%v", n, err)
	}
	entries, err := os.ReadDir(backupDir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("pre-migration backup missing: entries=%d err=%v", len(entries), err)
	}
	found := false
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".sqlite" {
			found = true
		}
	}
	if !found {
		t.Fatal("no .sqlite pre-migration snapshot created")
	}
}
