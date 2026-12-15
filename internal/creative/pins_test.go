package creative

import (
	"strings"
	"testing"
	"time"

	"viralmind/internal/domain"
)

func TestPinUsedAsManualEvidenceAndScopeOrRevisionConflictBlocks(t *testing.T) {
	e := newChatEnv(t)
	ctx := e.ctx
	sd, err := e.svc.CreateSession(ctx, e.product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sd.Pins) != 0 {
		t.Fatalf("new session pins=%d", len(sd.Pins))
	}
	pins, err := e.svc.SetPins(ctx, sd.Session.ID, []domain.PinInput{{SourceKind: "case", SourceID: e.caseDetail.ID}})
	if err != nil || len(pins) != 1 || pins[0].Title == "" || pins[0].Revision != 1 {
		t.Fatalf("set pins: %+v err=%v", pins, err)
	}
	got, err := e.svc.GetSession(ctx, sd.Session.ID)
	if err != nil || len(got.Pins) != 1 {
		t.Fatalf("session pins missing: %+v err=%v", got.Pins, err)
	}

	e.fake.setQueue(validReplyForTest(e.factID, []string{"E1"}, 15))
	st, err := e.svc.StartChat(ctx, domain.ChatRequest{SessionID: sd.Session.ID, Message: "给折叠手持风扇写 15 秒通勤创意。", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv := e.waitTurn(t, st.TurnID, 4*time.Second)
	if tv.State != "succeeded" || len(tv.Creatives) != 1 {
		t.Fatalf("pinned turn: %+v", tv)
	}
	if len(tv.References) == 0 || !tv.References[0].Pinned || tv.References[0].SourceRole != "manual" || !tv.References[0].Used {
		t.Fatalf("pinned reference not manual/used: %+v", tv.References)
	}
	if len(tv.Creatives[0].Evidence) != 1 || tv.Creatives[0].Evidence[0].SourceRole != "manual" {
		t.Fatalf("evidence role: %+v", tv.Creatives[0].Evidence)
	}
	bodies := e.fake.bodies()
	if len(bodies) != 1 || !strings.Contains(bodies[0], "来源角色=manual（手动指定）") {
		t.Fatalf("prompt did not mark manual pin")
	}

	// An out-of-scope manual reference is rejected, never silently widened.
	a, _ := e.products.ImportImage(ctx, pngBytes(t))
	p2, _ := e.products.Save(ctx, domain.ProductInput{Name: "其他产品", ImageAssetID: a.ID, Tags: []string{"别的"}})
	c2, err := e.cases.Save(ctx, domain.CaseSaveInput{ProductID: p2.ID, Title: "其他案例", RawText: "其他产品的独立案例原文。"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.svc.SetPins(ctx, sd.Session.ID, []domain.PinInput{{SourceKind: "case", SourceID: c2.ID}}); err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(validReplyForTest(e.factID, []string{"E1"}, 15))
	st, err = e.svc.StartChat(ctx, domain.ChatRequest{SessionID: sd.Session.ID, Message: "再给折叠手持风扇写一个创意。", Scope: "current", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv = e.waitTurn(t, st.TurnID, 3*time.Second)
	if tv.State != "failed" || tv.ErrorCode != "CONFLICT" || !strings.Contains(tv.Error, "超出本轮范围") || len(tv.Creatives) != 0 {
		t.Fatalf("scope conflict not blocked: %+v", tv)
	}

	// A revision changed after pinning makes the pin stale.
	if _, err = e.svc.SetPins(ctx, sd.Session.ID, []domain.PinInput{{SourceKind: "case", SourceID: e.caseDetail.ID}}); err != nil {
		t.Fatal(err)
	}
	if _, err = e.cases.Save(ctx, domain.CaseSaveInput{ID: e.caseDetail.ID, ProductID: e.product.ID, Title: "新版", RawText: "纸带开场之后产品进入画面，但原文已经改动。"}); err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(validReplyForTest(e.factID, []string{"E1"}, 15))
	st, err = e.svc.StartChat(ctx, domain.ChatRequest{SessionID: sd.Session.ID, Message: "写第三个创意。", Scope: "current", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv = e.waitTurn(t, st.TurnID, 3*time.Second)
	if tv.State != "failed" || tv.ErrorCode != "CONFLICT" || !strings.Contains(tv.Error, "已修订") {
		t.Fatalf("stale pin not blocked: %+v", tv)
	}
	if len(tv.References) != 0 {
		t.Fatal("stale pin should not be written as supplied evidence")
	}

	cleared, err := e.svc.SetPins(ctx, sd.Session.ID, []domain.PinInput{})
	if err != nil || len(cleared) != 0 {
		t.Fatalf("clear pins: %+v err=%v", cleared, err)
	}
}
