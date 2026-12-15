package model

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"time"
	"unicode/utf8"

	"viralmind/internal/domain"
)

func ConfigFingerprint(protocol, baseURL, modelName string) string {
	sum := sha256.Sum256([]byte(protocol + "\n" + strings.TrimRight(baseURL, "/") + "\n" + strings.TrimSpace(modelName)))
	return hex.EncodeToString(sum[:])
}

func testNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func probeImageDataURL() string {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{235, 40, 40, 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

func isUnsupportedProbe(err error) bool {
	var he *HTTPError
	if errors.As(err, &he) {
		return he.StatusCode == 404 || he.StatusCode == 400 || he.StatusCode == 422
	}
	return false
}

func isFatalProbe(err error) bool {
	var he *HTTPError
	if errors.As(err, &he) {
		switch he.Code {
		case ErrCodeUnauthorized, ErrCodeForbidden, ErrCodeRateLimited, ErrCodeTimeout, ErrCodeCancelled, ErrCodeNetwork, ErrCodeServer:
			return true
		}
	}
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func publicProbeCode(err error) string {
	var he *HTTPError
	if errors.As(err, &he) {
		switch he.Code {
		case ErrCodeUnauthorized:
			return domain.CodeUnauthorized
		case ErrCodeForbidden:
			return "FORBIDDEN"
		case ErrCodeRateLimited:
			return domain.CodeRateLimited
		case ErrCodeTimeout:
			return domain.CodeTimeout
		case ErrCodeCancelled:
			return domain.CodeCancelled
		case ErrCodeNetwork:
			return domain.CodeOffline
		case ErrCodeServer:
			return "SERVER_ERROR"
		case ErrCodeBadResponse:
			return "BAD_RESPONSE"
		case ErrCodeBadRequest:
			return "BAD_REQUEST"
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return domain.CodeTimeout
	}
	if errors.Is(err, context.Canceled) {
		return domain.CodeCancelled
	}
	return "MODEL_TEST_FAILED"
}

func retryAfterMs(err error) int64 {
	var he *HTTPError
	if errors.As(err, &he) && he.RetryAfter > 0 {
		return he.RetryAfter.Milliseconds()
	}
	return 0
}

// probeTimeout bounds an individual synthetic capability request.
const probeTimeout = 25 * time.Second

// ProbeCapabilities uses synthetic content only and records each capability
// independently. It never persists configuration. Vision upload is skipped
// unless visionAllowed is true. Provider-level 401/403/429/timeout aborts the
// remaining probes because every further call would be invalid or wasteful.
func ProbeCapabilities(ctx context.Context, cfg domain.ModelProfileInput, apiKey string, visionAllowed bool) domain.ModelTestReport {
	report := domain.ModelTestReport{Protocol: cfg.Protocol, BaseURL: strings.TrimRight(cfg.BaseURL, "/"), Model: cfg.Model, Fingerprint: ConfigFingerprint(cfg.Protocol, cfg.BaseURL, cfg.Model), Checks: []domain.CapabilityCheck{}, TestedAt: testNow()}
	if ctx == nil {
		ctx = context.Background()
	}
	defer func() {
		if report.ErrorCode != "" {
			report.OK = report.Capabilities.Chat || report.Capabilities.Streaming || report.Capabilities.Tools || report.Capabilities.Vision || report.Capabilities.Embedding || report.Capabilities.Rerank
		}
	}()
	if err := ctx.Err(); err != nil {
		report.ErrorCode = publicProbeCode(err)
		report.ErrorMessage = "检测已取消或超时。"
		return report
	}
	c := NewClient(report.BaseURL, apiKey, cfg.Model)
	fatal := func(err error) bool {
		if err == nil {
			return false
		}
		report.ErrorCode = publicProbeCode(err)
		report.ErrorMessage = probeDetail(err)
		report.RetryAfterMs = retryAfterMs(err)
		return isFatalProbe(err)
	}

	if cfg.Protocol == "rerank" {
		probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
		start := time.Now()
		items, err := c.Rerank(probeCtx, "viral mind rerank probe", []string{"the first candidate", "the second candidate"}, 2)
		cancel()
		if err == nil && len(items) > 0 {
			report.Capabilities.Rerank = true
			report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "rerank", Label: "候选重排", Status: "passed", Detail: "可用，已校验索引与分数。", LatencyMs: time.Since(start).Milliseconds()})
		} else {
			if err == nil {
				err = &HTTPError{Code: ErrCodeBadResponse, Message: "重排响应为空。"}
			}
			_ = fatal(err)
			report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "rerank", Label: "候选重排", Status: "failed", Detail: probeDetail(err), LatencyMs: time.Since(start).Milliseconds()})
		}
		report.OK = report.Capabilities.Rerank
		return report
	}

	// 1. Base chat.
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	start := time.Now()
	_, chatErr := c.Chat(probeCtx, ChatRequest{Messages: []ChatMessage{{Role: "system", Content: "You are a connectivty probe."}, {Role: "user", Content: "Reply with the single word OK."}}, MaxTokens: 8})
	cancel()
	if chatErr == nil {
		report.Capabilities.Chat = true
		report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "chat", Label: "基础对话", Status: "passed", Detail: "可用", LatencyMs: time.Since(start).Milliseconds()})
	} else if isUnsupportedProbe(chatErr) {
		report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "chat", Label: "基础对话", Status: "skipped", Detail: "服务未提供该能力（HTTP " + httpStatus(chatErr) + "）", LatencyMs: time.Since(start).Milliseconds()})
	} else {
		_ = fatal(chatErr)
		report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "chat", Label: "基础对话", Status: "failed", Detail: probeDetail(chatErr), LatencyMs: time.Since(start).Milliseconds()})
	}

	if report.Capabilities.Chat && !isFatalProbe(chatErr) {
		// 2. Streaming output.
		probeCtx, cancel = context.WithTimeout(ctx, probeTimeout)
		start = time.Now()
		chunks := 0
		sres, serr := c.ChatStream(probeCtx, ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "Reply with OK."}}, MaxTokens: 8}, func(d StreamDelta) error { chunks++; return nil })
		cancel()
		if serr == nil && sres.Streamed && (strings.TrimSpace(sres.Content) != "" || len(sres.ToolCalls) > 0 || sres.FinishReason != "") {
			report.Capabilities.Streaming = true
			report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "streaming", Label: "流式输出", Status: "passed", Detail: "可用，已收到流式增量", LatencyMs: time.Since(start).Milliseconds()})
		} else if serr != nil && isUnsupportedProbe(serr) {
			report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "streaming", Label: "流式输出", Status: "skipped", Detail: "服务未提供该能力（HTTP " + httpStatus(serr) + "）", LatencyMs: time.Since(start).Milliseconds()})
		} else {
			if serr == nil {
				serr = &HTTPError{Code: ErrCodeBadResponse, Message: "服务未按 SSE 流式返回。"}
			}
			if isFatalProbe(serr) {
				_ = fatal(serr)
				report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "streaming", Label: "流式输出", Status: "failed", Detail: probeDetail(serr), LatencyMs: time.Since(start).Milliseconds()})
			} else {
				report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "streaming", Label: "流式输出", Status: "failed", Detail: probeDetail(serr), LatencyMs: time.Since(start).Milliseconds()})
			}
		}

		if !isFatalProbe(serr) {
			// 3. Tool calling via a forced synthetic tool.
			probeCtx, cancel = context.WithTimeout(ctx, probeTimeout)
			start = time.Now()
			toolDef := ToolDefinition{Type: "function", Function: ToolFunctionDef{Name: "viralmind_ping", Description: "Connectivity check. Call with an empty object.", Parameters: map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}}}
			tres, terr := c.Chat(probeCtx, ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "Call the viralmind_ping tool with {}."}}, Tools: []ToolDefinition{toolDef}, ToolChoice: map[string]any{"type": "function", "function": map[string]string{"name": "viralmind_ping"}}, MaxTokens: 64})
			cancel()
			toolOK := false
			if terr == nil {
				for _, tc := range tres.ToolCalls {
					if tc.Function.Name == "viralmind_ping" {
						toolOK = true
					}
				}
			}
			if toolOK {
				report.Capabilities.Tools = true
				report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "tools", Label: "工具调用", Status: "passed", Detail: "可用，返回了结构化 tool_calls", LatencyMs: time.Since(start).Milliseconds()})
			} else if terr != nil && isUnsupportedProbe(terr) {
				report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "tools", Label: "工具调用", Status: "skipped", Detail: "服务未提供该能力（HTTP " + httpStatus(terr) + "）", LatencyMs: time.Since(start).Milliseconds()})
			} else {
				if terr == nil {
					terr = &HTTPError{Code: ErrCodeBadResponse, Message: "模型未返回预期的工具调用。"}
				}
				if isFatalProbe(terr) {
					_ = fatal(terr)
				}
				report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "tools", Label: "工具调用", Status: "failed", Detail: probeDetail(terr), LatencyMs: time.Since(start).Milliseconds()})
			}
		}

		// 4. Vision upload is only probed after explicit data-safety authorisation.
		if !isFatalProbe(serr) {
			if !visionAllowed {
				report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "vision", Label: "图片理解", Status: "skipped", Detail: "未开启图片上传授权，未发送合成图片。"})
			} else {
				probeCtx, cancel = context.WithTimeout(ctx, probeTimeout)
				start = time.Now()
				msg := ChatMessage{Role: "user", Content: ImageURLContent("What is the dominant color of this tiny synthetic image? Reply with one word.", probeImageDataURL())}
				_, verr := c.Chat(probeCtx, ChatRequest{Messages: []ChatMessage{msg}, MaxTokens: 8})
				cancel()
				if verr == nil {
					report.Capabilities.Vision = true
					report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "vision", Label: "图片理解", Status: "passed", Detail: "可用，合成图片请求成功", LatencyMs: time.Since(start).Milliseconds()})
				} else {
					if isFatalProbe(verr) {
						_ = fatal(verr)
					}
					report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "vision", Label: "图片理解", Status: "failed", Detail: probeDetail(verr), LatencyMs: time.Since(start).Milliseconds()})
				}
			}
		}
	}

	// 5. Embeddings, even when chat is unavailable (embedding-only models).
	if report.ErrorCode == "" || !isFatalProbe(chatErr) {
		probeCtx, cancel = context.WithTimeout(ctx, probeTimeout)
		start = time.Now()
		vecs, eerr := c.Embed(probeCtx, []string{"viral mind capability probe"})
		cancel()
		if eerr == nil && len(vecs) == 1 && len(vecs[0]) > 0 {
			report.Capabilities.Embedding = true
			report.Dimension = len(vecs[0])
			report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "embedding", Label: "向量化", Status: "passed", Detail: "可用，维度 " + itoa(report.Dimension), LatencyMs: time.Since(start).Milliseconds()})
		} else if eerr != nil && isUnsupportedProbe(eerr) {
			report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "embedding", Label: "向量化", Status: "skipped", Detail: "服务未提供该能力（HTTP " + httpStatus(eerr) + "）", LatencyMs: time.Since(start).Milliseconds()})
		} else {
			if eerr == nil {
				eerr = &HTTPError{Code: ErrCodeBadResponse, Message: "向量响应异常。"}
			}
			if isFatalProbe(eerr) {
				report.ErrorCode = publicProbeCode(eerr)
				report.ErrorMessage = probeDetail(eerr)
				report.RetryAfterMs = retryAfterMs(eerr)
			}
			report.Checks = append(report.Checks, domain.CapabilityCheck{Key: "embedding", Label: "向量化", Status: "failed", Detail: probeDetail(eerr), LatencyMs: time.Since(start).Milliseconds()})
		}
	}

	report.OK = report.Capabilities.Chat || report.Capabilities.Streaming || report.Capabilities.Tools || report.Capabilities.Vision || report.Capabilities.Embedding || report.Capabilities.Rerank
	if !report.OK && report.ErrorCode == "" {
		report.ErrorCode = "MODEL_TEST_FAILED"
		if report.ErrorMessage == "" {
			report.ErrorMessage = "未检测到可用的对话或向量能力。请检查协议、地址、模型 ID 与凭据。"
		}
	}
	return report
}

func httpStatus(err error) string {
	var he *HTTPError
	if errors.As(err, &he) && he.StatusCode > 0 {
		return itoa(he.StatusCode)
	}
	return "错误"
}

func probeDetail(err error) string {
	if err == nil {
		return "可用"
	}
	var he *HTTPError
	if errors.As(err, &he) {
		if he.StatusCode > 0 {
			return "HTTP " + itoa(he.StatusCode) + "：" + truncateRunes(he.Message, 120)
		}
		return truncateRunes(he.Message, 140)
	}
	return truncateRunes(strings.ReplaceAll(err.Error(), "\n", " "), 140)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte(48 + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = 45
	}
	return string(b[i:])
}

var _ = utf8.RuneCountInString
