package errors

import (
	"fmt"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ErrorCode string

const (
	CodeInvalidInput  ErrorCode = "INVALID_INPUT"
	CodeNotFound      ErrorCode = "NOT_FOUND"
	CodeUnauthorized  ErrorCode = "UNAUTHORIZED"
	CodeForbidden     ErrorCode = "FORBIDDEN"
	CodeConflict      ErrorCode = "CONFLICT"
	CodeQuotaExceeded ErrorCode = "QUOTA_EXCEEDED"
	CodeRateLimited   ErrorCode = "RATE_LIMITED"
	CodeProviderError ErrorCode = "PROVIDER_ERROR"
	CodeInternal      ErrorCode = "INTERNAL_ERROR"
	CodeUnavailable   ErrorCode = "SERVICE_UNAVAILABLE"
	CodeTimeout       ErrorCode = "TIMEOUT"
	CodePayloadTooLarge ErrorCode = "PAYLOAD_TOO_LARGE"
)

type AppError struct {
	Code    ErrorCode   `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
	Cause   error       `json:"-"`
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

var httpStatusMap = map[ErrorCode]int{
	CodeInvalidInput:    http.StatusBadRequest,
	CodeNotFound:        http.StatusNotFound,
	CodeUnauthorized:    http.StatusUnauthorized,
	CodeForbidden:       http.StatusForbidden,
	CodeConflict:        http.StatusConflict,
	CodeQuotaExceeded:   http.StatusTooManyRequests,
	CodeRateLimited:     http.StatusTooManyRequests,
	CodeProviderError:   http.StatusBadGateway,
	CodeInternal:        http.StatusInternalServerError,
	CodeUnavailable:     http.StatusServiceUnavailable,
	CodeTimeout:         http.StatusGatewayTimeout,
	CodePayloadTooLarge: http.StatusRequestEntityTooLarge,
}

func (e *AppError) HTTPStatus() int {
	if s, ok := httpStatusMap[e.Code]; ok {
		return s
	}
	return http.StatusInternalServerError
}

var grpcCodeMap = map[ErrorCode]codes.Code{
	CodeInvalidInput:    codes.InvalidArgument,
	CodeNotFound:        codes.NotFound,
	CodeUnauthorized:    codes.Unauthenticated,
	CodeForbidden:       codes.PermissionDenied,
	CodeConflict:        codes.AlreadyExists,
	CodeQuotaExceeded:   codes.ResourceExhausted,
	CodeRateLimited:     codes.ResourceExhausted,
	CodeProviderError:   codes.Unavailable,
	CodeInternal:        codes.Internal,
	CodeUnavailable:     codes.Unavailable,
	CodeTimeout:         codes.DeadlineExceeded,
	CodePayloadTooLarge: codes.InvalidArgument,
}

func (e *AppError) GRPCStatus() *status.Status {
	c, ok := grpcCodeMap[e.Code]
	if !ok {
		c = codes.Internal
	}
	return status.New(c, e.Message)
}

func InvalidInput(msg string, details ...interface{}) *AppError {
	var d interface{}
	if len(details) > 0 {
		d = details[0]
	}
	return &AppError{Code: CodeInvalidInput, Message: msg, Details: d}
}

func NotFound(resource, id string) *AppError {
	return &AppError{
		Code:    CodeNotFound,
		Message: fmt.Sprintf("%s not found: %s", resource, id),
	}
}

func Unauthorized(msg string) *AppError {
	return &AppError{Code: CodeUnauthorized, Message: msg}
}

func Forbidden(msg string) *AppError {
	return &AppError{Code: CodeForbidden, Message: msg}
}

func Conflict(msg string) *AppError {
	return &AppError{Code: CodeConflict, Message: msg}
}

func QuotaExceeded(resource string, limit int64) *AppError {
	return &AppError{
		Code:    CodeQuotaExceeded,
		Message: fmt.Sprintf("quota exceeded for %s (limit: %d)", resource, limit),
	}
}

func RateLimited(msg string) *AppError {
	return &AppError{Code: CodeRateLimited, Message: msg}
}

func ProviderError(provider string, cause error) *AppError {
	return &AppError{
		Code:    CodeProviderError,
		Message: fmt.Sprintf("provider %s error", provider),
		Cause:   cause,
	}
}

func Internal(msg string, cause error) *AppError {
	return &AppError{Code: CodeInternal, Message: msg, Cause: cause}
}

func Unavailable(msg string) *AppError {
	return &AppError{Code: CodeUnavailable, Message: msg}
}

func Wrap(err error, msg string) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return &AppError{
			Code:    appErr.Code,
			Message: msg + ": " + appErr.Message,
			Details: appErr.Details,
			Cause:   appErr.Cause,
		}
	}
	return &AppError{Code: CodeInternal, Message: msg, Cause: err}
}

func IsNotFound(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == CodeNotFound
	}
	return false
}

func IsUnauthorized(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == CodeUnauthorized
	}
	return false
}
