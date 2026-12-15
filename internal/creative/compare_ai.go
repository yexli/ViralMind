package creative

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"viralmind/internal/domain"
	"viralmind/internal/model"
)

type aiCompareCandidate struct {
	ID, Kind, Title         string
	BaseDims, CandidateDims compareDims
}

type aiCompareRawDimension struct {
	Key    string `json:"key"`
	Level  string `json:"level"`
	Reason string `json:"reason"`
}
type aiCompareRawInsight struct {
	Index       int                     `json:"index"`
	Summary     string                  `json:"summary"`
	Dimensions  []aiCompareRawDimension `json:"dimensions"`
	Suggestions []string                `json:"suggestions"`
}
type aiCompareRaw struct {
	Summary  string                `json:"summary"`
	Insights []aiCompareRawInsight `json:"insights"`
}

func aiLevelOK(v string) bool {
	switch v {
	case "high", "medium", "low", "none":
		return true
	}
	return false
}

func extractAICompareJSON(raw string) (aiCompareRaw, error) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if i := strings.Index(s, "\n"); i >= 0 {
			s = s[i+1:]
		}
		if i := strings.LastIndex(s, "```"); i >= 0 {
			s = s[:i]
		}
	}
	first := strings.Index(s, "{")
	last := strings.LastIndex(s, "}")
	if first < 0 || last < first {
		return aiCompareRaw{}, errors.New("未找到 JSON 对象")
	}
	var out aiCompareRaw
	if err := json.Unmarshal([]byte(s[first:last+1]), &out); err != nil {
		return aiCompareRaw{}, err
	}
	return out, nil
}

func validateAICompareRaw(r aiCompareRaw, n int) ([]string, bool) {
	var errs []string
	if strings.TrimSpace(r.Summary) == "" {
		errs = append(errs, "summary 不能为空")
	} else if utf8.RuneCountInString(r.Summary) > 500 {
		errs = append(errs, "summary 超过500字")
	}
	if len(r.Insights) != n {
		errs = append(errs, fmt.Sprintf("insights 数量=%d，应为%d", len(r.Insights), n))
	}
	seen := map[int]bool{}
	want := map[string]bool{"hook": true, "structure": true, "visual": true, "marketing": true}
	for _, it := range r.Insights {
		if it.Index < 0 || it.Index >= n {
			errs = append(errs, fmt.Sprintf("index %d 越界", it.Index))
			continue
		}
		if seen[it.Index] {
			errs = append(errs, fmt.Sprintf("index %d 重复", it.Index))
			continue
		}
		seen[it.Index] = true
		if strings.TrimSpace(it.Summary) == "" || utf8.RuneCountInString(it.Summary) > 300 {
			errs = append(errs, fmt.Sprintf("index %d 的 summary 缺失或过长", it.Index))
		}
		dimSeen := map[string]bool{}
		for _, d := range it.Dimensions {
			if !want[d.Key] {
				errs = append(errs, fmt.Sprintf("index %d 未知维度 %q", it.Index, d.Key))
				continue
			}
			if dimSeen[d.Key] {
				errs = append(errs, fmt.Sprintf("index %d 维度 %s 重复", it.Index, d.Key))
			}
			dimSeen[d.Key] = true
			if !aiLevelOK(d.Level) {
				errs = append(errs, fmt.Sprintf("index %d 维度 %s 等级非法 %q", it.Index, d.Key, d.Level))
			}
			if strings.TrimSpace(d.Reason) == "" || utf8.RuneCountInString(d.Reason) > 200 {
				errs = append(errs, fmt.Sprintf("index %d 维度 %s 缺少理由或过长", it.Index, d.Key))
			}
		}
		if len(dimSeen) != 4 {
			errs = append(errs, fmt.Sprintf("index %d 必须包含四个维度", it.Index))
		}
		if len(it.Suggestions) == 0 || len(it.Suggestions) > 3 {
			errs = append(errs, fmt.Sprintf("index %d suggestions 必须为1-3条", it.Index))
		}
		for _, sg := range it.Suggestions {
			if strings.TrimSpace(sg) == "" || utf8.RuneCountInString(sg) > 200 {
				errs = append(errs, fmt.Sprintf("index %d 的空/过长建议", it.Index))
			}
		}
	}
	if len(seen) != n {
		errs = append(errs, "并非每个候选都有 insight")
	}
	if jb, _ := json.Marshal(r); strings.Contains(string(jb), "%") {
		errs = append(errs, "AI 结构复核不得输出百分比")
	}
	return errs, len(errs) == 0
}

func aiCompareSystemPrompt() string {
	return "你是短视频创意结构复核员。对比基准创意与候选，只能依据用户给出的文本，不得使用外部事实、不得推断成功率或抄袭事实，禁止输出百分比或重复率。\n" +
		"四个维度：hook=开场钩子；structure=结构与节奏；visual=画面与表演；marketing=产品表达与营销。level 是结构相近程度（high/medium/low/none），不是质量高低。\n" +
		"每个候选必须给出四维 level 与具体 reason、一个简短总结与至少一条具体可执行的差异建议。所有判断须能在提供的标题/文本中找到依据，写明是哪一处，不要编造。\n" +
		"只输出合法 JSON 对象，不要 Markdown 或解释。结构：{\"summary\":\"总体说明\",\"insights\":[{\"index\":0,\"summary\":\"候选总结\",\"dimensions\":[{\"key\":\"hook\",\"level\":\"medium\",\"reason\":\"具体依据\"},{\"key\":\"structure\",\"level\":\"low\",\"reason\":\"…\"},{\"key\":\"visual\",\"level\":\"none\",\"reason\":\"…\"},{\"key\":\"marketing\",\"level\":\"low\",\"reason\":\"…\"}],\"suggestions\":[\"具体差异建议\"]}]}。" +
		" index 必须 0..N-1 且每个候选恰好一次；每个 reason ≤60个中文字符。所有字符串不得包含百分比。"
}

