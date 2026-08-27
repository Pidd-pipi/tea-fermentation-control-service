package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/tea-fermentation-control-service/domain"
)

func TestErrorHandlerPanicRecovery(t *testing.T) {
	handler := ErrorHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("panic 应返回 500：%d", rec.Code)
	}
	var body ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("响应应为 JSON：%v", err)
	}
	if body.Code != string(domain.ErrCodeInternal) {
		t.Errorf("错误码应为 INTERNAL_ERROR：%s", body.Code)
	}
}

func TestWriteErrorFormat(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, domain.NewError(domain.ErrCodeNotFound, "批次不存在"))
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("应返回 404：%d", rec.Code)
	}
	var body ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "NOT_FOUND" || body.Message != "批次不存在" {
		t.Errorf("错误体错误：%+v", body)
	}
}
