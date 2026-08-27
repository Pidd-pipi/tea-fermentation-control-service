package service

import (
	"context"
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

func TestResolveAlert(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()

	now := time.Now().UTC()
	alert := domain.NewDeviationAlert("b1", "R1", domain.DeviationTemperature, "温度偏离", now)
	alert.ID = svc.Store.NewID()
	if err := svc.Store.CreateAlert(ctx, alert); err != nil {
		t.Fatal(err)
	}
	resolved, err := svc.Alerts.ResolveAlert(ctx, alert.ID, "已调整设备", "tester")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != domain.AlertStatusResolved || resolved.Resolution != "已调整设备" {
		t.Errorf("处置结果错误：%+v", resolved)
	}
	// 重复处置应失败
	if _, err := svc.Alerts.ResolveAlert(ctx, alert.ID, "again", "tester"); err == nil {
		t.Error("重复处置应失败")
	}
	// 缺处置说明应失败
	alert2 := domain.NewDeviationAlert("b1", "R1", domain.DeviationHumidity, "湿度偏离", now)
	alert2.ID = svc.Store.NewID()
	_ = svc.Store.CreateAlert(ctx, alert2)
	if _, err := svc.Alerts.ResolveAlert(ctx, alert2.ID, "", "tester"); err == nil {
		t.Error("缺处置说明应失败")
	}
}

func TestListAlertsFilter(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-A1")

	base := time.Now().UTC().Truncate(time.Second)
	for _, d := range []time.Duration{0, 5 * time.Minute, 11 * time.Minute} {
		if _, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
			Temperature: 25, Humidity: 90, Timestamp: base.Add(d),
		}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := svc.Alerts.ListAlerts(ctx, store.AlertFilter{BatchID: b.ID})
	if err != nil || len(all) != 1 {
		t.Fatalf("应生成 1 条告警：%d %v", len(all), err)
	}
	open, _ := svc.Alerts.ListAlerts(ctx, store.AlertFilter{BatchID: b.ID, Status: "open"})
	if len(open) != 1 {
		t.Errorf("待处置应为 1 条：%d", len(open))
	}
	if _, err := svc.Alerts.ListAlerts(ctx, store.AlertFilter{Status: "bogus"}); err == nil {
		t.Error("非法状态过滤应失败")
	}
}
