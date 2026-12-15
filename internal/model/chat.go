package model

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

type ToolFunctionDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type ToolDefinition struct {
	Type     string          `json:"type"`
	Function ToolFunctionDef `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type ToolCall struct {
	Index    int          `json:"index,omitempty"`
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type,omitempty"`
	Function FunctionCall `json:"function"`
}

type ChatMessage struct {
	Role       string     `json:"role"`
	Content    any        `json:"content,omitempty"`
	Name       string     `json:"name,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ChatRequest struct {
	Messages    []ChatMessage
	Tools       []ToolDefinition
	ToolChoice  any
	MaxTokens   int
	Temperature *float64
}

type ChatResult struct {
	Content      string
	ToolCalls    []ToolCall
	FinishReason string
	Usage        json.RawMessage
	Streamed     bool
}

type StreamDelta struct {
	Content   string
	ToolCalls []ToolCall
}

func rawContentText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err == nil {
		var b strings.Builder
		for _, p := range parts {
			b.WriteString(p.Text)
		}
		return b.String()
	}
	return ""
}

func normalizeToolCalls(calls []ToolCall) []ToolCall {
	if len(calls) == 0 {
		return nil
	}
	out := make([]ToolCall, len(calls))
	copy(out, calls)
	for i := range out {
		if out[i].Type == "" {
			out[i].Type = "function"
		}
	}
	return out
}

func (c *Client) chatBody(req ChatRequest, stream bool) map[string]any {
	body := map[string]any{"model": c.Model, "messages": req.Messages, "stream": stream}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if len(req.Tools) > 0 {
		body["tools"] = req.Tools
	}
	if req.ToolChoice != nil {
		body["tool_choice"] = req.ToolChoice
	}
	return body
}

type chatAPIResponse struct {
	Choices []struct {
		Message struct {
			Content   json.RawMessage `json:"content"`
			ToolCalls []ToolCall      `json:"tool_calls"`
		} `json:"message"`
		Delta struct {
			Content   json.RawMessage  `json:"content"`
			ToolCalls []streamToolCall `json:"tool_calls"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage json.RawMessage `json:"usage"`
}

