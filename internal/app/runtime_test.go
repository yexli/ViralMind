package app

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/domain"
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

func testSolidPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 220, 220))
	for y := 0; y < 220; y++ {
		for x := 0; x < 220; x++ {
			img.Set(x, y, color.RGBA{250, 250, 250, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// A02: actual Runtime close -> reopen must read the previously persisted product and case revision.
func TestRuntimePersistsProductAndCaseAcrossReopen(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	opts := testOptions(dir)
	r, err := Open(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	a, err := r.Products.ImportImage(ctx, testSolidPNG(t))
	if err != nil {
		t.Fatal(err)
	}
	prod, err := r.Products.Save(ctx, domain.ProductInput{Name: "重启回读产品", ImageAssetID: a.ID, Tags: []string{"持久化"}, Description: "合成持久化测试"})
	if err != nil {
		t.Fatal(err)
	}
	cs, err := r.Cases.Save(ctx, domain.CaseSaveInput{ProductID: prod.ID, Title: "重启回读案例", RawText: "镜头从桌面开始，展示折叠风扇，再收回抽屉。", Tags: []string{"复现"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.CloseWithTimeout(3 * time.Second); err != nil {
		t.Fatal(err)
	}
	r2, err := Open(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.CloseWithTimeout(3 * time.Second)
	gotP, err := r2.Products.Get(ctx, prod.ID)
	if err != nil {
		t.Fatalf("product not readable after reopen: %v", err)
	}
	if gotP.Name != "重启回读产品" || gotP.Revision != prod.Revision {
		t.Fatalf("product after reopen=%+v", gotP)
	}
	gotC, err := r2.Cases.Get(ctx, cs.ID)
	if err != nil {
		t.Fatalf("case not readable after reopen: %v", err)
	}
	if gotC.RawText != "镜头从桌面开始，展示折叠风扇，再收回抽屉。" || gotC.Revision != cs.Revision || gotC.Title != "重启回读案例" {
		t.Fatalf("case after reopen=%+v", gotC)
	}
	// A real reopen must not seed demo/sample business rows beyond the saved records.
	var products, cases int
	_ = r2.DB.QueryRowContext(ctx, `SELECT count(*) FROM products`).Scan(&products)
	_ = r2.DB.QueryRowContext(ctx, `SELECT count(*) FROM cases`).Scan(&cases)
	if products != 1 || cases != 1 {
		t.Fatalf("after reopen counts products=%d cases=%d", products, cases)
	}
}
