//go:build live_test

package app_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"viralmind/internal/app"
	"viralmind/internal/domain"
	"viralmind/internal/model"
)

type evalProduct struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	ProductTags []string `json:"productTags"`
}
type evalCase struct {
	ID         string   `json:"id"`
	ProductKey string   `json:"productKey"`
	Title      string   `json:"title"`
	RawText    string   `json:"rawText"`
	Tags       []string `json:"tags"`
}
type evalQuery struct {
	ID              string   `json:"id"`
	Query           string   `json:"query"`
	Scope           string   `json:"scope"`
	ProductKey      string   `json:"productKey"`
	RelevantCaseIDs []string `json:"relevantCaseIds"`
	Kind            string   `json:"kind"`
	Note            string   `json:"note"`
}
type evalGenTask struct {
	ID         string `json:"id"`
	ProductKey string `json:"productKey"`
	Prompt     string `json:"prompt"`
}
type evalDataset struct {
	Schema          string        `json:"schema"`
	Products        []evalProduct `json:"products"`
	Cases           []evalCase    `json:"cases"`
	Queries         []evalQuery   `json:"queries"`
	GenerationTasks []evalGenTask `json:"generationTasks"`
}
type evalQueryDetail struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Query        string   `json:"query"`
	Scope        string   `json:"scope"`
	ProductKey   string   `json:"productKey,omitempty"`
	Expected     []string `json:"expected"`
	HitIDs       []string `json:"hitIds"`
	HitTitles    []string `json:"hitTitles"`
	MatchedCount int      `json:"matchedCount"`
	Recall       float64  `json:"recall"`
	Mode         string   `json:"mode"`
	VectorUsed   bool     `json:"vectorUsed"`
	Degraded     bool     `json:"degraded"`
	SourceIssues []string `json:"sourceIssues"`
	Error        string   `json:"error,omitempty"`
}
type evalBaseline struct {
	Name                 string            `json:"name"`
	Label                string            `json:"label"`
	Queries              []evalQueryDetail `json:"queries"`
	MacroRecall          float64           `json:"macroRecall"`
	NonEmptyQueries      int               `json:"nonEmptyQueries"`
	ZeroRelevantQueries  int               `json:"zeroRelevantQueries"`
	ZeroRelevantWithHits int               `json:"zeroRelevantWithHits"`
	SourceIssueCount     int               `json:"sourceIssueCount"`
	SourceTruthCheck     bool              `json:"sourceTruthCheck"`
}
type evalDirectResult struct {
	ID           string `json:"id"`
	Ok           bool   `json:"ok"`
	FinishReason string `json:"finishReason,omitempty"`
	Chars        int    `json:"chars"`
	SHA256       string `json:"sha256,omitempty"`
	Content      string `json:"content,omitempty"`
	Error        string `json:"error,omitempty"`
}
type evalResult struct {
	Dataset          string             `json:"dataset"`
	GeneratedAt      string             `json:"generatedAt"`
	FTS              evalBaseline       `json:"fts"`
	Hybrid           evalBaseline       `json:"hybrid"`
	GlobalFTS        evalBaseline       `json:"globalFts"`
	GlobalHybrid     evalBaseline       `json:"globalHybrid"`
	DirectGeneration []evalDirectResult `json:"directGeneration"`
	Notes            []string           `json:"notes"`
}

