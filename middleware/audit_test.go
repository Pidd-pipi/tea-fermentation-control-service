package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditLoggerRecordsWrites(t *testing.T) {
	var recorded []string
	logger := NewAuditLogger(func(ctx context.Context, action, entity, entityID, operator, detail, requestID string) error {
		recorded = append(recorded, action+"|"+detail)
		return nil
	})
	handler := logger.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/batches", nil)
	req.Header.Set("X-Operator", "tester")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if len(recorded) != 1 {
		t.Fatalf("写请求应记录审计：%v", recorded)
	}
	if recorded[0] != "http.request|POST /api/batches -> Created" {
		t.Errorf("审计内容错误：%s", recorded[0])
	}
}

func TestAuditLoggerSkipsGetAndReadings(t *testing.T) {
	var recorded []string
	logger := NewAuditLogger(func(ctx context.Context, action, entity, entityID, operator, detail, requestID string) error {
		recorded = append(recorded, detail)
		return nil
	})
	handler := logger.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	// GET 不记录
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/batches", nil))
	// /readings 写请求跳过
	rec2 := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/batches/b1/readings", nil)
	handler.ServeHTTP(rec2, req)

	if len(recorded) != 0 {
		t.Errorf("GET 与采集请求不应记录：%v", recorded)
	}
}
