package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"example.com/tea-fermentation-control-service/middleware"
)

// TestRequestIdPropagatedInResponse 响应体的 requestId 必须与请求头一致。
func TestRequestIdPropagatedInResponse(t *testing.T) {
	ts := newTestServer(t)
	req, err := http.NewRequest(http.MethodGet, ts.URL+"/api/curves", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(middleware.RequestIDHeader, "trace-abc-123")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if rid, _ := body["requestId"].(string); rid != "trace-abc-123" {
		t.Fatalf("响应体 requestId 应为 trace-abc-123，得到 %q", rid)
	}
}

// TestErrorResponseHasRequestId 错误响应体的 requestId 也必须与请求头一致。
func TestErrorResponseHasRequestId(t *testing.T) {
	ts := newTestServer(t)
	req, err := http.NewRequest(http.MethodGet, ts.URL+"/api/nope-404", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(middleware.RequestIDHeader, "trace-err-456")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if rid, _ := body["requestId"].(string); rid != "trace-err-456" {
		t.Fatalf("错误响应 requestId 应为 trace-err-456，得到 %q", rid)
	}
}
