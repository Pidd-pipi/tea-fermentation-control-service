package httpapi

import (
	"net/http"
	"testing"
)

// TestAuditLogPaginationConsistent 审计日志分页的 total 与各页内容必须一致。
func TestAuditLogPaginationConsistent(t *testing.T) {
	ts := newTestServer(t)
	_, curves := doJSON(t, http.MethodGet, ts.URL+"/api/curves", nil)
	curveID := curves["data"].([]any)[0].(map[string]any)["id"].(string)

	// 创建 3 个批次，产生多条审计日志。
	for i := 0; i < 3; i++ {
		resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/batches", map[string]any{
			"batchNo":      "AP-" + string(rune('A'+i)),
			"roomId":       "R-AP-" + string(rune('A'+i)),
			"teaGrade":     "特级",
			"inputAmount":  100,
			"targetCurveId": curveID,
		})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("投料失败：%d", resp.StatusCode)
		}
	}

	// 第一页 limit=2
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/audit-logs?limit=2&offset=0", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("审计分页失败：%d", resp.StatusCode)
	}
	total := resp.Header.Get("X-Total-Count")
	if total == "" || total == "0" {
		t.Fatalf("审计 total 应为正数，得到 %q", total)
	}
	items, _ := body["data"].([]any)
	if len(items) != 2 {
		t.Fatalf("第一页应返回 2 条，得到 %d", len(items))
	}

	// 第二页 offset=2 不应为空（至少还有 1 条）
	resp2, body2 := doJSON(t, http.MethodGet, ts.URL+"/api/audit-logs?limit=2&offset=2", nil)
	items2, _ := body2["data"].([]any)
	if resp2.StatusCode != http.StatusOK || len(items2) == 0 {
		t.Fatalf("第二页不应为空（至少 1 条），得到 %d 条", len(items2))
	}
}

// TestCurveWriteAudited 对曲线的写操作必须留下 http.request 审计。
func TestCurveWriteAudited(t *testing.T) {
	ts := newTestServer(t)
	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/curves", map[string]any{
		"name": "审计验证曲线", "teaType": "红茶",
		"targetTempMin": 28, "targetTempMax": 32,
		"targetHumidityMin": 85, "targetHumidityMax": 95,
		"targetDurationMin": 180, "targetDurationMax": 300,
		"tempWeight": 1.0, "humidityWeight": 1.0,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("创建曲线失败：%d", resp.StatusCode)
	}
	_, auditBody := doJSON(t, http.MethodGet, ts.URL+"/api/audit-logs", nil)
	logs, _ := auditBody["data"].([]any)
	httpAudit := false
	curveAudit := false
	for _, l := range logs {
		m := l.(map[string]any)
		action, _ := m["action"].(string)
		if action == "http.request" {
			httpAudit = true
		}
		if action == "curve.create" {
			curveAudit = true
		}
	}
	if !httpAudit || !curveAudit {
		t.Fatalf("曲线写操作应留下 http.request 与 curve.create 审计（http=%v curve=%v）", httpAudit, curveAudit)
	}
}
