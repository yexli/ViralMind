package backup

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"viralmind/internal/platform"
	"viralmind/internal/store/sqlite"
)

func makeBackupEnv(t *testing.T) (context.Context, platform.Paths, *sqlite.DB) {
	t.Helper()
	ctx := context.Background()
	paths, err := platform.ResolvePaths(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, paths.DBFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Migrate(ctx, paths.Backups); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE settings SET value='quick' WHERE key='default.mode'`); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.ProductAssets, "old.png"), []byte("old-image-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	return ctx, paths, db
}

func TestBackupCreateValidateTamperAndTraversal(t *testing.T) {
	ctx, paths, db := makeBackupEnv(t)
	defer db.Close()
	max, _ := sqlite.LatestSchemaVersion()
	res, err := Create(ctx, db, paths, filepath.Join(t.TempDir(), "export.zip"), "1.3.1")
	if err != nil {
		t.Fatal(err)
	}
	if res.FileCount != 2 || res.Size <= 0 || res.SchemaVersion != max || res.SHA256 == "" {
		t.Fatalf("result=%+v", res)
	}
	m, err := Validate(ctx, paths, res.Path, max)
	if err != nil || m.Format != Format || len(m.Files) != 2 {
		t.Fatalf("validate: %+v err=%v", m, err)
	}
	for _, f := range m.Files {
		if strings.Contains(f.Path, "credentials") || strings.Contains(f.Path, "dpapi") {
			t.Fatalf("secret path in backup: %s", f.Path)
		}
	}
	if _, err := Validate(ctx, paths, res.Path, max-1); err == nil {
		t.Fatal("newer schema backup accepted")
	}
	zr, err := zip.OpenReader(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "tampered.zip")
	out, _ := os.Create(dst)
	zw := zip.NewWriter(out)
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		if strings.HasPrefix(f.Name, "assets/") {
			data = append(data, byte('x'))
		}
		w, _ := zw.CreateHeader(&zip.FileHeader{Name: f.Name, Method: zip.Deflate})
		_, _ = w.Write(data)
	}
	_ = zw.Close()
	_ = out.Close()
	_ = zr.Close()
	if _, err := Validate(ctx, paths, dst, max); err == nil {
		t.Fatal("tampered backup accepted")
	}
	bad := filepath.Join(t.TempDir(), "bad.zip")
	out2, _ := os.Create(bad)
	zw2 := zip.NewWriter(out2)
	w, _ := zw2.CreateHeader(&zip.FileHeader{Name: "../escape.txt", Method: zip.Deflate})
	_, _ = w.Write([]byte("x"))
	_ = zw2.Close()
	_ = out2.Close()
	if _, err := Validate(ctx, paths, bad, max); err == nil {
		t.Fatal("path traversal archive accepted")
	}
}

func TestPrepareRestoreAppliesOnNextStartAndKeepsRollback(t *testing.T) {
	ctx, paths, db := makeBackupEnv(t)
	max, _ := sqlite.LatestSchemaVersion()
	res, err := Create(ctx, db, paths, filepath.Join(t.TempDir(), "export.zip"), "1.3.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE settings SET value='smart' WHERE key='default.mode'`); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.ProductAssets, "new.png"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareRestore(ctx, paths, res.Path, max); err != nil {
		t.Fatal(err)
	}
	if !PendingRestore(paths) {
		t.Fatal("pending marker missing")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	applied, err := ApplyPendingRestore(ctx, paths, max)
	if err != nil || !applied {
		t.Fatalf("apply applied=%v err=%v", applied, err)
	}
	if PendingRestore(paths) {
		t.Fatal("pending marker not removed")
	}
	db2, err := sqlite.Open(ctx, paths.DBFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	var value string
	if err := db2.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='default.mode'`).Scan(&value); err != nil || value != "quick" {
		t.Fatalf("restored value=%q err=%v", value, err)
	}
	if _, err := os.Stat(filepath.Join(paths.ProductAssets, "old.png")); err != nil {
		t.Fatal("old asset not restored")
	}
	if _, err := os.Stat(filepath.Join(paths.ProductAssets, "new.png")); !os.IsNotExist(err) {
		t.Fatal("post-backup asset survived restore")
	}
	entries, _ := os.ReadDir(paths.Backups)
	hasPre := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "prerestore-") {
			hasPre = true
		}
	}
	if !hasPre {
		t.Fatal("pre-restore rollback dir missing")
	}
}
