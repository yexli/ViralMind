package creative

import (
	"encoding/json"
	"testing"
	"time"

	"viralmind/internal/domain"
)

func TestFeedbackVersionLinkedZeroVsUnfilledAndMultipleObservations(t *testing.T) {
	e := newChatEnv(t)
	ctx := e.ctx
	e.fake.setQueue(validReplyForTest(e.factID, []string{"E1"}, 15))
	st, err := e.svc.StartChat(ctx, domain.ChatRequest{ProductID: e.product.ID, Message: "给折叠手持风扇写 15 秒通勤创意。", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv := e.waitTurn(t, st.TurnID, 4*time.Second)
	if tv.State != "succeeded" || len(tv.Creatives) != 1 {
		t.Fatalf("turn: %+v", tv)
	}
	vid := tv.Creatives[0].ID
	pdate := "2026-12-01"
	zero := 0
	f1, err := e.svc.AddFeedback(ctx, domain.CreativeFeedbackInput{VersionID: vid, PublishedAt: &pdate, Views: &zero, Note: "首次手动观察"})
	if err != nil {
		t.Fatal(err)
	}
	if f1.Views == nil || *f1.Views != 0 || f1.Transactions != nil || f1.PublishedAt == nil || *f1.PublishedAt != pdate {
		t.Fatalf("zero/unfilled not distinct: %+v", f1)
	}
	b, _ := json.Marshal(f1)
	var obj map[string]any
	_ = json.Unmarshal(b, &obj)
	if _, ok := obj["transactions"]; ok {
		t.Fatalf("unfilled transactions serialized: %s", b)
	}
	if obj["views"] != float64(0) {
		t.Fatalf("zero views lost: %s", b)
	}
	f2, err := e.svc.AddFeedback(ctx, domain.CreativeFeedbackInput{VersionID: vid, Transactions: &zero, Note: "第二次观察"})
	if err != nil {
		t.Fatal(err)
	}
	if f2.Views != nil || f2.Transactions == nil || *f2.Transactions != 0 {
		t.Fatalf("second observation: %+v", f2)
	}
	list, err := e.svc.ListFeedback(ctx, vid)
	if err != nil || len(list) != 2 {
		t.Fatalf("list=%d err=%v", len(list), err)
	}
	var rawViews, rawTx sqlNullForTest
	_ = rawViews
	_ = rawTx
	var n int
	if err := e.db.QueryRowContext(ctx, `SELECT count(*) FROM creative_feedback WHERE version_id=? AND transactions IS NULL AND views=0`, vid).Scan(&n); err != nil || n != 1 {
		t.Fatalf("NULL/0 persistence: %d %v", n, err)
	}
	neg := -1
	if _, err := e.svc.AddFeedback(ctx, domain.CreativeFeedbackInput{VersionID: vid, Views: &neg}); err == nil {
		t.Fatal("negative views accepted")
	}
	bad := "not-a-date"
	if _, err := e.svc.AddFeedback(ctx, domain.CreativeFeedbackInput{VersionID: vid, PublishedAt: &bad}); err == nil {
		t.Fatal("bad date accepted")
	}
	if _, err := e.svc.AddFeedback(ctx, domain.CreativeFeedbackInput{VersionID: "missing"}); err == nil {
		t.Fatal("bad version accepted")
	}
	if err := e.svc.DeleteFeedback(ctx, f1.ID); err != nil {
		t.Fatal(err)
	}
	list, _ = e.svc.ListFeedback(ctx, vid)
	if len(list) != 1 {
		t.Fatalf("after delete list=%d", len(list))
	}
}

type sqlNullForTest int
