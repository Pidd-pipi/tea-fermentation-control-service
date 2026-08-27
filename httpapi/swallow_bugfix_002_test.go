package httpapi

import (
	"net/http"
	"testing"
)

// TestInvalidCurveCreateReportsError 创建曲线参数不合法必须返回错误，不得假成功。
func TestInvalidCurveCreateReportsError(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/curves", map[string]any{
		"name": "", "teaType": "红茶",
		"targetTempMin": 40, "targetTempMax": 30,
		"targetHumidityMin": 85, "targetHumidityMax": 95,
		"targetDurationMin": 180, "targetDurationMax": 300,
		"tempWeight": 1.0, "humidityWeight": 1.0,
	})
	if resp.StatusCode == http.StatusCreated {
		t.Fatalf("非法曲线创建不应假成功：%v", body)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("非法曲线创建应 400，得到 %d：%v", resp.StatusCode, body)
	}
}

// TestInvalidCurveUpdateReportsError 更新曲线参数不合法必须返回错误，不得假成功。
func TestInvalidCurveUpdateReportsError(t *testing.T) {
	ts := newTestServer(t)
	_, curves := doJSON(t, http.MethodGet, ts.URL+"/api/curves", nil)
	curveID := curves["data"].([]any)[0].(map[string]any)["id"].(string)

	resp, body := doJSON(t, http.MethodPut, ts.URL+"/api/curves/"+curveID, map[string]any{
		"name": "", "teaType": "红茶",
		"targetTempMin": 28, "targetTempMax": 32,
		"targetHumidityMin": 85, "targetHumidityMax": 95,
		"targetDurationMin": 180, "targetDurationMax": 300,
		"tempWeight": 1.0, "humidityWeight": 1.0,
	})
	if resp.StatusCode == http.StatusOK {
		t.Fatalf("非法曲线更新不应假成功：%v", body)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("非法曲线更新应 400，得到 %d：%v", resp.StatusCode, body)
	}
}

// TestInvalidSampleCreateReportsError 取样参数越界必须返回错误，不得假成功。
func TestInvalidSampleCreateReportsError(t *testing.T) {
	ts := newTestServer(t)
	_, curves := doJSON(t, http.MethodGet, ts.URL+"/api/curves", nil)
	curveID := curves["data"].([]any)[0].(map[string]any)["id"].(string)

	resp, batchBody := doJSON(t, http.MethodPost, ts.URL+"/api/batches", map[string]any{
		"batchNo": "SW-1", "roomId": "R-SW1", "teaGrade": "特级",
		"inputAmount": 100, "targetCurveId": curveID,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("投料失败：%d", resp.StatusCode)
	}
	batchID := batchBody["data"].(map[string]any)["id"].(string)

	resp2, body2 := doJSON(t, http.MethodPost, ts.URL+"/api/batches/"+batchID+"/samples", map[string]any{
		"fermentDegree": 9, "color": "红褐", "aroma": "花果香", "sampler": "tester",
	})
	if resp2.StatusCode == http.StatusCreated {
		t.Fatalf("越界取样不应假成功：%v", body2)
	}
	if resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("越界取样应 400，得到 %d：%v", resp2.StatusCode, body2)
	}
}

// TestResolveMissingAlertReportsError 处置不存在的告警必须返回错误，不得假成功。
func TestResolveMissingAlertReportsError(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/alerts/no-such-alert-002/resolve", map[string]any{
		"resolution": "已处理",
	})
	if resp.StatusCode == http.StatusOK {
		t.Fatalf("处置缺失告警不应假成功：%v", body)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("处置缺失告警应 404，得到 %d：%v", resp.StatusCode, body)
	}
}
