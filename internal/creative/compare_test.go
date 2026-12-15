package creative

import (
	"encoding/json"
	"testing"
	"time"

	"viralmind/internal/domain"
)

func cloneCreativeReply(t *testing.T, factID string, d int, secondTitle string) string {
	t.Helper()
	var root map[string]any
	if err := json.Unmarshal([]byte(validReplyForTest(factID, []string{"E1"}, d)), &root); err != nil {
		t.Fatal(err)
	}
	arr := root["creatives"].([]any)
	var base map[string]any
	_ = json.Unmarshal([]byte(mustJSONMarshal(arr[0])), &base)
	cp := map[string]any{}
	for k, v := range base {
		cp[k] = v
	}
	cp["title"] = secondTitle
	root["creatives"] = append(arr, cp)
	b, _ := json.Marshal(root)
	return string(b)
}
func mustJSONMarshal(v any) []byte { b, _ := json.Marshal(v); return b }

func TestCompareIncludesSameBatchAndCasesWithFourDimensionsNoFakePercent(t *testing.T) {
	e := newChatEnv(t)
	ctx := e.ctx
	e.fake.setQueue(cloneCreativeReply(t, e.factID, 15, "同结构不同标题"))
	st, err := e.svc.StartChat(ctx, domain.ChatRequest{ProductID: e.product.ID, Message: "用纸带和折叠手持风扇写 15 秒通勤创意，不露脸不口播。", Count: 2, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv := e.waitTurn(t, st.TurnID, 4*time.Second)
	if tv.State != "succeeded" || len(tv.Creatives) != 2 {
		t.Fatalf("turn: %+v", tv)
	}
	rep, err := e.svc.CompareCreative(ctx, tv.Creatives[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Candidates) == 0 {
		t.Fatal("no candidates")
	}
	foundBatch, foundCase := false, false
	for _, c := range rep.Candidates {
		if c.ID == tv.Creatives[0].ID {
			t.Fatal("self included")
		}
		if len(c.Dimensions) != 4 {
			t.Fatalf("dimensions=%d", len(c.Dimensions))
		}
		if c.Kind == "creative" && c.Group == "same_batch" {
			foundBatch = true
			if c.Title != "同结构不同标题" {
				t.Fatalf("same batch title=%s", c.Title)
			}
			if c.Overall != "high" {
				t.Fatalf("identical structure not high: %+v", c)
			}
		}
		if c.Kind == "case" {
			foundCase = true
		}
	}
	if !foundBatch || !foundCase {
		t.Fatalf("groups missing: batch=%v case=%v counts=%+v", foundBatch, foundCase, rep.Counts)
	}
	if len(rep.Candidates) > 12 {
		t.Fatal("too many candidates")
	}
	if rep.Counts["same_batch"] < 1 || rep.Counts["case"] < 1 {
		t.Fatalf("counts=%+v", rep.Counts)
	}
}
