package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime/debug"

	"example.com/tea-fermentation-control-service/domain"
)

// ErrorBody 统一错误响应结构。
type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Detail    string `json:"detail,omitempty"`
	RequestID string `json:"requestId,omitempty"`
}

// ErrorHandler 中间件：统一处理 handler 抛出的业务错误与 panic，
// 保证任何异常都以统一 JSON 错误格式返回，不会向客户端泄漏堆栈。
func ErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("http_panic", "panic", rec, "stack", string(debug.Stack()))
				appErr := domain.NewError(domain.ErrCodeInternal, "服务器内部错误")
				writeError(w, r, appErr)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// writeError 将业务错误写入统一格式响应。
func writeError(w http.ResponseWriter, r *http.Request, appErr *domain.AppError) {
	if appErr == nil {
		appErr = domain.NewError(domain.ErrCodeInternal, "服务器内部错误")
	}
	body := ErrorBody{
		Code:      string(appErr.Code),
		Message:   appErr.Message,
		Detail:    appErr.Detail,
		RequestID: GetRequestID(r.Context()),
	}
	data, _ := json.Marshal(body)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(appErr.Status)
	_, _ = w.Write(data)
}

// WriteError 供 handler 直接写入统一错误响应。
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	writeError(w, r, domain.AsAppError(err))
}
