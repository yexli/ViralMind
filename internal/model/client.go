package model

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	ErrCodeUnauthorized = "UNAUTHORIZED"
	ErrCodeForbidden    = "FORBIDDEN"
	ErrCodeRateLimited  = "RATE_LIMITED"
	ErrCodeBadRequest   = "BAD_REQUEST"
	ErrCodeNotFound     = "NOT_FOUND"
	ErrCodeServer       = "SERVER_ERROR"
	ErrCodeTimeout      = "TIMEOUT"
	ErrCodeCancelled    = "CANCELLED"
	ErrCodeNetwork      = "NETWORK"
	ErrCodeBadResponse  = "BAD_RESPONSE"
)

// HTTPError is a sanitized provider/transport error. It never contains secrets.
type HTTPError struct {
	StatusCode int
	Code       string
	Message    string
	RetryAfter time.Duration
	Retryable  bool
}

func (e *HTTPError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *HTTPError) IsCode(code string) bool { return e != nil && e.Code == code }

// RetryAdvice maps a provider error to worker behaviour: 401/403 waits for the
// user to repair credentials; 429 retries after Retry-After; transient network
// and 5xx errors retry with normal backoff; other 4xx are permanent.
func RetryAdvice(err error) (retryable bool, retryAfter time.Duration, pauseReason string) {
	if err == nil {
		return false, 0, ""
	}
	if errors.Is(err, context.Canceled) {
		return false, 0, ""
	}
	var he *HTTPError
	if errors.As(err, &he) {
		switch he.Code {
		case ErrCodeUnauthorized, ErrCodeForbidden:
			return false, 0, "auth_required"
		case ErrCodeRateLimited:
			return true, he.RetryAfter, ""
		case ErrCodeTimeout, ErrCodeNetwork, ErrCodeServer:
			return true, 0, ""
		default:
			return false, 0, ""
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true, 0, ""
	}
	return true, 0, ""
}

type Client struct {
	BaseURL string
	APIKey  string
	Model   string
	HTTP    *http.Client
}

func NewHTTPClient() *http.Client {
	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 90 * time.Second,
		ExpectContinueTimeout: time.Second,
		MaxIdleConns:          16,
		IdleConnTimeout:       60 * time.Second,
	}
	return &http.Client{Timeout: 180 * time.Second, Transport: tr, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
}

func NewClient(baseURL, apiKey, model string) *Client {
	return &Client{BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"), APIKey: apiKey, Model: model, HTTP: NewHTTPClient()}
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

func parseRetryAfter(h string) time.Duration {
	h = strings.TrimSpace(h)
	if h == "" {
		return 0
	}
	if sec, err := strconv.Atoi(h); err == nil {
		if sec > 0 {
			return time.Duration(sec) * time.Second
		}
		return 0
	}
	if t, err := http.ParseTime(h); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func providerErrorFromResponse(resp *http.Response) *HTTPError {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(b, &parsed)
	msg := strings.TrimSpace(parsed.Error.Message)
	if msg == "" {
		msg = strings.TrimSpace(parsed.Message)
	}
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	msg = truncateRunes(strings.ReplaceAll(strings.ReplaceAll(msg, "\r", " "), "\n", " "), 300)
	he := &HTTPError{StatusCode: resp.StatusCode, Message: msg, RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	switch resp.StatusCode {
	case 401:
		he.Code = ErrCodeUnauthorized
	case 403:
		he.Code = ErrCodeForbidden
	case 429:
		he.Code = ErrCodeRateLimited
		he.Retryable = true
	case 404:
		he.Code = ErrCodeNotFound
	case 400, 422:
		he.Code = ErrCodeBadRequest
	default:
		if resp.StatusCode >= 500 {
			he.Code = ErrCodeServer
			he.Retryable = true
		} else {
			he.Code = ErrCodeBadRequest
		}
	}
	return he
}

func transportError(ctx context.Context, err error) error {
	if ctx != nil && ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return &HTTPError{Code: ErrCodeCancelled, Message: "请求已取消。"}
		}
		return &HTTPError{Code: ErrCodeTimeout, Message: "请求超时。", Retryable: true}
	}
	if errors.Is(err, context.Canceled) {
		return &HTTPError{Code: ErrCodeCancelled, Message: "请求已取消。"}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &HTTPError{Code: ErrCodeTimeout, Message: "请求超时。", Retryable: true}
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return &HTTPError{Code: ErrCodeTimeout, Message: "网络连接超时。", Retryable: true}
	}
	return &HTTPError{Code: ErrCodeNetwork, Message: "无法连接模型服务。", Retryable: true}
}

func (c *Client) endpoint(path string) string { return strings.TrimRight(c.BaseURL, "/") + path }

func (c *Client) newJSONRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint(path), r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	return req, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body, out any) error {
	req, err := c.newJSONRequest(ctx, method, path, body)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return transportError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return providerErrorFromResponse(resp)
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out); err != nil {
		if ctx.Err() != nil {
			return transportError(ctx, ctx.Err())
		}
		return &HTTPError{StatusCode: resp.StatusCode, Code: ErrCodeBadResponse, Message: "模型服务返回了无法解析的响应。"}
	}
	return nil
}

var _ = fmt.Sprintf
var _ = math.IsNaN
