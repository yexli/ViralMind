package retrieval_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/knowledge"
	"viralmind/internal/platform"
	"viralmind/internal/product"
	"viralmind/internal/retrieval"
	"viralmind/internal/store/sqlite"
)

type searchEnv struct {
	ctx            context.Context
	db             *sqlite.DB
	cases          *knowledge.CaseService
	products       *product.Service
	search         *retrieval.SearchService
	pa, pb, pc     domain.Product
	a1, a2, b1, c1 domain.CaseDetail
}

func testImage(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 240, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 240; x++ {
			img.Set(x, y, color.RGBA{250, 250, 250, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func newSearchEnv(t *testing.T) *searchEnv {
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
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	ps := product.NewService(db, paths)
	cs := knowledge.NewCaseService(db)
	e := &searchEnv{ctx: ctx, db: db, cases: cs, products: ps, search: retrieval.NewSearchService(db)}
	asset, err := ps.ImportImage(ctx, testImage(t))
	if err != nil {
		t.Fatal(err)
	}
	makeProduct := func(name string, tags []string) domain.Product {
		p, err := ps.Save(ctx, domain.ProductInput{Name: name, ImageAssetID: asset.ID, Tags: tags})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	e.pa = makeProduct("折叠手持风扇", []string{"夏日出行", "小家电"})
	e.pb = makeProduct("口袋相机", []string{"数码", "旅行"})
	e.pc = makeProduct("随行音箱", []string{"数码"})
	add := func(productID, title, raw string, tags []string, src string) domain.CaseDetail {
		d, err := cs.Save(ctx, domain.CaseSaveInput{ProductID: productID, Title: title, RawText: raw, Tags: tags, SourceURL: src})
		if err != nil {
			t.Fatalf("save case: %v", err)
		}
		return d
	}
	e.a1 = add(e.pa.ID, "纸带悬念开场", "开场让纸带先动起来，镜头沿桌边寻找风源；这时再出现折叠手持风扇，展示桌面放置。", []string{"悬念开场", "近景"}, "")
	e.a2 = add(e.pa.ID, "通勤三连拍", "手持风扇在通勤地铁口的三个连续动作，镜头一气呵成。", []string{"动作", "生活场景"}, "")
	e.b1 = add(e.pb.ID, "Viral hook", "A quick visual hook with a paper strip and a desk fan. No voice over.", []string{"English Hook"}, "https://example.com/hook")
	e.c1 = add(e.pc.ID, "音响的节奏开场", "用节拍切入的数码产品开场，让声音先于产品出现。", []string{"节奏"}, "")
	return e
}

func hitIDs(resp domain.SearchResponse) map[string]bool {
	m := map[string]bool{}
	for _, h := range resp.Hits {
		m[h.SourceID] = true
	}
	return m
}

func (e *searchEnv) mustSearch(t *testing.T, req domain.SearchRequest) domain.SearchResponse {
	t.Helper()
	resp, err := e.search.Search(e.ctx, req)
	if err != nil {
		t.Fatalf("search %q: %v", req.Query, err)
	}
	return resp
}

func TestFTSChineseEnglishShortWordAndSafeInjection(t *testing.T) {
	e := newSearchEnv(t)
	resp := e.mustSearch(t, domain.SearchRequest{Query: "折叠手持风扇"})
	if !hitIDs(resp)[e.a1.ID] {
		t.Fatalf("chinese phrase missing: %+v", resp)
	}
	if resp.Mode != "fts5-trigram" {
		t.Fatalf("mode=%s", resp.Mode)
	}
	if resp.Hits[0].ChunkID == "" || resp.Hits[0].StartRune != 0 || resp.Hits[0].Revision != 1 {
		t.Fatalf("hit evidence: %+v", resp.Hits[0])
	}

	resp = e.mustSearch(t, domain.SearchRequest{Query: "手持风扇"})
	h := hitIDs(resp)
	if !h[e.a1.ID] || !h[e.a2.ID] {
		t.Fatalf("shared chinese term hits=%v", h)
	}

	resp = e.mustSearch(t, domain.SearchRequest{Query: "风扇"})
	h = hitIDs(resp)
	if !h[e.a1.ID] || !h[e.a2.ID] || !resp.UsedShortWords {
		t.Fatalf("short word hits=%v usedShort=%v mode=%s", h, resp.UsedShortWords, resp.Mode)
	}
	if resp.Mode != "short-substring" {
		t.Fatalf("mode=%s", resp.Mode)
	}

	resp = e.mustSearch(t, domain.SearchRequest{Query: "Viral"})
	if !hitIDs(resp)[e.b1.ID] {
		t.Fatalf("english query missing: %+v", resp)
	}
	resp = e.mustSearch(t, domain.SearchRequest{Query: "fan"})
	if !hitIDs(resp)[e.b1.ID] {
		t.Fatalf("english trigram query missing: %+v", resp)
	}

	if !hitIDs(e.mustSearch(t, domain.SearchRequest{Query: "悬念开场"}))[e.a1.ID] {
		t.Fatal("case tag not searchable")
	}
	if !hitIDs(e.mustSearch(t, domain.SearchRequest{Query: "小家电"}))[e.a1.ID] {
		t.Fatal("product tag not searchable")
	}

	resp = e.mustSearch(t, domain.SearchRequest{Query: "怎么用折叠手持风扇拍出通勤场景的创意视频"})
	if len(resp.Hits) == 0 || (!hitIDs(resp)[e.a1.ID] && !hitIDs(resp)[e.a2.ID]) {
		t.Fatalf("long question did not recall: %+v", resp)
	}

	queries := []string{`" OR * NEAR(`, `" ); DROP TABLE cases; --`, `%_ OR 1=1 --`}
	queries = append(queries, string(rune(39))+" OR 1=1 --")
	for _, q := range queries {
		if _, err := e.search.Search(e.ctx, domain.SearchRequest{Query: q}); err != nil {
			t.Fatalf("hostile query %q caused error: %v", q, err)
		}
	}
	var n int
	_ = e.db.QueryRowContext(e.ctx, `SELECT count(*) FROM cases WHERE deleted_at IS NULL`).Scan(&n)
	if n != 4 {
		t.Fatalf("hostile query changed cases: %d", n)
	}

	empty := e.mustSearch(t, domain.SearchRequest{Query: "   "})
	if empty.Mode != "empty" || len(empty.Hits) != 0 {
		t.Fatalf("empty query: %+v", empty)
	}
}

func TestFTSScopeTagFiltersSimilarProductAndLimits(t *testing.T) {
	e := newSearchEnv(t)
	resp := e.mustSearch(t, domain.SearchRequest{Query: "hook", Filter: domain.SearchFilter{Scope: "current", ProductID: e.pa.ID}})
	if len(resp.Hits) != 0 {
		t.Fatalf("current scope leaked other product: %+v", resp.Hits)
	}
	resp = e.mustSearch(t, domain.SearchRequest{Query: "hook", Filter: domain.SearchFilter{Scope: "current", ProductID: e.pb.ID}})
	if !hitIDs(resp)[e.b1.ID] {
		t.Fatal("current product scope lost native hit")
	}
	if _, err := e.search.Search(e.ctx, domain.SearchRequest{Query: "hook", Filter: domain.SearchFilter{Scope: "current"}}); err == nil {
		t.Fatal("current scope without product accepted")
	}

	resp = e.mustSearch(t, domain.SearchRequest{Query: "hook", Filter: domain.SearchFilter{Scope: "similar", ProductID: e.pc.ID}})
	if !hitIDs(resp)[e.b1.ID] {
		t.Fatalf("similar product scope missed shared-tag product: %+v", resp)
	}

	resp = e.mustSearch(t, domain.SearchRequest{Query: "开场", Filter: domain.SearchFilter{ProductTags: []string{"小家电", "数码"}}})
	h := hitIDs(resp)
	if !h[e.a1.ID] || !h[e.c1.ID] {
		t.Fatalf("product tag OR failed: %v", h)
	}
	resp = e.mustSearch(t, domain.SearchRequest{Query: "开场", Filter: domain.SearchFilter{ProductTags: []string{"数码"}, CaseTags: []string{"悬念开场"}}})
	if len(resp.Hits) != 0 {
		t.Fatalf("cross-group filter should be AND: %+v", resp.Hits)
	}
	resp = e.mustSearch(t, domain.SearchRequest{Query: "开场", Filter: domain.SearchFilter{CaseTags: []string{"悬念开场", "节奏"}}})
	h = hitIDs(resp)
	if !h[e.a1.ID] || !h[e.c1.ID] || h[e.b1.ID] {
		t.Fatalf("case tag OR failed: %v", h)
	}

	resp = e.mustSearch(t, domain.SearchRequest{Query: "开场", Limit: 1})
	if len(resp.Hits) != 1 || resp.Total <= 1 {
		t.Fatalf("limit: hits=%d total=%d", len(resp.Hits), resp.Total)
	}
	if resp.Hits[0].MatchedChunks < 1 || resp.Hits[0].Score <= 0 {
		t.Fatalf("ranking metadata: %+v", resp.Hits[0])
	}
}

func TestIndexLifecycleOnRevisionDeleteRestoreAndRebuild(t *testing.T) {
	e := newSearchEnv(t)
	ctx := e.ctx
	if !hitIDs(e.mustSearch(t, domain.SearchRequest{Query: "折叠手持风扇"}))[e.a1.ID] {
		t.Fatal("precondition search failed")
	}
	upd, err := e.cases.Save(ctx, domain.CaseSaveInput{ID: e.a1.ID, ProductID: e.pa.ID, Title: e.a1.Title, RawText: "现在改用随行保温杯开场，让杯盖自己打开。", Tags: []string{"悬念开场"}})
	if err != nil {
		t.Fatal(err)
	}
	if upd.Revision != 2 {
		t.Fatalf("revision=%d", upd.Revision)
	}
	if h := hitIDs(e.mustSearch(t, domain.SearchRequest{Query: "折叠手持风扇"})); h[e.a1.ID] {
		t.Fatal("old revision still searchable after edit")
	}
	if !hitIDs(e.mustSearch(t, domain.SearchRequest{Query: "随行保温杯"}))[e.a1.ID] {
		t.Fatal("new revision not searchable")
	}
	var chRevs int
	_ = e.db.QueryRowContext(ctx, `SELECT count(DISTINCT case_revision) FROM chunks WHERE case_id=?`, e.a1.ID).Scan(&chRevs)
	if chRevs != 1 {
		t.Fatalf("chunks from multiple revisions remain: %d", chRevs)
	}

	if _, err := e.cases.Restore(ctx, e.a1.ID, 1); err != nil {
		t.Fatal(err)
	}
	if !hitIDs(e.mustSearch(t, domain.SearchRequest{Query: "折叠手持风扇"}))[e.a1.ID] {
		t.Fatal("restored case not searchable")
	}
	d, _ := e.cases.Get(ctx, e.a1.ID)
	if d.Revision != 3 {
		t.Fatalf("restore revision=%d want 3", d.Revision)
	}
	count, err := retrieval.ReindexAllCases(ctx, e.db)
	if err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("reindex count=%d", count)
	}
	var ftsCount, chunkCount int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM search_fts`).Scan(&ftsCount)
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks`).Scan(&chunkCount)
	if ftsCount != chunkCount {
		t.Fatalf("fts/chunks drifted: %d/%d", ftsCount, chunkCount)
	}
	var leaked int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM search_fts WHERE source_id=? AND revision<>3`, e.a1.ID).Scan(&leaked)
	if leaked != 0 {
		t.Fatalf("old fts revision leaked: %d", leaked)
	}
	if !strings.Contains(e.mustSearch(t, domain.SearchRequest{Query: "折叠手持风扇"}).Hits[0].Excerpt, "折叠手持风扇") {
		t.Fatal("excerpt lost query context")
	}

	// Deleting the source must immediately remove its current search rows.
	if err := e.cases.Delete(ctx, e.a1.ID, true); err != nil {
		t.Fatal(err)
	}
	if hitIDs(e.mustSearch(t, domain.SearchRequest{Query: "折叠手持风扇"}))[e.a1.ID] {
		t.Fatal("deleted case still searchable")
	}
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE case_id=?`, e.a1.ID).Scan(&chunkCount)
	if chunkCount != 0 {
		t.Fatalf("deleted case chunks remain: %d", chunkCount)
	}
	count, err = retrieval.ReindexAllCases(ctx, e.db)
	if err != nil || count != 3 {
		t.Fatalf("reindex after delete: count=%d err=%v", count, err)
	}
}
