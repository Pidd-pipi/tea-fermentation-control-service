package middleware

import (
	"context"
	"net/http"
	"strings"

	"example.com/tea-fermentation-control-service/domain"
)

// AuditRecorder 审计记录回调签名：由调用方注入 service 层实现。
type AuditRecorder func(ctx context.Context, action, entity, entityID, operator, detail, requestID string) error

// AuditLogger 审计日志中间件：为所有写请求（POST/PUT/DELETE）
// 记录一条 http.request 审计，跳过采集上报等高频接口避免噪音。
type AuditLogger struct {
	Record AuditRecorder
	// SkipPaths 不做 HTTP 级审计的路径前缀。
	SkipPaths []string
}

// NewAuditLogger 构造审计中间件。
func NewAuditLogger(record AuditRecorder) *AuditLogger {
	return &AuditLogger{
		Record: record,
		SkipPaths: []string{
			"/api/batches/", // 采集/设备日志等高频写操作由 service 层专门审计
			"/api/curves",
			"/api/alerts",
		},
	}
}

// Middleware 返回审计中间件函数。
func (a *AuditLogger) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.Record == nil {
			next.ServeHTTP(w, r)
			return
		}
		method := r.Method
		path := r.URL.Path
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)

		if !isWriteMethod(method) {
			return
		}
		for _, prefix := range a.SkipPaths {
			if strings.HasPrefix(path, prefix) {
				return
			}
		}
		operator := r.Header.Get("X-Operator")
		if operator == "" {
			operator = "anonymous"
		}
		_ = a.Record(r.Context(), domain.ActionHTTPRequest, "http", "",
			operator, method+" "+path+" -> "+http.StatusText(sw.status), GetRequestID(r.Context()))
	})
}

// isWriteMethod 判断是否为写请求。
func isWriteMethod(m string) bool {
	return m == http.MethodPost || m == http.MethodPut || m == http.MethodDelete || m == http.MethodPatch
}

// statusWriter 包装 ResponseWriter 以捕获状态码。
type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader 记录状态码。
func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Write 记录默认状态码 200。
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}
