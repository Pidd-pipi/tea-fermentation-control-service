package httpapi

import (
	"net/http"
	"testing"
)

// TestListOffsetOverflowNoPanic 列表接口 offset 超过总数不得 panic，应返回空页。
func TestListOffsetOverflowNoPanic(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/curves?offset=99999", nil)
	if resp.StatusCode == http.StatusInternalServerError {
		t.Fatalf("offset 超界不应 500 panic：%v", body)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("offset 超界应返回空页 200，得到 %d", resp.StatusCode)
	}
	items, _ := body["data"].([]any)
	if len(items) != 0 {
		t.Fatalf("offset 超界应返回空数组，得到 %d 条", len(items))
	}
}

// TestDeviceLogMissingBatchNoPanic 对不存在的批次写设备日志不得 panic，应返回 404。
func TestDeviceLogMissingBatchNoPanic(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/batches/no-such-batch-004/device-log", map[string]any{
		"device": "heater", "action": "on", "reason": "低温联动",
	})
	if resp.StatusCode == http.StatusInternalServerError {
		t.Fatalf("缺失批次设备日志不应 500 panic：%v", body)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("缺失批次设备日志应 404，得到 %d：%v", resp.StatusCode, body)
	}
}

// TestDeviceFaultMissingBatchNoPanic 对不存在的批次上报设备故障不得假成功，应返回 404。
func TestDeviceFaultMissingBatchNoPanic(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/batches/no-such-batch-004/device-fault", map[string]any{
		"device": "heater", "reason": "加热管烧毁",
	})
	if resp.StatusCode == http.StatusInternalServerError {
		t.Fatalf("缺失批次设备故障不应 500 panic：%v", body)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("缺失批次设备故障应 404，得到 %d：%v", resp.StatusCode, body)
	}
}

// TestDeviceRecoverMissingBatchNoPanic 对不存在的批次做设备恢复不得假成功，应返回 404。
func TestDeviceRecoverMissingBatchNoPanic(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/batches/no-such-batch-004/device-recover", map[string]any{
		"device": "heater", "reason": "已更换",
	})
	if resp.StatusCode == http.StatusInternalServerError {
		t.Fatalf("缺失批次设备恢复不应 500 panic：%v", body)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("缺失批次设备恢复应 404，得到 %d：%v", resp.StatusCode, body)
	}
}
