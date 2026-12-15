package product

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/platform"
	"viralmind/internal/store/sqlite"
)

func makeImage(t *testing.T, format string, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{250, 250, 250, 255})
		}
	}
	var buf bytes.Buffer
	var err error
	if format == "jpeg" {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func assertCode(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want error code %s, got nil", want)
	}
	var ae *domain.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("error %v is not AppError (want %s)", err, want)
	}
	if ae.Code != want {
		t.Fatalf("error code=%s want=%s message=%s", ae.Code, want, ae.Message)
	}
}

func newProductTest(t *testing.T) (*Service, platform.Paths, *sqlite.DB) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	paths, err := platform.ResolvePaths(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, paths.DBFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewService(db, paths), paths, db
}

func TestValidateImageByContent(t *testing.T) {
	for _, tc := range []struct{ format, mime string }{{"png", "image/png"}, {"jpeg", "image/jpeg"}} {
		info, err := ValidateImage(makeImage(t, tc.format, 320, 280))
		if err != nil {
			t.Fatalf("%s: %v", tc.format, err)
		}
		if info.Mime != tc.mime || info.Width != 320 || info.Height != 280 {
			t.Fatalf("%s info=%+v", tc.format, info)
		}
	}
	_, err := ValidateImage([]byte("plain text pretending to be png"))
	assertCode(t, err, "INVALID_IMAGE")
	_, err = ValidateImage(makeImage(t, "png", 100, 300))
	assertCode(t, err, "INVALID_IMAGE")
	_, err = ValidateImage(make([]byte, MaxImageBytes+1))
	assertCode(t, err, "INVALID_IMAGE")
	pngBytes := makeImage(t, "png", 300, 300)
	truncated := append([]byte(nil), pngBytes[:minInt(len(pngBytes), 80)]...)
	if _, err := ValidateImage(truncated); err == nil {
		t.Fatal("truncated PNG accepted")
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func validInput(assetID string) domain.ProductInput {
	return domain.ProductInput{
		Name: "  折叠手持风扇  ", Description: "用于通勤与办公桌。", ImageAssetID: assetID,
		Tags: []string{"夏日出行", " 小家电 ", "夏日出行 "},
		Facts: []domain.ProductFactInput{
			{Kind: "confirmed", Text: "手柄可折叠，支持手持和桌面放置。"},
			{Kind: "forbidden", Text: "静音无声、续航一整天。"},
		},
	}
}

func TestProductLifecycleImageRevisionAndDeleteProtection(t *testing.T) {
	ctx := context.Background()
	s, paths, db := newProductTest(t)
	img := makeImage(t, "png", 420, 420)
	a, err := s.ImportImage(ctx, img)
	if err != nil {
		t.Fatal(err)
	}
	if a.Mime != "image/png" || a.Width != 420 || a.Size != len(img) {
		t.Fatalf("asset=%+v", a)
	}
	abs := filepath.Join(paths.Root, filepath.FromSlash(a.RelPath))
	if b, err := os.ReadFile(abs); err != nil || !bytes.Equal(b, img) {
		t.Fatalf("image not stored intact: %v", err)
	}
	again, err := s.ImportImage(ctx, img)
	if err != nil || again.ID != a.ID {
		t.Fatalf("dedup import: %+v err=%v", again, err)
	}

	p, err := s.Save(ctx, validInput(a.ID))
	if err != nil {
		t.Fatalf("save product: %v", err)
	}
	if p.Name != "折叠手持风扇" || p.Revision != 1 || len(p.Tags) != 2 || len(p.Facts) != 2 {
		t.Fatalf("product=%+v", p)
	}
	if p.Image == nil || p.ImageAssetID != a.ID {
		t.Fatal("image missing from product")
	}
	if p.Facts[0].Kind != "confirmed" || p.Facts[1].Kind != "forbidden" {
		t.Fatalf("facts ordering: %+v", p.Facts)
	}

	// Same semantic content (different tag/fact ordering) is a no-op for revision.
	same := validInput(a.ID)
	same.Tags = []string{"小家电", "夏日出行"}
	same.Facts = []domain.ProductFactInput{{Kind: "forbidden", Text: "静音无声、续航一整天。"}, {Kind: "confirmed", Text: "手柄可折叠，支持手持和桌面放置。"}}
	pSame, err := s.Save(ctx, domain.ProductInput{ID: p.ID, Name: same.Name, Description: same.Description, ImageAssetID: same.ImageAssetID, Tags: same.Tags, Facts: same.Facts})
	if err != nil || pSame.Revision != 1 {
		t.Fatalf("no-op save revision=%d err=%v", pSame.Revision, err)
	}

	upd := domain.ProductInput{ID: p.ID, Name: "折叠手持风扇 Pro", Description: "更新说明", ImageAssetID: a.ID, Tags: []string{"夏日出行", "户外"}, Facts: []domain.ProductFactInput{{ID: p.Facts[0].ID, Kind: "confirmed", Text: "手柄可折叠，支持桌面放置。"}, {Kind: "forbidden", Text: "绝对静音。"}}}
	p2, err := s.Save(ctx, upd)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if p2.Revision != 2 || p2.Name != "折叠手持风扇 Pro" || len(p2.Facts) != 2 {
		t.Fatalf("updated=%+v", p2)
	}
	if p2.Facts[0].ID != p.Facts[0].ID {
		t.Fatal("existing confirmed fact ID was not preserved")
	}

	// Bad input must not create partial rows.
	bad := upd
	bad.Name = "   "
	_, err = s.Save(ctx, bad)
	assertCode(t, err, domain.CodeInvalid)
	bad = upd
	bad.Tags = nil
	_, err = s.Save(ctx, bad)
	assertCode(t, err, domain.CodeInvalid)
	bad = upd
	bad.ImageAssetID = "missing-asset"
	_, err = s.Save(ctx, bad)
	assertCode(t, err, domain.CodeInvalid)
	if got, _ := s.Get(ctx, p.ID); got.Revision != 2 {
		t.Fatalf("failed save changed revision to %d", got.Revision)
	}

	// Image-only change advances revision.
	img2 := makeImage(t, "jpeg", 500, 400)
	a2, err := s.ImportImage(ctx, img2)
	if err != nil {
		t.Fatal(err)
	}
	imgUpd := upd
	imgUpd.ImageAssetID = a2.ID
	p3, err := s.Save(ctx, imgUpd)
	if err != nil {
		t.Fatal(err)
	}
	if p3.Revision != 3 || p3.ImageAssetID != a2.ID {
		t.Fatalf("image revision=%d asset=%s", p3.Revision, p3.ImageAssetID)
	}

	// An active case blocks deletion, with named impact.
	_, err = db.ExecContext(ctx, `INSERT INTO cases(id,product_id,current_revision,created_at,updated_at) VALUES('case-1',?,0,?,?)`, p.ID, nowStamp(), nowStamp())
	if err != nil {
		t.Fatal(err)
	}
	impact, err := s.DeleteImpact(ctx, p.ID)
	if err != nil || impact.CaseCount != 1 || impact.CanDelete {
		t.Fatalf("impact=%+v err=%v", impact, err)
	}
	err = s.Delete(ctx, p.ID, true)
	assertCode(t, err, domain.CodeInUse)
	if _, err := s.Get(ctx, p.ID); err != nil {
		t.Fatalf("blocked delete removed product: %v", err)
	}
	_, _ = db.ExecContext(ctx, `UPDATE cases SET deleted_at=? WHERE id='case-1'`, nowStamp())
	impact, _ = s.DeleteImpact(ctx, p.ID)
	if !impact.CanDelete || impact.CaseCount != 0 {
		t.Fatalf("after deleting case: %+v", impact)
	}
	err = s.Delete(ctx, p.ID, false)
	assertCode(t, err, domain.CodeBlocked)
	if err := s.Delete(ctx, p.ID, true); err != nil {
		t.Fatalf("confirmed delete: %v", err)
	}
	_, err = s.Get(ctx, p.ID)
	assertCode(t, err, domain.CodeNotFound)
	if list, err := s.List(ctx); err != nil || len(list) != 0 {
		t.Fatalf("list after delete len=%d err=%v", len(list), err)
	}
	if _, err := os.Stat(abs); !os.IsNotExist(err) {
		t.Fatalf("old image file not cleaned: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.Root, filepath.FromSlash(a2.RelPath))); !os.IsNotExist(err) {
		t.Fatalf("current image file not cleaned: %v", err)
	}
	var assets int
	_ = db.QueryRowContext(ctx, `SELECT count(*) FROM assets`).Scan(&assets)
	if assets != 0 {
		t.Fatalf("assets not cleaned: %d", assets)
	}
}

func TestSharedTagAndSharedAssetAreNotDestroyed(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newProductTest(t)
	a, _ := s.ImportImage(ctx, makeImage(t, "png", 400, 400))
	p1, err := s.Save(ctx, domain.ProductInput{Name: "产品一", ImageAssetID: a.ID, Tags: []string{"共享标签"}})
	if err != nil {
		t.Fatal(err)
	}
	p2, err := s.Save(ctx, domain.ProductInput{Name: "产品二", ImageAssetID: a.ID, Tags: []string{"共享标签"}})
	if err != nil {
		t.Fatal(err)
	}
	if p1.Tags[0].ID != p2.Tags[0].ID {
		t.Fatal("shared tag was duplicated")
	}
	if err := s.Delete(ctx, p1.ID, true); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get(ctx, p2.ID); err != nil || got.ImageAssetID != a.ID {
		t.Fatalf("shared asset lost: %+v err=%v", got, err)
	}
	if b, _, err := s.ReadAsset(ctx, a.ID); err != nil || len(b) == 0 {
		t.Fatalf("shared asset file lost: %v", err)
	}
}
