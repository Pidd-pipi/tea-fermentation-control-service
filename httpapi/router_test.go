package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/service"
	"example.com/tea-fermentation-control-service/store"
	"example.com/tea-fermentation-control-service/web"
)

// newTestServer 构造带真实中间件链的测试服务。
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	cfg := config.Default()
	cfg.DataFile = ""
	cfg.PersistOnWrite = false
	st := store.NewMemoryStore("", false)
	ctx := context.Background()
	if _, err := st.SeedDefaultCurves(ctx, cfg.TargetPointsScale); err != nil {
		t.Fatal(err)
	}
	svc := service.NewServices(st, cfg)
	router := NewRouter(svc, web.Files)
	ts := httptest.NewServer(router.Handler())
	t.Cleanup(func() {
		ts.Close()
		_ = st.Close(ctx)
	})
	return ts
}

func doJSON(t *testing.T, method, url string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Operator", "tester")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var parsed map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&parsed)
	return resp, parsed
}

func TestHealthz(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/healthz", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz 应返回 200：%d", resp.StatusCode)
	}
	if body["code"] != float64(0) {
		t.Errorf("统一响应 code 应为 0：%v", body["code"])
	}
	data, ok := body["data"].(map[string]any)
	if !ok || data["status"] != "ok" {
		t.Errorf("healthz data 错误：%v", body["data"])
	}
}

func TestServeIndex(t *testing.T) {
	ts := newTestServer(t)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/ 应返回 200：%d", resp.StatusCode)
	}
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	if !strings.Contains(buf.String(), "茶叶发酵工艺曲线控制服务") {
		t.Error("首页应包含应用标题")
	}
}

