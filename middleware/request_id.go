// Package middleware 提供 HTTP 横切关注点：请求追踪、审计、错误处理。
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// requestIDKey 是 context 中保存 trace id 的私有键。
type requestIDKey struct{}

// RequestIDHeader 请求 ID 使用的响应头名称。
const RequestIDHeader = "X-Request-Id"

// RequestID 中间件：从请求头读取或生成 trace id，
// 注入 context 与响应头，贯穿 handler -> service -> audit 全链路。
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get(RequestIDHeader)
		if rid == "" {
			rid = newRequestID()
		}
		ctx := context.WithValue(r.Context(), requestIDKey{}, rid)
		w.Header().Set(RequestIDHeader, rid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID 从 context 中读取 trace id；无则返回空串。
func GetRequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey{}).(string); ok {
		return v
	}
	return ""
}

// newRequestID 生成 32 位十六进制 trace id。
func newRequestID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
