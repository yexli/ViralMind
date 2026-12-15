package creative

import (
	"context"
	"database/sql"
	"testing"

	"viralmind/internal/retrieval"
)

// Regression: wiki evidence lookup used to query the single sqlite connection while
// a rows cursor was open, deadlocking the creative turn in streaming state.
func TestWikiEvidenceSearchDoesNotDeadlockWithScopeLookup(t *testing.T) {
	e := newChatEnv(t)
	ctx := context.Background()
	wikiID := "wiki-deadlock-regression"
	now := "2026-12-16T00:00:00Z"
	const doc = "用纸带引导视线并展示折叠风扇的桌面方法。"
	err := e.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_pages(id,normalized_topic,category,current_revision,state,title,created_at,updated_at) VALUES(?,?,?,1,'ready',?,?,?)`, wikiID, "纸带引导", "structure", "纸带引导测试经验", now, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_revisions(wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,created_at,model,template_version) VALUES(?,1,?,?,?,?,?,'single_case',?,'fake','wiki-induction-v1')`, wikiID, "纸带引导测试经验", doc, "桌面场景", "迁移到同类桌面产品", "单案例观察", now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_sources(wiki_id,revision,ordinal,case_id,case_revision,start_rune,end_rune,excerpt_hash,quote,created_at) VALUES(?,1,0,?,1,0,1,?,?,?)`, wikiID, e.caseDetail.ID, "hash", "镜头先拍纸带飘起。", now); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = e.db.WithWrite(ctx, func(tx *sql.Tx) error {
		return retrieval.IndexWikiRevisionTx(ctx, tx, retrieval.WikiIndexInput{WikiID: wikiID, Revision: 1, Title: "纸带引导测试经验", CategoryLabel: "视频结构", Method: doc, Conditions: "桌面场景", Transfer: "迁移到同类桌面产品", Limitations: "单案例观察", CreatedAt: now})
	})
	if err != nil {
		t.Fatal(err)
	}
	hits := searchWikiHits(ctx, e.db.DB, "纸带 引导", "current", e.product.ID, 5)
	if len(hits) == 0 {
		t.Fatal("wiki evidence hit not found")
	}
	if hits[0].SourceKind != "wiki" || hits[0].SourceID != wikiID {
		t.Fatalf("hit=%+v", hits[0])
	}
	if !wikiScopeAllowed(ctx, e.db.DB, "current", e.product.ID, wikiID, 1) {
		t.Fatal("same-product wiki was not in scope")
	}
}
