package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAccessLogHasRequestId 访问日志必须输出真实 requestId，而非占位符。
func TestAccessLogHasRequestId(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(old)

	handler := RequestID(AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	req := httptest.NewRequest(http.MethodGet, "/api/curves", nil)
	req.Header.Set(RequestIDHeader, "trace-log-789")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	out := buf.String()
	if !strings.Contains(out, "trace-log-789") {
		t.Fatalf("访问日志应包含真实 requestId trace-log-789，输出：%s", out)
	}
	if strings.Contains(out, `requestId=missing`) {
		t.Fatalf("访问日志不应输出占位符 missing：%s", out)
	}
	_ = context.Background()
}
