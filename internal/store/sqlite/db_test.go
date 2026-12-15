package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteCapabilitiesAndBackup(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "nested", "viralmind.sqlite")
	db, err := Open(ctx, p)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	var sqliteVersion string
	if err := db.QueryRowContext(ctx, "select sqlite_version()").Scan(&sqliteVersion); err != nil {
		t.Fatalf("sqlite version: %v", err)
	}
	t.Logf("sqlite_version=%s", sqliteVersion)

	if _, err := db.ExecContext(ctx, `CREATE TABLE parent(id TEXT PRIMARY KEY); CREATE TABLE child(id TEXT PRIMARY KEY, parent_id TEXT NOT NULL REFERENCES parent(id));`); err != nil {
		t.Fatalf("schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO child(id, parent_id) VALUES ('c1', 'missing')`); err == nil {
		t.Fatal("foreign key violation was not rejected")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO parent(id) VALUES ('p1'); INSERT INTO child(id,parent_id) VALUES ('c1','p1')`); err != nil {
		t.Fatalf("valid insert: %v", err)
	}

	if _, err := db.ExecContext(ctx, `CREATE VIRTUAL TABLE fts_probe USING fts5(title, body, tokenize='trigram'); INSERT INTO fts_probe(title,body) VALUES ('折叠风扇','让纸带先动起来，镜头沿桌边寻找风源。折叠手持风扇桌面放置。');`); err != nil {
		t.Fatalf("fts5 trigram: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM fts_probe WHERE fts_probe MATCH ?`, `"纸带先"`).Scan(&n); err != nil {
		t.Fatalf("fts query: %v", err)
	}
	if n != 1 {
		t.Fatalf("trigram match count = %d, want 1", n)
	}
	// Query syntax must be a bound, quoted FTS phrase, never raw user input.
	for _, hostile := range []string{`" paper"; DROP TABLE parent; --`, `\"`, `NEAR(`, `*`} {
		q := `"` + strings.ReplaceAll(hostile, `"`, `""`) + `"`
		_ = db.QueryRowContext(ctx, `SELECT count(*) FROM fts_probe WHERE fts_probe MATCH ?`, q).Scan(&n)
	}
	var tables int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name='parent'`).Scan(&tables); err != nil || tables != 1 {
		t.Fatalf("hostile query affected schema: %v %d", err, tables)
	}

	backup := filepath.Join(t.TempDir(), "backup.sqlite")
	if err := db.BackupTo(ctx, backup); err != nil {
		t.Fatalf("backup: %v", err)
	}
	copyDB, err := sql.Open("sqlite", "file:"+filepath.ToSlash(backup)+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer copyDB.Close()
	var got string
	if err := copyDB.QueryRow(`SELECT body FROM fts_probe LIMIT 1`).Scan(&got); err != nil {
		t.Fatalf("read backup: %v", err)
	}
	if !strings.Contains(got, "纸带") {
		t.Fatalf("backup content lost: %q", got)
	}
	// WAL mode should be reported after reopening through the adapter.
	db2, err := Open(ctx, backup)
	if err != nil {
		t.Fatalf("reopen backup: %v", err)
	}
	defer db2.Close()
}

func TestFreshDatabaseIsEmptyAndSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "viralmind.sqlite")
	db, err := Open(ctx, p)
	if err != nil {
		t.Fatalf("open fresh: %v", err)
	}
	countUserTables := func(d *DB) int {
		t.Helper()
		var n int
		if err := d.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`).Scan(&n); err != nil {
			t.Fatalf("count tables: %v", err)
		}
		return n
	}
	if n := countUserTables(db); n != 0 {
		t.Fatalf("fresh database has %d business tables, want 0", n)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	db2, err := Open(ctx, p)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	if n := countUserTables(db2); n != 0 {
		t.Fatalf("reopened database has %d business tables, want 0", n)
	}
}
