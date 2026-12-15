package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/platform"
)

func testOptions(dir string) Options {
	return Options{DataDir: dir, InstanceName: `Local\ViralMind.RuntimeTest.` + uuid.NewString(), AcquireLock: true}
}

func TestRuntimeEmptyStoreMigratesAndReopensWithoutSamples(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	opts := testOptions(dir)
	r, err := Open(ctx, opts)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if r.MigrationsApplied == 0 || r.SchemaVersion == 0 {
		t.Fatalf("migrations=%d schema=%d", r.MigrationsApplied, r.SchemaVersion)
	}
	var products, cases int
	if err := r.DB.QueryRowContext(ctx, `SELECT count(*) FROM products`).Scan(&products); err != nil {
		t.Fatal(err)
	}
	if err := r.DB.QueryRowContext(ctx, `SELECT count(*) FROM cases`).Scan(&cases); err != nil {
		t.Fatal(err)
	}
	if products != 0 || cases != 0 {
		t.Fatalf("sample/business rows unexpectedly exist after first start: products=%d cases=%d", products, cases)
	}
	jobID, _, err := r.Tasks.Enqueue(ctx, "rebuild", "runtime:rebuild:1", `{"probe":true}`, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.CloseWithTimeout(3 * time.Second); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "logs", "viralmind.log")); err != nil {
		t.Fatalf("log file missing: %v", err)
	}

	r2, err := Open(ctx, opts)
	if err != nil {
		t.Fatalf("reopen after lock release: %v", err)
	}
	defer r2.CloseWithTimeout(3 * time.Second)
	if r2.MigrationsApplied != 0 {
		t.Fatalf("migrations reapplied: %d", r2.MigrationsApplied)
	}
	j, err := r2.Tasks.Get(ctx, jobID)
	if err != nil || j.State != "queued" {
		t.Fatalf("job did not persist: %+v err=%v", j, err)
	}
}

func TestRuntimeSecondInstanceIsRejectedBeforeTouchingStore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	opts := testOptions(dir)
	r, err := Open(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer r.CloseWithTimeout(3 * time.Second)
	_, err = Open(ctx, opts)
	if !errors.Is(err, platform.ErrAlreadyRunning) {
		t.Fatalf("second instance err=%v want ErrAlreadyRunning", err)
	}
}
