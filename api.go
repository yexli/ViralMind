package main

import (
	"context"
	"errors"
	"time"

	"viralmind/internal/domain"
)

// APIResult is the structured synchronous IPC envelope used by the Vue bridge.
type APIResult struct {
	OK    bool      `json:"ok"`
	Data  any       `json:"data,omitempty"`
	Error *APIError `json:"error,omitempty"`
}

type APIError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

func apiOK(data any) APIResult { return APIResult{OK: true, Data: data} }

func (a *App) apiFail(operation string, err error) APIResult {
	if err == nil {
		return APIResult{OK: false, Error: &APIError{Code: domain.CodeInternal, Message: "未知错误。"}}
	}
	var ae *domain.AppError
	if errors.As(err, &ae) {
		return APIResult{OK: false, Error: &APIError{Code: ae.Code, Message: ae.Message, Retryable: ae.Retryable}}
	}
	if a.runtime != nil && a.runtime.Logger != nil {
		a.runtime.Logger.Warn("api.error", "operation", operation, "error", err.Error())
	}
	return APIResult{OK: false, Error: &APIError{Code: domain.CodeInternal, Message: "操作未完成，请稍后重试并查看本地日志。", Retryable: true}}
}

func (a *App) requestContext() (context.Context, context.CancelFunc) {
	if a.ctx != nil {
		return context.WithTimeout(a.ctx, 2*time.Minute)
	}
	return context.WithTimeout(context.Background(), 2*time.Minute)
}
