package domain

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrorCode 业务错误码，统一响应格式中 code 字段使用该值。
type ErrorCode string

const (
	// ErrCodeNotFound 资源不存在。
	ErrCodeNotFound ErrorCode = "NOT_FOUND"
	// ErrCodeConflict 状态冲突/唯一性冲突。
	ErrCodeConflict ErrorCode = "CONFLICT"
	// ErrCodeValidation 参数或业务校验失败。
	ErrCodeValidation ErrorCode = "VALIDATION_ERROR"
	// ErrCodeInvalidState 非法状态迁移。
	ErrCodeInvalidState ErrorCode = "INVALID_STATE"
	// ErrCodeInternal 内部错误。
	ErrCodeInternal ErrorCode = "INTERNAL_ERROR"
	// ErrCodeBadRequest 请求体解析失败。
	ErrCodeBadRequest ErrorCode = "BAD_REQUEST"
)

// AppError 领域层统一业务错误。
type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Detail  string    `json:"detail,omitempty"`
	Status  int       `json:"-"`
}

// Error 实现 error 接口。
func (e *AppError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Detail)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewError 构造业务错误。
func NewError(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: statusForCode(code)}
}

// NewErrorf 构造带格式化消息的业务错误。
func NewErrorf(code ErrorCode, format string, args ...any) *AppError {
	return &AppError{Code: code, Message: fmt.Sprintf(format, args...), Status: statusForCode(code)}
}

// WithDetail 为错误补充细节信息。
func (e *AppError) WithDetail(detail string) *AppError {
	e.Detail = detail
	return e
}

// statusForCode 将业务错误码映射为 HTTP 状态码。
func statusForCode(code ErrorCode) int {
	switch code {
	case ErrCodeNotFound:
		return http.StatusNotFound
	case ErrCodeConflict:
		return http.StatusConflict
	case ErrCodeValidation, ErrCodeInvalidState:
		return http.StatusBadRequest
	case ErrCodeBadRequest:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// AsAppError 将任意 error 转换为 *AppError；
// 非业务错误统一包装为内部错误。
func AsAppError(err error) *AppError {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return NewError(ErrCodeInternal, "internal server error").WithDetail(err.Error())
}

// Sentinel errors：供 store 层使用，便于上层用 errors.Is 判断。
var (
	// ErrNotFound 通用资源不存在。
	ErrNotFound = errors.New("resource not found")
	// ErrConflict 通用冲突。
	ErrConflict = errors.New("conflict")
)

// IsNotFound 判断错误是否为「不存在」。
func IsNotFound(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == ErrCodeNotFound
	}
	return errors.Is(err, ErrNotFound)
}
