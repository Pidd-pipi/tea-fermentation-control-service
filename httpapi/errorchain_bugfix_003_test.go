package httpapi

import (
	"net/http"
	"testing"
)

// TestMissingBatchDetailReturns404 不存在的批次详情必须返回 404 而非 500。
func TestMissingBatchDetailReturns404(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/batches/does-not-exist-001", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("缺失批次详情应 404，得到 %d：%v", resp.StatusCode, body)
	}
	if body["code"] != "NOT_FOUND" {
		t.Errorf("错误码应为 NOT_FOUND：%v", body["code"])
	}
}

// TestMissingCurveGetReturns404 不存在的曲线必须返回 404 而非 500。
func TestMissingCurveGetReturns404(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/curves/does-not-exist-002", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("缺失曲线应 404，得到 %d：%v", resp.StatusCode, body)
	}
	if body["code"] != "NOT_FOUND" {
		t.Errorf("错误码应为 NOT_FOUND：%v", body["code"])
	}
}

// TestResolveMissingAlertReturns404 处置不存在的告警必须返回 404 而非 500。
func TestResolveMissingAlertReturns404(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/alerts/does-not-exist-003/resolve", map[string]any{
		"resolution": "已处理",
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("处置缺失告警应 404，得到 %d：%v", resp.StatusCode, body)
	}
	if body["code"] != "NOT_FOUND" {
		t.Errorf("错误码应为 NOT_FOUND：%v", body["code"])
	}
}

// TestProgressMissingBatchReturns404 不存在的批次查进度必须返回 404 而非 500。
func TestProgressMissingBatchReturns404(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/batches/does-not-exist-004/progress", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("缺失批次进度应 404，得到 %d：%v", resp.StatusCode, body)
	}
	if body["code"] != "NOT_FOUND" {
		t.Errorf("错误码应为 NOT_FOUND：%v", body["code"])
	}
}
