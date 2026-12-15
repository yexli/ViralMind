package creative

import (
	"encoding/json"
	"strings"
	"testing"

	"viralmind/internal/domain"
)

func agentToolCallReply(t *testing.T, calls ...[2]string) string {
	t.Helper()
	items := make([]map[string]any, 0, len(calls))
	for i, c := range calls {
		items = append(items, map[string]any{"id": "call_" + string(rune('1'+i)), "type": "function", "function": map[string]any{"name": c[0], "arguments": c[1]}})
	}
	b, err := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": nil, "tool_calls": items}, "finish_reason": "tool_calls"}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func agentFinalReply() string {
	return `{"choices":[{"message":{"role":"assistant","content":"证据已足够，停止检索。"},"finish_reason":"stop"}]}`
}

func TestAgentRetrieveUsesWhitelistedSearchAndStops(t *testing.T) {
	e := newChatEnv(t)
	ctx := e.ctx
	profile, _, err := e.models.Resolve(ctx, domain.RoleChat)
	if err != nil {
		t.Fatal(err)
	}
	if !profile.Capabilities.Tools {
		t.Fatal("fake chat capability Tools must be true for this test")
	}
	args, _ := json.Marshal(map[string]any{"query": "纸带 开场", "limit": 3})
	e.fake.setAgentReplies(agentToolCallReply(t, [2]string{"search_cases", string(args)}), agentFinalReply())
	prep := turnPrep{TurnID: "agent-test-turn", SessionID: "agent-test-session", Req: domain.ChatRequest{Mode: "smart", Message: "帮我做一个纸带开场的通勤创意"}, Snapshot: productSnapshotFromProduct(e.product)}
	pl := turnPlan{ScopeUsed: "current", StrengthUsed: "smart", Query: "纸带 开场"}
	seen := map[string]bool{}
	calls := e.svc.agentRetrieve(ctx, prep, &pl, seen)
	if calls != 1 {
		t.Fatalf("agent tool calls=%d want 1", calls)
	}
	if e.fake.agentCallCount() != 2 {
		t.Fatalf("agent chat completions=%d want 2 (tool call + stop)", e.fake.agentCallCount())
	}
	if len(pl.Evidence) == 0 {
		t.Fatal("agent search added no evidence")
	}
	for i, ev := range pl.Evidence {
		if ev.PromptID != "E"+itoaForTest(i+1) {
			t.Fatalf("evidence prompt id=%q at %d", ev.PromptID, i)
		}
		if ev.SourceRole != "auto" || !strings.Contains(ev.Quote, "纸带") {
			t.Fatalf("unexpected evidence %+v", ev)
		}
	}
	foundToolEvent := false
	for _, ev := range e.events {
		if ev["event"] == "chat:tool" && ev["tool"] == "search_cases" && ev["ok"] == true {
			foundToolEvent = true
		}
	}
	if !foundToolEvent {
		t.Fatalf("missing chat:tool event: %+v", e.events)
	}
	// A second tool stage for the same turn would only get remaining budget and dedupe hits.
	if len(pl.Evidence) > agentMaxEvidence {
		t.Fatalf("evidence budget exceeded: %d", len(pl.Evidence))
	}
}

func itoaForTest(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return "10"
}

func TestAgentToolWhitelistStrictArgsAndCallBudget(t *testing.T) {
	e := newChatEnv(t)
	ctx := e.ctx
	defs := agentToolDefinitions()
	if len(defs) != 2 {
		t.Fatalf("whitelist must have exactly two read-only tools, got %d", len(defs))
	}
	names := map[string]bool{}
	for _, d := range defs {
		names[d.Function.Name] = true
		if strings.Contains(strings.ToLower(d.Function.Name), "shell") || strings.Contains(strings.ToLower(d.Function.Name), "file") || strings.Contains(strings.ToLower(d.Function.Name), "http") {
			t.Fatalf("unsafe tool exposed: %s", d.Function.Name)
		}
	}
	if !names["search_cases"] || !names["search_wiki"] {
		t.Fatalf("required whitelist tools missing: %+v", names)
	}
	prep := turnPrep{TurnID: "agent-budget-turn", SessionID: "s", Req: domain.ChatRequest{Mode: "smart", Message: "测试"}, Snapshot: productSnapshotFromProduct(e.product)}
	pl := turnPlan{ScopeUsed: "current", StrengthUsed: "smart"}
	seen := map[string]bool{}
	out := e.svc.runAgentTool(ctx, prep, &pl, seen, "shell_exec", `{"command":"dir"}`)
	if !strings.Contains(out, `"ok":false`) || len(pl.Evidence) != 0 {
		t.Fatalf("non-whitelisted tool returned ok or mutated evidence: %s", out)
	}
	out = e.svc.runAgentTool(ctx, prep, &pl, seen, "search_cases", `{"query":"纸带","scope":"all"}`)
	if !strings.Contains(out, `"ok":false`) || !strings.Contains(out, "schema") || len(pl.Evidence) != 0 {
		t.Fatalf("unknown arg must be schema-rejected: %s", out)
	}
	args, _ := json.Marshal(map[string]any{"query": "纸带 开场", "limit": 3})
	many := make([][2]string, 0, 6)
	for i := 0; i < 6; i++ {
		many = append(many, [2]string{"search_cases", string(args)})
	}
	e.fake.setAgentReplies(agentToolCallReply(t, many...))
	calls := e.svc.agentRetrieve(ctx, prep, &pl, seen)
	if calls != agentMaxToolCalls {
		t.Fatalf("agent tool calls=%d want hard cap %d", calls, agentMaxToolCalls)
	}
	if e.fake.agentCallCount() != 1 {
		t.Fatalf("after hard cap no extra chat round should occur, got %d", e.fake.agentCallCount())
	}
	if len(pl.Evidence) == 0 || len(pl.Evidence) > agentMaxEvidence {
		t.Fatalf("evidence after cap=%d", len(pl.Evidence))
	}
}
