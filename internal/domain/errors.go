package domain

import "fmt"

type AppError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
	Cause     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func Err(code, message string) *AppError { return &AppError{Code: code, Message: message} }
func ErrWrap(code, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, Cause: cause}
}
func (e *AppError) WithDetail(format string, args ...any) *AppError {
	return &AppError{Code: e.Code, Message: fmt.Sprintf(format, args...), Retryable: e.Retryable, Cause: e.Cause}
}

const (
	CodeInvalid       = "INVALID_INPUT"
	CodeNotFound      = "NOT_FOUND"
	CodeConflict      = "CONFLICT"
	CodeInUse         = "IN_USE"
	CodeUnsupported   = "UNSUPPORTED"
	CodeUnauthorized  = "UNAUTHORIZED"
	CodeRateLimited   = "RATE_LIMITED"
	CodeOffline       = "OFFLINE"
	CodeTimeout       = "TIMEOUT"
	CodeInternal      = "INTERNAL"
	CodeNotConfigured = "NOT_CONFIGURED"
	CodeStale         = "STALE"
	CodeCancelled     = "CANCELLED"
	CodeScope         = "SCOPE_CONFLICT"
	CodeUnverified    = "UNVERIFIED"
	CodeBlocked       = "BLOCKED"
)
