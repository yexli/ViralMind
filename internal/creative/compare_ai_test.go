package creative

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"viralmind/internal/domain"
)

func aiCompareReplyForTest(n int) string {
	ins := make([]any, 0, n)
	for i := 0; i < n; i++ {
		ins = append(ins, map[string]any{
			"index": i, "summary": "候选与基准都围绕纸带开场，但结构不同。",
			"dimensions": []any{
				map[string]any{"key": "hook", "level": "high", "reason": "都让纸带先动起来，再引向产品"},
				map[string]any{"key": "structure", "level": "medium", "reason": "基准先演示折叠，候选把折叠放到结尾"},
				map[string]any{"key": "visual", "level": "low", "reason": "候选只写标题变化，缺少镜头细节"},
				map[string]any{"key": "marketing", "level": "low", "reason": "两者都提到折叠卖点，候选未展开桌面放置"},
			},
			"suggestions": []any{"把折叠后的桌面放置动作加入 3–6 秒段落，拉开与基准的结构差异。", "补充只拍手部与桌面的镜头描述。"},
		})
	}
	b, _ := json.Marshal(map[string]any{"summary": "候选开场与基准相近，差异主要在中段结构与产品表达。", "insights": ins})
	return string(b)
}

func seedCompareTurn(t *testing.T) (*chatEnv, domain.TurnView) {
	t.Helper()
	e := newChatEnv(t)
	e.fake.setQueue(cloneCreativeReply(t, e.factID, 15, "AI 复核候选用例"))
	st, err := e.svc.StartChat(e.ctx, domain.ChatRequest{ProductID: e.product.ID, Message: "用纸带和折叠手持风扇写 15 秒通勤创意，不露脸不口播。", Count: 2, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv := e.waitTurn(t, st.TurnID, 4*time.Second)
	if tv.State != "succeeded" || len(tv.Creatives) != 2 {
		t.Fatalf("turn: %+v", tv)
	}
	return e, tv
}

func TestCompareCreativeIncludesValidatedAIAnalysis(t *testing.T) {
	e, tv := seedCompareTurn(t)
	e.fake.setAICompareReplies(aiCompareReplyForTest(2))
	rep, err := e.svc.CompareCreative(e.ctx, tv.Creatives[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if rep.AIAnalysis == nil || rep.AIAnalysis.Status != "completed" {
		t.Fatalf("ai analysis=%+v", rep.AIAnalysis)
	}
	ai := rep.AIAnalysis
	if ai.Summary == "" || ai.Model == "" || ai.TemplateVersion != "compare-ai-v1" || ai.Limitations == "" {
		t.Fatalf("ai metadata missing: %+v", ai)
	}
	if len(ai.Insights) != 2 {
		t.Fatalf("insights=%d", len(ai.Insights))
	}
	ids := map[string]bool{}
	for _, c := range rep.Candidates {
		ids[c.ID] = true
	}
	for _, in := range ai.Insights {
		if !ids[in.CandidateID] {
			t.Fatalf("unknown candidate id %q", in.CandidateID)
		}
		if len(in.Dimensions) != 4 || in.Summary == "" || len(in.Suggestions) == 0 {
			t.Fatalf("bad insight: %+v", in)
		}
		for _, d := range in.Dimensions {
			if d.Label == "" || d.Reason == "" {
				t.Fatalf("bad dim: %+v", d)
			}
		}
	}
	for _, c := range rep.Candidates {
		if len(c.Dimensions) != 4 {
			t.Fatalf("local dims lost: %+v", c)
		}
	}
}

func TestCompareCreativeAIFallbackOnInvalidOutput(t *testing.T) {
	e, tv := seedCompareTurn(t)
	e.fake.setAICompareReplies("not json", "still not json")
	rep, err := e.svc.CompareCreative(e.ctx, tv.Creatives[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if rep.AIAnalysis == nil || rep.AIAnalysis.Status != "failed" || !strings.Contains(rep.AIAnalysis.Error, "schema") {
		t.Fatalf("ai fallback=%+v", rep.AIAnalysis)
	}
	if len(rep.Candidates) == 0 {
		t.Fatal("local candidates disappeared on AI failure")
	}
	for _, c := range rep.Candidates {
		if len(c.Dimensions) != 4 {
			t.Fatalf("local dims lost: %+v", c)
		}
	}
}
