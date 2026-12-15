package knowledge

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/platform"
	"viralmind/internal/product"
	"viralmind/internal/store/sqlite"
)

type knowledgeTestEnv struct {
	ctx    context.Context
	svc    *CaseService
	db     *sqlite.DB
	assets *product.Service
	paths  platform.Paths

	mainProduct domain.Product
}

func pngForTest(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{252, 252, 252, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func newKnowledgeEnv(t *testing.T) *knowledgeTestEnv {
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
	ps := product.NewService(db, paths)
	env := &knowledgeTestEnv{ctx: ctx, svc: NewCaseService(db), db: db, assets: ps, paths: paths}
	env.mainProduct = env.saveProduct(t, "折叠手持风扇", []string{"夏日出行", "小家电"}, "confirmed", "手柄可折叠，支持桌面放置。")
	return env
}

func (e *knowledgeTestEnv) saveProduct(t *testing.T, name string, tags []string, factKind, factText string) domain.Product {
	t.Helper()
	a, err := e.assets.ImportImage(e.ctx, pngForTest(t, 240, 240))
	if err != nil {
		t.Fatal(err)
	}
	var facts []domain.ProductFactInput
	if factKind != "" {
		facts = append(facts, domain.ProductFactInput{Kind: factKind, Text: factText})
	}
	p, err := e.assets.Save(e.ctx, domain.ProductInput{Name: name, ImageAssetID: a.ID, Tags: tags, Facts: facts})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (e *knowledgeTestEnv) saveCase(t *testing.T, in domain.CaseSaveInput) domain.CaseDetail {
	t.Helper()
	d, err := e.svc.Save(e.ctx, in)
	if err != nil {
		t.Fatalf("save case: %v", err)
	}
	return d
}
