package creative

import (
	"strings"
	"testing"
	"time"

	"viralmind/internal/domain"
)

func TestIterationPreservesParentInheritsBriefAndNotesProductRevision(t *testing.T) {
	e := newChatEnv(t)
	ctx := e.ctx
	e.fake.setQueue(validReplyForTest(e.factID, []string{"E1"}, 15))
	st, err := e.svc.StartChat(ctx, domain.ChatRequest{ProductID: e.product.ID, Message: "给折叠手持风扇写 15 秒通勤创意。", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15, Restrictions: []string{"不露脸"}}})
	if err != nil {
		t.Fatal(err)
	}
	tv := e.waitTurn(t, st.TurnID, 4*time.Second)
	if tv.State != "succeeded" || len(tv.Creatives) != 1 {
		t.Fatalf("base turn: %+v", tv)
	}
	base := tv.Creatives[0]

	p, _ := e.products.Get(ctx, e.product.ID)
	facts := make([]domain.ProductFactInput, 0, len(p.Facts))
	for _, f := range p.Facts {
		facts = append(facts, domain.ProductFactInput{ID: f.ID, Kind: f.Kind, Text: f.Text})
	}
	tags := make([]string, 0, len(p.Tags))
	for _, x := range p.Tags {
		tags = append(tags, x.Name)
	}
	newP, err := e.products.Save(ctx, domain.ProductInput{ID: p.ID, Name: p.Name, Description: "修订后的产品说明", ImageAssetID: p.ImageAssetID, Tags: tags, Facts: facts})
	if err != nil {
		t.Fatal(err)
	}
	if newP.Revision <= p.Revision {
		t.Fatalf("revision did not advance: %d -> %d", p.Revision, newP.Revision)
	}

	e.fake.setQueue(validReplyForTest(e.factID, []string{"E1"}, 15))
	ir, err := e.svc.IterateCreative(ctx, base.ID, "sharpen_hook", "只强化开场钩子")
	if err != nil {
		t.Fatalf("iterate: %v", err)
	}
	tv2 := e.waitTurn(t, ir.TurnID, 4*time.Second)
	if tv2.State != "succeeded" || len(tv2.Creatives) != 1 {
		t.Fatalf("iteration turn: %+v", tv2)
	}
	child := tv2.Creatives[0]
	if child.ID == base.ID || child.ParentVersionID != base.ID || child.CreativeID != base.CreativeID || child.VersionNo != base.VersionNo+1 {
		t.Fatalf("child linkage: base=%+v child=%+v", base, child)
	}
	if !strings.Contains(child.UserInstruction, "强化开场钩子") || !strings.Contains(child.UserInstruction, "只强化开场钩子") {
		t.Fatalf("instruction: %q", child.UserInstruction)
	}
	if len(child.Evidence) == 0 || child.Evidence[0].SourceID != e.caseDetail.ID {
		t.Fatalf("child evidence not independent/readable: %+v", child.Evidence)
	}
	if tv2.Brief.DurationSec != 15 || len(tv2.Brief.Restrictions) != 1 || tv2.Brief.Restrictions[0] != "不露脸" {
		t.Fatalf("brief not inherited: %+v", tv2.Brief)
	}
	if !strings.Contains(tv2.Reply, "产品档案已从 v1 更新到 v2") {
		t.Fatalf("revision notice missing: %q", tv2.Reply)
	}
	old, _ := e.svc.GetVersion(ctx, base.ID)
	if old.VersionNo != 1 || old.ParentVersionID != "" || old.ID != base.ID {
		t.Fatalf("parent mutated: %+v", old)
	}
	bodies := e.fake.bodies()
	if len(bodies) == 0 || !strings.Contains(bodies[0], "【父版创意") || !strings.Contains(bodies[0], "本次为创意迭代") || !strings.Contains(bodies[0], "产品档案在父版之后已修订") {
		t.Fatal("iteration prompt context missing")
	}
	all, err := e.svc.ListCreativeVersions(ctx, domain.CreativeListFilter{SessionID: st.SessionID})
	if err != nil || len(all) != 2 {
		t.Fatalf("session versions=%d err=%v", len(all), err)
	}
	if _, err := e.svc.IterateCreative(ctx, base.ID, "not_a_direction", "x"); err == nil {
		t.Fatal("invalid direction accepted")
	}
	if _, err := e.svc.IterateCreative(ctx, base.ID, "custom", ""); err == nil {
		t.Fatal("empty custom instruction accepted")
	}
}
