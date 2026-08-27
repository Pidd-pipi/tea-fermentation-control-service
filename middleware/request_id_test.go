package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDFromHeader(t *testing.T) {
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := GetRequestID(r.Context()); got != "trace-123" {
			t.Errorf("应保留请求头中的 trace id：%s", got)
		}
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(RequestIDHeader, "trace-123")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Header().Get(RequestIDHeader) != "trace-123" {
		t.Error("响应头应包含 trace id")
	}
}

func TestRequestIDGenerated(t *testing.T) {
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := GetRequestID(r.Context())
		if len(rid) != 32 {
			t.Errorf("生成的 trace id 应为 32 位十六进制：%s", rid)
		}
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rid := rec.Header().Get(RequestIDHeader); len(rid) != 32 {
		t.Errorf("响应头应包含生成的 trace id：%s", rid)
	}
}