func aiCompareUserPrompt(baseTitle string, candidates []aiCompareCandidate) string {
	var b strings.Builder
	b.WriteString("【基准创意】" + baseTitle + "\n")
	for i, c := range candidates {
		b.WriteString(fmt.Sprintf("\n【候选 %d】%s（%s） %s\n", i, c.Title, c.Kind, c.ID))
		b.WriteString("基础开场：" + truncateRunes(c.CandidateDims.Hook, 360) + "\n")
		b.WriteString("结构：" + truncateRunes(c.CandidateDims.Structure, 360) + "\n")
		b.WriteString("画面：" + truncateRunes(c.CandidateDims.Visual, 360) + "\n")
		b.WriteString("产品表达：" + truncateRunes(c.CandidateDims.Marketing, 360) + "\n")
	}
	b.WriteString("\n候选数 N=" + fmt.Sprint(len(candidates)) + "。请严格按 JSON schema 返回 insights。")
	return b.String()
}

// compareWithModel attempts an optional, explicitly labelled AI structural review.
// Local candidate ranking is already complete; model errors never fail the comparison.
func (s *Service) compareWithModel(ctx context.Context, base domain.CreativeVersionView, inputs []aiCompareCandidate) *domain.CompareAIAnalysis {
	if len(inputs) == 0 {
		return nil
	}
	if s.models == nil {
		return &domain.CompareAIAnalysis{Status: "unavailable", Error: "未配置对话模型，当前仅显示本地词形候选。"}
	}
	profile, key, err := s.models.Resolve(ctx, domain.RoleChat)
	if err != nil {
		return &domain.CompareAIAnalysis{Status: "unavailable", Error: "未配置可用的对话模型，当前仅显示本地词形候选。"}
	}
	client := model.NewClient(profile.BaseURL, key, profile.Model)
	aictx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	messages := []model.ChatMessage{{Role: "system", Content: aiCompareSystemPrompt()}, {Role: "user", Content: aiCompareUserPrompt(base.Outline.Title, inputs)}}
	low := 0.15
	for attempt := 0; attempt < 2; attempt++ {
		res, cerr := client.Chat(aictx, model.ChatRequest{Messages: messages, Temperature: &low, MaxTokens: 8192})
		if cerr != nil {
			return &domain.CompareAIAnalysis{Status: "failed", Error: "AI 结构复核调用失败（模型/网络异常），本地词形候选仍可用。", Limitations: "AI 复核未完成；本地候选不是重复率结论。"}
		}
		raw, perr := extractAICompareJSON(res.Content)
		if perr == nil {
			errs, ok := validateAICompareRaw(raw, len(inputs))
			if ok {
				return buildCompareAIAnalysis(raw, inputs, profile, res.FinishReason)
			} else {
				messages = append(messages, model.ChatMessage{Role: "assistant", Content: res.Content}, model.ChatMessage{Role: "user", Content: "上一条输出未通过校验：\n- " + strings.Join(errs, "\n- ") + "\n请只输出修正后的完整 JSON。"})
				continue
			}
		}
		if strings.TrimSpace(res.Content) == "" || res.FinishReason == "length" {
			messages = append(messages, model.ChatMessage{Role: "assistant", Content: res.Content}, model.ChatMessage{Role: "user", Content: "上一条输出为空或被截断。请压缩文字，完整输出符合 schema 的 JSON。"})
			continue
		}
		messages = append(messages, model.ChatMessage{Role: "assistant", Content: res.Content}, model.ChatMessage{Role: "user", Content: "上一条不是合法 JSON 对象。请只输出一个合法 JSON 对象。"})
	}
	return &domain.CompareAIAnalysis{Status: "failed", Error: "AI 结构复核输出未通过 schema 校验（已尝试修复一次），本地词形候选仍可用。", Limitations: "AI 复核未完成；本地候选不是重复率结论。"}
}

func buildCompareAIAnalysis(raw aiCompareRaw, inputs []aiCompareCandidate, profile domain.ModelProfile, finish string) *domain.CompareAIAnalysis {
	labels := map[string]string{"hook": "开场", "structure": "结构", "visual": "画面", "marketing": "营销"}
	out := &domain.CompareAIAnalysis{Status: "completed", Summary: strings.TrimSpace(raw.Summary), Model: profile.DisplayName + " · " + profile.Model, TemplateVersion: "compare-ai-v1", GeneratedAt: time.Now().UTC().Format(time.RFC3339), Limitations: "AI 判断仅基于本轮给出的候选摘要与基准创意，是结构差异建议，不是抄袭、查重率或成功率结论；原文证据见本地候选与引用。"}
	for _, it := range raw.Insights {
		c := inputs[it.Index]
		in := domain.CompareAIInsight{CandidateID: c.ID, CandidateKind: c.Kind, CandidateTitle: c.Title, Summary: strings.TrimSpace(it.Summary)}
		for _, d := range it.Dimensions {
			in.Dimensions = append(in.Dimensions, domain.CompareAIDimension{Key: d.Key, Label: labels[d.Key], Level: d.Level, Reason: strings.TrimSpace(d.Reason)})
		}
		for _, s := range it.Suggestions {
			in.Suggestions = append(in.Suggestions, strings.TrimSpace(s))
		}
		out.Insights = append(out.Insights, in)
	}
	return out
}