func TestFullFermentationChain(t *testing.T) {
	ts := newTestServer(t)

	// 1. 获取默认曲线
	_, curvesBody := doJSON(t, http.MethodGet, ts.URL+"/api/curves", nil)
	curves, _ := curvesBody["data"].([]any)
	if len(curves) == 0 {
		t.Fatal("应存在默认曲线")
	}
	curve := curves[0].(map[string]any)
	curveID := curve["id"].(string)

	// 2. 投料创建批次
	resp, batchBody := doJSON(t, http.MethodPost, ts.URL+"/api/batches", map[string]any{
		"batchNo": "IT-001", "roomId": "ROOM-X", "teaGrade": "特级",
		"inputAmount": 100, "targetCurveId": curveID,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("投料应 201：%d %v", resp.StatusCode, batchBody)
	}
	batch := batchBody["data"].(map[string]any)
	batchID := batch["id"].(string)

	// 3. 发酵间唯一性：同房间再投料应 409
	resp, conflictBody := doJSON(t, http.MethodPost, ts.URL+"/api/batches", map[string]any{
		"batchNo": "IT-002", "roomId": "ROOM-X", "teaGrade": "一级",
		"inputAmount": 50, "targetCurveId": curveID,
	})
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("同房间投料应 409：%d %v", resp.StatusCode, conflictBody)
	}

	// 4. 开始发酵
	resp, startBody := doJSON(t, http.MethodPost, ts.URL+"/api/batches/"+batchID+"/start", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("开始发酵失败：%d %v", resp.StatusCode, startBody)
	}

	// 5. 环境采集（正常温湿度）
	resp, readingBody := doJSON(t, http.MethodPost, ts.URL+"/api/batches/"+batchID+"/readings", map[string]any{
		"temperature": 30, "humidity": 90,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("采集失败：%d %v", resp.StatusCode, readingBody)
	}

	// 6. 进度查询
	resp, progressBody := doJSON(t, http.MethodGet, ts.URL+"/api/batches/"+batchID+"/progress", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("进度查询失败：%d", resp.StatusCode)
	}
	pdata := progressBody["data"].(map[string]any)
	if pdata["accumulatedPoints"].(float64) <= 0 {
		t.Error("采集后累计积分应大于 0")
	}

	// 7. 取样判定（适中 -> 完成）
	resp, sampleBody := doJSON(t, http.MethodPost, ts.URL+"/api/batches/"+batchID+"/samples", map[string]any{
		"fermentDegree": 3, "color": "红褐", "aroma": "花果香", "sampler": "tester",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("取样判定失败：%d %v", resp.StatusCode, sampleBody)
	}
	sdata := sampleBody["data"].(map[string]any)
	if sdata["verdict"] != "proper" {
		t.Errorf("判定应为 proper：%v", sdata["verdict"])
	}
	if sdata["nextStatus"] != "completed" {
		t.Errorf("适中应完成：%v", sdata["nextStatus"])
	}

	// 8. 终态批次采集应 400
	resp, _ = doJSON(t, http.MethodPost, ts.URL+"/api/batches/"+batchID+"/readings", map[string]any{
		"temperature": 30, "humidity": 90,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("终态采集应 400：%d", resp.StatusCode)
	}

	// 9. 审计日志应有投料/取样记录
	_, auditBody := doJSON(t, http.MethodGet, ts.URL+"/api/audit-logs", nil)
	logs, _ := auditBody["data"].([]any)
	actions := map[string]bool{}
	for _, l := range logs {
		actions[l.(map[string]any)["action"].(string)] = true
	}
	if !actions["batch.input"] || !actions["sample.record"] {
		t.Errorf("审计应包含投料与取样：%v", actions)
	}
}

func TestDeviationAlertChain(t *testing.T) {
	ts := newTestServer(t)
	_, curvesBody := doJSON(t, http.MethodGet, ts.URL+"/api/curves", nil)
	curve := curvesBody["data"].([]any)[0].(map[string]any)

	_, batchBody := doJSON(t, http.MethodPost, ts.URL+"/api/batches", map[string]any{
		"batchNo": "DA-001", "roomId": "ROOM-Y", "teaGrade": "特级",
		"inputAmount": 100, "targetCurveId": curve["id"].(string),
	})
	batchID := batchBody["data"].(map[string]any)["id"].(string)
	_, _ = doJSON(t, http.MethodPost, ts.URL+"/api/batches/"+batchID+"/start", nil)

	// 持续低温 11 分钟（三跳）
	base := "2026-08-25T10:00:00Z"
	times := []string{base, "2026-08-25T10:05:00Z", "2026-08-25T10:11:00Z"}
	for _, tsStr := range times {
		resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/batches/"+batchID+"/readings", map[string]any{
			"temperature": 25, "humidity": 90, "timestamp": tsStr,
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("采集失败：%d", resp.StatusCode)
		}
	}

	// 告警应生成
	_, alertsBody := doJSON(t, http.MethodGet, ts.URL+"/api/alerts?status=open", nil)
	alerts, _ := alertsBody["data"].([]any)
	if len(alerts) != 1 {
		t.Fatalf("应生成 1 条告警：%d", len(alerts))
	}
	alert := alerts[0].(map[string]any)
	if alert["type"] != "temperature" {
		t.Errorf("告警类型应为 temperature：%v", alert["type"])
	}

	// 处置告警
	resp, resolveBody := doJSON(t, http.MethodPost, ts.URL+"/api/alerts/"+alert["id"].(string)+"/resolve", map[string]any{
		"resolution": "已调整设备",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("处置失败：%d %v", resp.StatusCode, resolveBody)
	}
	_, alertsBody2 := doJSON(t, http.MethodGet, ts.URL+"/api/alerts?status=open", nil)
	if len(alertsBody2["data"].([]any)) != 0 {
		t.Error("处置后不应有待处置告警")
	}
}

func TestUnknownAPI404(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/nope", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("未知 API 应 404：%d", resp.StatusCode)
	}
	if body["code"] != "NOT_FOUND" {
		t.Errorf("统一错误格式错误：%v", body)
	}
}

func TestServeAssets(t *testing.T) {
	ts := newTestServer(t)
	for _, path := range []string{
		"/assets/app.js", "/assets/style.css", "/assets/api.js",
		"/assets/components/batch-card.js", "/assets/hooks/use-batch.js",
		"/assets/pages/overview.js",
	} {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s 应返回 200：%d", path, resp.StatusCode)
		}
	}
	// 未知静态资源应统一 JSON 404
	resp, err := http.Get(ts.URL + "/assets/nope.js")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("未知静态资源应 404：%d", resp.StatusCode)
	}
}
