package service

import (
	"context"
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

func submit(t *testing.T, svc *Services, batchID string, temp, hum float64, ts time.Time) *SubmitReadingResult {
	t.Helper()
	res, err := svc.Ferment.SubmitReading(context.Background(), batchID, SubmitReadingInput{
		Temperature: temp, Humidity: hum, Timestamp: ts,
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// TestNoAlertAfterRecoveryGap 偏离序列中间出现过恢复后，不得再按旧序列生成告警。
func TestNoAlertAfterRecoveryGap(t *testing.T) {
	svc := newTestServices(t)
	b := createTestBatch(t, svc, "R-AL1")
	base := time.Now().UTC().Truncate(time.Second)

	// t0 偏离、t5 偏离、t10 恢复、t11 再次偏离：序列被恢复打断，不应告警。
	submit(t, svc, b.ID, 25, 90, base)
	submit(t, svc, b.ID, 25, 90, base.Add(5*time.Minute))
	submit(t, svc, b.ID, 30, 90, base.Add(10*time.Minute))
	res := submit(t, svc, b.ID, 25, 90, base.Add(11*time.Minute))
	if len(res.NewAlerts) != 0 {
		t.Fatalf("恢复后再次偏离不应生成告警，得到 %d 条", len(res.NewAlerts))
	}
}

// TestHumidityDeviationAlertFires 湿度持续偏离同样必须触发湿度告警。
func TestHumidityDeviationAlertFires(t *testing.T) {
	svc := newTestServices(t)
	b := createTestBatch(t, svc, "R-AL2")
	base := time.Now().UTC().Truncate(time.Second)

	// 温度正常（30 在 28~32 内），湿度 70 低于下限 85-5=80 -> 持续偏离。
	submit(t, svc, b.ID, 30, 70, base)
	submit(t, svc, b.ID, 30, 70, base.Add(5*time.Minute))
	res := submit(t, svc, b.ID, 30, 70, base.Add(11*time.Minute))
	if len(res.NewAlerts) != 1 {
		t.Fatalf("湿度持续偏离应生成 1 条告警，得到 %d", len(res.NewAlerts))
	}
	if res.NewAlerts[0].Type != domain.DeviationHumidity {
		t.Fatalf("告警类型应为湿度，得到 %s", res.NewAlerts[0].Type)
	}
}

// TestResolvedAlertDedupResets 已处置的告警不应继续压制去重窗口内的新告警。
func TestResolvedAlertDedupResets(t *testing.T) {
	svc := newTestServices(t)
	b := createTestBatch(t, svc, "R-AL3")
	base := time.Now().UTC().Truncate(time.Second)

	submit(t, svc, b.ID, 25, 90, base)
	submit(t, svc, b.ID, 25, 90, base.Add(5*time.Minute))
	res := submit(t, svc, b.ID, 25, 90, base.Add(11*time.Minute))
	if len(res.NewAlerts) != 1 {
		t.Fatalf("应生成首条告警，得到 %d", len(res.NewAlerts))
	}
	alertID := res.NewAlerts[0].ID

	// 处置该告警。
	if _, err := svc.Alerts.ResolveAlert(context.Background(), alertID, "已调整设备", "tester"); err != nil {
		t.Fatal(err)
	}
	// 5 分钟后再偏离（仍在上次告警的 15 分钟窗口内，但告警已处置）。
	res2 := submit(t, svc, b.ID, 25, 90, base.Add(16*time.Minute))
	if len(res2.NewAlerts) != 0 {
		t.Fatalf("已处置告警后窗口内再次偏离不应重复告警，得到 %d", len(res2.NewAlerts))
	}
}

// TestResolveRecordsTimestamp 处置告警必须记录处置时间。
func TestResolveRecordsTimestamp(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-AL4")
	base := time.Now().UTC().Truncate(time.Second)
	submit(t, svc, b.ID, 25, 90, base)
	submit(t, svc, b.ID, 25, 90, base.Add(5*time.Minute))
	res := submit(t, svc, b.ID, 25, 90, base.Add(11*time.Minute))
	if len(res.NewAlerts) != 1 {
		t.Fatalf("应生成告警，得到 %d", len(res.NewAlerts))
	}
	alertID := res.NewAlerts[0].ID
	resolved, err := svc.Alerts.ResolveAlert(ctx, alertID, "已处理", "tester")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.ResolvedAt == nil {
		t.Fatal("处置告警后应记录处置时间 ResolvedAt")
	}
}