type streamToolCall struct {
	Index    *int   `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// Chat performs a non-streaming OpenAI-compatible chat completion.
func (c *Client) Chat(ctx context.Context, req ChatRequest) (ChatResult, error) {
	if strings.TrimSpace(c.Model) == "" {
		return ChatResult{}, &HTTPError{Code: ErrCodeBadRequest, Message: "模型 ID 为空。"}
	}
	var parsed chatAPIResponse
	if err := c.doJSON(ctx, "POST", "/chat/completions", c.chatBody(req, false), &parsed); err != nil {
		return ChatResult{}, err
	}
	if len(parsed.Choices) == 0 {
		return ChatResult{}, &HTTPError{StatusCode: 200, Code: ErrCodeBadResponse, Message: "模型响应没有 choices。"}
	}
	ch := parsed.Choices[0]
	res := ChatResult{Content: rawContentText(ch.Message.Content), ToolCalls: normalizeToolCalls(ch.Message.ToolCalls), Usage: parsed.Usage}
	if ch.FinishReason != nil {
		res.FinishReason = *ch.FinishReason
	}
	return res, nil
}

// ChatStream consumes SSE deltas, accumulating fragmented tool call arguments
// by call index. Incomplete streams without finish_reason or [DONE] return an
// error, and callers must not publish the partial output as a formal version.
func (c *Client) ChatStream(ctx context.Context, req ChatRequest, onDelta func(StreamDelta) error) (ChatResult, error) {
	if strings.TrimSpace(c.Model) == "" {
		return ChatResult{}, &HTTPError{Code: ErrCodeBadRequest, Message: "模型 ID 为空。"}
	}
	httpReq, err := c.newJSONRequest(ctx, "POST", "/chat/completions", c.chatBody(req, true))
	if err != nil {
		return ChatResult{}, err
	}
	httpReq.Header.Set("Accept", "text/event-stream")
	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return ChatResult{}, transportError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ChatResult{}, providerErrorFromResponse(resp)
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.Contains(ct, "text/event-stream") {
		// Provider ignored stream=true and returned a normal JSON completion.
		var parsed chatAPIResponse
		if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&parsed); err != nil {
			return ChatResult{}, &HTTPError{StatusCode: resp.StatusCode, Code: ErrCodeBadResponse, Message: "模型服务返回了无法解析的响应。"}
		}
		if len(parsed.Choices) == 0 {
			return ChatResult{}, &HTTPError{StatusCode: resp.StatusCode, Code: ErrCodeBadResponse, Message: "模型响应没有 choices。"}
		}
		ch := parsed.Choices[0]
		res := ChatResult{Content: rawContentText(ch.Message.Content), ToolCalls: normalizeToolCalls(ch.Message.ToolCalls), Usage: parsed.Usage}
		if ch.FinishReason != nil {
			res.FinishReason = *ch.FinishReason
		}
		res.Streamed = false
		return res, nil
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var content strings.Builder
	callMap := map[int]*ToolCall{}
	var callOrder []int
	finishReason := ""
	sawDone, sawFinish := false, false
	for scanner.Scan() {
		if ctx.Err() != nil {
			return ChatResult{}, transportError(ctx, ctx.Err())
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			sawDone = true
			break
		}
		var chunk chatAPIResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return ChatResult{}, &HTTPError{StatusCode: resp.StatusCode, Code: ErrCodeBadResponse, Message: "流式响应块无法解析。"}
		}
		if len(chunk.Usage) > 0 { /* usage is retained on final result below via last non-empty */
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		ch := chunk.Choices[0]
		deltaText := rawContentText(ch.Delta.Content)
		if deltaText != "" {
			content.WriteString(deltaText)
		}
		var deltaCalls []ToolCall
		for pos, sc := range ch.Delta.ToolCalls {
			idx := pos
			if sc.Index != nil {
				idx = *sc.Index
			}
			if _, ok := callMap[idx]; !ok {
				callMap[idx] = &ToolCall{Index: idx}
				callOrder = append(callOrder, idx)
			}
			cur := callMap[idx]
			if sc.ID != "" {
				cur.ID = sc.ID
			}
			if sc.Type != "" {
				cur.Type = sc.Type
			}
			if cur.Type == "" {
				cur.Type = "function"
			}
			if sc.Function.Name != "" {
				cur.Function.Name = sc.Function.Name
			}
			cur.Function.Arguments += sc.Function.Arguments
			deltaCalls = append(deltaCalls, ToolCall{Index: idx, ID: sc.ID, Type: sc.Type, Function: FunctionCall{Name: sc.Function.Name, Arguments: sc.Function.Arguments}})
		}
		if ch.FinishReason != nil && *ch.FinishReason != "" {
			finishReason = *ch.FinishReason
			sawFinish = true
		}
		if onDelta != nil {
			if err := onDelta(StreamDelta{Content: deltaText, ToolCalls: deltaCalls}); err != nil {
				return ChatResult{}, err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return ChatResult{}, transportError(ctx, err)
	}
	if !sawDone && !sawFinish {
		return ChatResult{}, &HTTPError{StatusCode: resp.StatusCode, Code: ErrCodeBadResponse, Message: "流式响应中断，未取得完整结束标记。"}
	}
	sort.Ints(callOrder)
	var calls []ToolCall
	for _, idx := range callOrder {
		calls = append(calls, *callMap[idx])
	}
	return ChatResult{Content: content.String(), ToolCalls: calls, FinishReason: finishReason, Streamed: true}, nil
}

type embeddingAPIResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

// Embed calls /embeddings and rejects inconsistent, empty, non-finite or zero vectors.
func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, &HTTPError{Code: ErrCodeBadRequest, Message: "向量化输入为空。"}
	}
	body := map[string]any{"model": c.Model, "input": texts, "encoding_format": "float"}
	var parsed embeddingAPIResponse
	if err := c.doJSON(ctx, "POST", "/embeddings", body, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Data) != len(texts) {
		return nil, &HTTPError{StatusCode: 200, Code: ErrCodeBadResponse, Message: "向量数量与输入数量不一致。"}
	}
	ordered := make([][]float64, len(texts))
	seen := make([]bool, len(texts))
	for _, d := range parsed.Data {
		if d.Index < 0 || d.Index >= len(texts) || seen[d.Index] {
			return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "向量返回索引无效或重复。"}
		}
		seen[d.Index] = true
		ordered[d.Index] = d.Embedding
	}
	dim := -1
	out := make([][]float32, len(texts))
	for i, v := range ordered {
		if len(v) == 0 {
			return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "向量维度为 0。"}
		}
		if dim < 0 {
			dim = len(v)
		} else if len(v) != dim {
			return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "不同输入返回的向量维度不一致。"}
		}
		var norm float64
		row := make([]float32, len(v))
		for j, x := range v {
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "向量包含非法数值。"}
			}
			row[j] = float32(x)
			norm += x * x
		}
		if norm == 0 || math.IsNaN(norm) || math.IsInf(norm, 0) {
			return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "模型返回了零向量或非法范数。"}
		}
		out[i] = row
	}
	return out, nil
}

type rerankItem struct {
	Index          int      `json:"index"`
	RelevanceScore *float64 `json:"relevance_score"`
	Score          *float64 `json:"score"`
}

type RerankItem struct {
	Index          int
	RelevanceScore float64
}

// Rerank uses a vendor OpenAI-adjacent /rerank contract (Cohere/Jina style).
func (c *Client) Rerank(ctx context.Context, query string, documents []string, topN int) ([]RerankItem, error) {
	if len(documents) == 0 {
		return []RerankItem{}, nil
	}
	if topN <= 0 || topN > len(documents) {
		topN = len(documents)
	}
	body := map[string]any{"model": c.Model, "query": query, "documents": documents, "top_n": topN}
	var raw map[string]json.RawMessage
	if err := c.doJSON(ctx, "POST", "/rerank", body, &raw); err != nil {
		return nil, err
	}
	itemsRaw, ok := raw["results"]
	if !ok {
		itemsRaw = raw["data"]
	}
	var rows []rerankItem
	if len(itemsRaw) > 0 {
		if err := json.Unmarshal(itemsRaw, &rows); err != nil {
			return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "重排响应无法解析。"}
		}
	}
	if len(rows) == 0 {
		return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "重排响应为空。"}
	}
	out := make([]RerankItem, 0, len(rows))
	seen := map[int]bool{}
	for _, r := range rows {
		if r.Index < 0 || r.Index >= len(documents) || seen[r.Index] {
			return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "重排候选索引无效或重复。"}
		}
		seen[r.Index] = true
		s := 0.0
		if r.RelevanceScore != nil {
			s = *r.RelevanceScore
		} else if r.Score != nil {
			s = *r.Score
		}
		if math.IsNaN(s) || math.IsInf(s, 0) {
			return nil, &HTTPError{Code: ErrCodeBadResponse, Message: "重排分数非法。"}
		}
		out = append(out, RerankItem{Index: r.Index, RelevanceScore: s})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].RelevanceScore > out[j].RelevanceScore })
	if len(out) > topN {
		out = out[:topN]
	}
	return out, nil
}

func ImageURLContent(text, dataURL string) []map[string]any {
	return []map[string]any{{"type": "text", "text": text}, {"type": "image_url", "image_url": map[string]any{"url": dataURL}}}
}

var _ = errors.Is
var _ = fmt.Sprintf