func loadEvalDataset(t *testing.T) (evalDataset, string) {
	p := strings.TrimSpace(os.Getenv("VIRALMIND_EVAL_FILE"))
	if p == "" {
		p = filepath.Join("..", "..", "docs", "engineering", "eval", "testset-v2.json")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read eval dataset %s: %v", p, err)
	}
	var ds evalDataset
	if err := json.Unmarshal(b, &ds); err != nil {
		t.Fatal(err)
	}
	if len(ds.Cases) != 30 || len(ds.Queries) != 20 || len(ds.Products) != 3 {
		t.Fatalf("unexpected dataset size cases=%d queries=%d products=%d", len(ds.Cases), len(ds.Queries), len(ds.Products))
	}
	return ds, p
}
func evalPercent(v float64) float64 { return math.Round(v*10000) / 100 }
func evalUniq(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func runEvalBaseline(t *testing.T, ctx context.Context, rt *app.Runtime, ds evalDataset, products map[string]string, revs map[string]int, labelToDB, dbToLabel map[string]string, name, label string, forceAll bool) evalBaseline {
	b := evalBaseline{Name: name, Label: label, Queries: make([]evalQueryDetail, 0, len(ds.Queries))}
	for _, q := range ds.Queries {
		f := domain.SearchFilter{Scope: q.Scope}
		if q.Scope == "current" {
			f.ProductID = products[q.ProductKey]
		}
		if forceAll {
			f = domain.SearchFilter{Scope: "all"}
		}
		resp, err := rt.Search.Search(ctx, domain.SearchRequest{Query: q.Query, Filter: f, Limit: 10})
		d := evalQueryDetail{ID: q.ID, Kind: q.Kind, Query: q.Query, Scope: q.Scope, ProductKey: q.ProductKey, Expected: append([]string(nil), q.RelevantCaseIDs...)}
		if err != nil {
			d.Error = err.Error()
			b.Queries = append(b.Queries, d)
			continue
		}
		d.Mode = resp.Mode
		d.VectorUsed = resp.VectorUsed
		d.Degraded = resp.Degraded
		hitLabels := []string{}
		hitDB := map[string]bool{}
		seen := map[string]bool{}
		for _, h := range resp.Hits {
			lbl := dbToLabel[h.SourceID]
			if lbl == "" {
				lbl = h.SourceID
			}
			hitLabels = append(hitLabels, lbl)
			d.HitTitles = append(d.HitTitles, h.Title)
			hitDB[h.SourceID] = true
			if seen[h.SourceID] {
				d.SourceIssues = append(d.SourceIssues, "duplicate source "+lbl)
			}
			seen[h.SourceID] = true
			if h.SourceKind != "case" {
				d.SourceIssues = append(d.SourceIssues, "unexpected kind "+h.SourceKind)
			}
			if rev, ok := revs[h.SourceID]; !ok {
				d.SourceIssues = append(d.SourceIssues, "unknown case "+lbl)
			} else if rev != h.Revision {
				d.SourceIssues = append(d.SourceIssues, fmt.Sprintf("revision mismatch %s got %d current %d", lbl, h.Revision, rev))
			}
			if !forceAll && q.Scope == "current" && h.ProductID != f.ProductID {
				d.SourceIssues = append(d.SourceIssues, "scope leak "+lbl)
			}
		}
		d.HitIDs = hitLabels
		rel := evalUniq(q.RelevantCaseIDs)
		matched := 0
		for _, lbl := range rel {
			if hitDB[labelToDB[lbl]] {
				matched++
			}
		}
		d.MatchedCount = matched
		if len(rel) > 0 {
			d.Recall = float64(matched) / float64(len(rel))
			b.MacroRecall += d.Recall
			b.NonEmptyQueries++
		} else {
			b.ZeroRelevantQueries++
			if len(d.HitIDs) > 0 {
				b.ZeroRelevantWithHits++
			}
		}
		b.SourceIssueCount += len(d.SourceIssues)
		b.Queries = append(b.Queries, d)
	}
	if b.NonEmptyQueries > 0 {
		b.MacroRecall = evalPercent(b.MacroRecall / float64(b.NonEmptyQueries))
	}
	b.SourceTruthCheck = b.SourceIssueCount == 0
	for _, d := range b.Queries {
		if d.Error != "" {
			t.Logf("%s %s ERROR %s", name, d.ID, d.Error)
			continue
		}
		t.Logf("%s %s kind=%s scope=%s recall=%.2f matched=%d/%d hits=%v mode=%s vector=%v degraded=%v", name, d.ID, d.Kind, d.Scope, d.Recall, d.MatchedCount, len(d.Expected), d.HitIDs, d.Mode, d.VectorUsed, d.Degraded)
	}
	t.Logf("%s SUMMARY macroRecall=%.2f%% nonEmpty=%d zeroRelevant=%d zeroRelevantWithHits=%d sourceIssues=%d", name, b.MacroRecall, b.NonEmptyQueries, b.ZeroRelevantQueries, b.ZeroRelevantWithHits, b.SourceIssueCount)
	return b
}

func evalKeyFromEnv(t *testing.T, env string) string {
	t.Helper()
	p := strings.TrimSpace(os.Getenv(env))
	if p == "" {
		t.Skip("live eval opt-in missing " + env)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", env, err)
	}
	k := strings.TrimSpace(string(b))
	if k == "" {
		t.Fatalf("empty key file %s", env)
	}
	return k
}

func TestLiveEvalV2RecallAndDirectGeneration(t *testing.T) {
	ds, dsPath := loadEvalDataset(t)
	dsKey := evalKeyFromEnv(t, "VIRALMIND_LIVE_DS_KEY_FILE")
	sfKey := evalKeyFromEnv(t, "VIRALMIND_LIVE_SF_KEY_FILE")
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	rt, err := app.Open(ctx, app.Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cc := context.WithTimeout(context.Background(), 20*time.Second)
		defer cc()
		_ = rt.Close(c)
	}()
	if err := rt.Start(ctx); err != nil {
		t.Fatal(err)
	}
	st, err := rt.Settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	st.AutoAnalyze = false
	st.AutoWiki = false
	if _, err := rt.Settings.Save(ctx, st); err != nil {
		t.Fatal(err)
	}
	asset, err := rt.Products.ImportImage(ctx, livePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	products := map[string]string{}
	for _, p := range ds.Products {
		d, err := rt.Products.Save(ctx, domain.ProductInput{Name: p.Name, Description: p.Category, ImageAssetID: asset.ID, Tags: p.ProductTags})
		if err != nil {
			t.Fatalf("save product %s: %v", p.Key, err)
		}
		products[p.Key] = d.ID
	}
	revs := map[string]int{}
	labelToDB := map[string]string{}
	dbToLabel := map[string]string{}
	for _, c := range ds.Cases {
		d, err := rt.Cases.Save(ctx, domain.CaseSaveInput{ProductID: products[c.ProductKey], Title: c.Title, RawText: c.RawText, Tags: c.Tags})
		if err != nil {
			t.Fatalf("save eval case %s: %v", c.ID, err)
		}
		revs[d.ID] = d.Revision
		labelToDB[c.ID] = d.ID
		dbToLabel[d.ID] = c.ID
	}
	t.Logf("EVAL corpus: 3 products, 30 cases, 20 queries loaded from %s; knowledge analysis/wiki disabled for baseline", dsPath)
	fts := runEvalBaseline(t, ctx, rt, ds, products, revs, labelToDB, dbToLabel, "FTS", "keyword-only baseline (no embedding assigned, declared scopes)", false)
	globalFTS := runEvalBaseline(t, ctx, rt, ds, products, revs, labelToDB, dbToLabel, "GLOBAL-FTS", "keyword-only, scope ignored for discriminative Recall@10 over 30 cases", true)
	// Configure real SiliconFlow bge-m3 embedding and build the generation before hybrid baseline.
	eprof, err := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "SiliconFlow BGE-M3 eval", Protocol: "openai", BaseURL: "https://api.siliconflow.cn/v1", Model: "BAAI/bge-m3", APIKey: sfKey})
	if err != nil {
		t.Fatal(err)
	}
	ers, err := rt.Models.Verify(ctx, eprof.ID)
	if err != nil || !ers.OK || !ers.Capabilities.Embedding {
		t.Fatalf("embedding verify: %+v err=%v", ers, err)
	}
	t.Logf("EVAL embedding probe ok=%v dimension=%d", ers.OK, ers.Dimension)
	sw, err := rt.Vectors.SwitchToProfile(ctx, eprof.ID)
	if err != nil || sw.Status != "building" {
		t.Fatalf("switch embedding: %+v err=%v", sw, err)
	}
	payload, _ := json.Marshal(map[string]any{"type": "embedding", "generationId": sw.Generation.ID})
	if _, _, err := rt.Tasks.Enqueue(ctx, "rebuild", "eval-embedding:"+sw.Generation.ID, string(payload), time.Time{}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Minute)
	var gen domain.EmbeddingGeneration
	for {
		gen, err = rt.Vectors.GetGeneration(ctx, sw.Generation.ID)
		if err != nil {
			t.Fatal(err)
		}
		if gen.State == "active" || gen.State == "failed" {
			break
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if gen.State != "active" {
		t.Fatalf("embedding generation state=%s error=%s", gen.State, gen.Error)
	}
	t.Logf("EVAL embedding generation active id=%s dimension=%d model=%s", gen.ID, gen.Dimension, gen.Model)
	hybrid := runEvalBaseline(t, ctx, rt, ds, products, revs, labelToDB, dbToLabel, "HYBRID", "real bge-m3 hybrid-rrf baseline (declared scopes)", false)
	globalHybrid := runEvalBaseline(t, ctx, rt, ds, products, revs, labelToDB, dbToLabel, "GLOBAL-HYBRID", "real bge-m3 hybrid-rrf, scope ignored for discriminative Recall@10 over 30 cases", true)
	// Direct generation baseline: three tasks with no retrieval context, real DeepSeek Flash.
	cprof, err := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "DeepSeek Flash eval", Protocol: "openai", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-flash", APIKey: dsKey})
	if err != nil {
		t.Fatal(err)
	}
	cr, err := rt.Models.Verify(ctx, cprof.ID)
	if err != nil || !cr.OK || !cr.Capabilities.Chat {
		t.Fatalf("chat verify: %+v err=%v", cr, err)
	}
	t.Logf("EVAL chat probe ok=%v caps=%+v", cr.OK, cr.Capabilities)
	if err := rt.Models.Assign(ctx, domain.RoleChat, cprof.ID); err != nil {
		t.Fatal(err)
	}
	chp, chKey, err := rt.Models.Resolve(ctx, domain.RoleChat)
	if err != nil {
		t.Fatal(err)
	}
	client := model.NewClient(chp.BaseURL, chKey, chp.Model)
	direct := make([]evalDirectResult, 0, len(ds.GenerationTasks))
	for _, task := range ds.GenerationTasks {
		msgs := []model.ChatMessage{{Role: "system", Content: "你是短视频创意助手。只输出一个 JSON 对象，含 title、hook、development、ending、visualNotes、segments（startSec,endSec,label,content）。不要引用未提供的案例证据；不要编造产品参数。"}, {Role: "user", Content: task.Prompt}}
		tmp := 0.4
		res, cerr := client.Chat(ctx, model.ChatRequest{Messages: msgs, Temperature: &tmp, MaxTokens: 2000})
		dr := evalDirectResult{ID: task.ID}
		if cerr != nil {
			dr.Error = cerr.Error()
			direct = append(direct, dr)
			t.Logf("DIRECT %s ERROR %s", task.ID, cerr.Error())
			continue
		}
		dr.Ok = true
		dr.FinishReason = res.FinishReason
		dr.Content = res.Content
		dr.Chars = len([]rune(res.Content))
		h := sha256.Sum256([]byte(res.Content))
		dr.SHA256 = hex.EncodeToString(h[:])
		direct = append(direct, dr)
		t.Logf("DIRECT %s ok=true finish=%s chars=%d sha=%s preview=%q", task.ID, dr.FinishReason, dr.Chars, dr.SHA256[:16], trimLive(res.Content, 120))
	}
	result := evalResult{Dataset: "docs/engineering/eval/testset-v2.json", GeneratedAt: time.Now().UTC().Format(time.RFC3339), FTS: fts, Hybrid: hybrid, GlobalFTS: globalFTS, GlobalHybrid: globalHybrid, DirectGeneration: direct, Notes: []string{"Synthetic dataset generated by deepseek-flash; query relevance labels are machine-generated drafts, not human-verified ground truth.", "Scoped FTS/HYBRID respect the query declared scope (current product=10 cases, so Recall@10 is trivially saturated); headline Recall@10 uses GLOBAL-FTS/GLOBAL-HYBRID over all 30 cases with scope ignored.", "FTS baseline = keyword-only before embedding assignment; HYBRID = real SiliconFlow BAAI/bge-m3 generation active (without reranker).", "DirectGeneration = 3 tasks, simple no-retrieval prompt; outputs saved as raw text only, not human-scored.", "Auto analysis/wiki disabled; this is an A27a-style retrieval + direct-generation baseline, not a full A27 blind evaluation."}}
	if out := strings.TrimSpace(os.Getenv("VIRALMIND_EVAL_RESULT_FILE")); out != "" {
		b, _ := json.MarshalIndent(result, "", "  ")
		if err := os.WriteFile(out, b, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("EVAL result wrote %s (%d bytes)", out, len(b))
	}
	if fts.SourceIssueCount != 0 || hybrid.SourceIssueCount != 0 {
		t.Fatalf("source/scope validation failed: fts=%d hybrid=%d", fts.SourceIssueCount, hybrid.SourceIssueCount)
	}
	t.Logf("EVAL COMPLETE scopedFtsRecall=%.2f%% scopedHybridRecall=%.2f%% globalFtsRecall=%.2f%% globalHybridRecall=%.2f%% globalFtsZeroHits=%d/%d globalHybridZeroHits=%d/%d directOk=%d/%d", fts.MacroRecall, hybrid.MacroRecall, globalFTS.MacroRecall, globalHybrid.MacroRecall, globalFTS.ZeroRelevantWithHits, globalFTS.ZeroRelevantQueries, globalHybrid.ZeroRelevantWithHits, globalHybrid.ZeroRelevantQueries, countDirectOK(direct), len(direct))
}

func countDirectOK(in []evalDirectResult) int {
	n := 0
	for _, d := range in {
		if d.Ok {
			n++
		}
	}
	return n
}
