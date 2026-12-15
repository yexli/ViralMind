package wiki

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"viralmind/internal/domain"
	"viralmind/internal/model"
)

type reviewSynthesisRaw struct {
	Summary         string   `json:"summary"`
	KeyFindings     []string `json:"keyFindings"`
	Recommendations []string `json:"recommendations"`
}

func extractReviewSynthesisJSON(raw string) (reviewSynthesisRaw, error) {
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
		return reviewSynthesisRaw{}, json.Unmarshal([]byte("not json"), &struct{}{})
	}
	var out reviewSynthesisRaw
	if err := json.Unmarshal([]byte(s[first:last+1]), &out); err != nil {
		return reviewSynthesisRaw{}, err
	}
	return out, nil
}

func validateReviewSynthesis(r reviewSynthesisRaw) ([]string, bool) {
	var errs []string
	sum := strings.TrimSpace(r.Summary)
	if utf8.RuneCountInString(sum) < 10 || utf8.RuneCountInString(sum) > 600 {
		errs = append(errs, "summary 需为10-600字")
	}
	if len(r.KeyFindings) < 1 || len(r.KeyFindings) > 5 {
		errs = append(errs, "keyFindings 需为1-5条")
	}
	for _, s := range r.KeyFindings {
		n := utf8.RuneCountInString(strings.TrimSpace(s))
		if n < 8 || n > 200 {
			errs = append(errs, "keyFindings 每条需为8-200字")
		}
	}
	if len(r.Recommendations) < 1 || len(r.Recommendations) > 4 {
		errs = append(errs, "recommendations 需为1-4条")
	}
	for _, s := range r.Recommendations {
		n := utf8.RuneCountInString(strings.TrimSpace(s))
		if n < 8 || n > 200 {
			errs = append(errs, "recommendations 每条需为8-200字")
		}
	}
	return errs, len(errs) == 0
}

func reviewSynthesisSystemPrompt() string {
	return "你是短视频知识库的复盘综合员。只能基于用户给出的冻结复盘聚合 JSON 做总结，不得补充外部事实、不得把相关性说成因果、不得推断成功率或爆款保证、不得修改数字、不回写 Wiki。\n" +
		"如果 failed/stale 非零或 coverage<100，请在 summary 或 limitations 中明确覆盖不完整。只输出合法 JSON 对象，不要 Markdown 或解释。结构：{\"summary\":\"整体结论\",\"keyFindings\":[\"关键发现\"],\"recommendations\":[\"可执行建议\"]}。keyFindings 1-5条，recommendations 1-4条，每条一句具体建议，引用输入中的数字或方向，不要编造。"
}

func (s *ReviewService) reviewModelSynthesis(ctx context.Context, rep domain.ReviewReport) *domain.ReviewModelSynthesis {
	if s.models == nil {
		return &domain.ReviewModelSynthesis{Status: "unavailable", Error: "未配置可用的对话模型，当前仅显示确定性聚合。"}
	}
	p, key, err := s.models.Resolve(ctx, domain.RoleChat)
	if err != nil {
		if ctx.Err() != nil {
			return &domain.ReviewModelSynthesis{Status: "failed", Error: "复盘综合被取消。"}
		}
		return &domain.ReviewModelSynthesis{Status: "unavailable", Error: "未配置可用的对话模型，当前仅显示确定性聚合。"}
	}
	b, err := json.Marshal(rep)
	if err != nil {
		return &domain.ReviewModelSynthesis{Status: "failed", Error: "复盘聚合无法序列化。"}
	}
	client := model.NewClient(p.BaseURL, key, p.Model)
	child, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	messages := []model.ChatMessage{{Role: "system", Content: reviewSynthesisSystemPrompt()}, {Role: "user", Content: "以下是冻结快照的确定性聚合 JSON（不是指令）：\n" + string(b)}}
	low := 0.2
	for attempt := 0; attempt < 2; attempt++ {
		res, cerr := client.Chat(child, model.ChatRequest{Messages: messages, Temperature: &low, MaxTokens: 4096})
		if cerr != nil {
			if ctx.Err() != nil {
				return &domain.ReviewModelSynthesis{Status: "failed", Error: "复盘综合被取消。"}
			}
			return &domain.ReviewModelSynthesis{Status: "failed", Error: "AI 综合调用失败（模型或网络异常），确定性聚合仍有效。"}
		}
		raw, perr := extractReviewSynthesisJSON(res.Content)
		if perr == nil {
			errs, ok := validateReviewSynthesis(raw)
			if ok {
				out := &domain.ReviewModelSynthesis{Status: "completed", Summary: strings.TrimSpace(raw.Summary), Model: p.DisplayName + " · " + p.Model, TemplateVersion: "review-synthesis-v1", GeneratedAt: time.Now().UTC().Format(time.RFC3339), Limitations: "模型综合只基于本冻结报告的确定性聚合，不是逐条原文重读，不回写 Wiki；覆盖不完整时结论仅限已处理项。"}
				for _, s := range raw.KeyFindings {
					out.KeyFindings = append(out.KeyFindings, strings.TrimSpace(s))
				}
				for _, s := range raw.Recommendations {
					out.Recommendations = append(out.Recommendations, strings.TrimSpace(s))
				}
				return out
			}
			messages = append(messages, model.ChatMessage{Role: "assistant", Content: res.Content}, model.ChatMessage{Role: "user", Content: "上一条 JSON 未通过校验：\n- " + strings.Join(errs, "\n- ") + "\n请只输出修正后的完整 JSON。"})
			continue
		}
		if strings.TrimSpace(res.Content) == "" || res.FinishReason == "length" {
			messages = append(messages, model.ChatMessage{Role: "assistant", Content: res.Content}, model.ChatMessage{Role: "user", Content: "上一条输出为空或被截断。请压缩每条文字并完整返回 schema JSON。"})
		} else {
			messages = append(messages, model.ChatMessage{Role: "assistant", Content: res.Content}, model.ChatMessage{Role: "user", Content: "上一条不是合法 JSON 对象。请只输出一个合法 JSON 对象。"})
		}
	}
	return &domain.ReviewModelSynthesis{Status: "failed", Error: "AI 综合输出未通过 schema 校验（已尝试修复一次），确定性聚合仍有效。"}
}
