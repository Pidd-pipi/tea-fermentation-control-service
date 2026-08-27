package service

import (
	"context"
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

func TestSubmitReadingAccumulatesPoints(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-F1")

	base := time.Now().UTC().Truncate(time.Second)
	res, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 30, Humidity: 90, Timestamp: base,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 首条记录使用默认间隔 5 分钟：30*90*5/100 = 135
	if res.Reading.PointsAdded != 135 {
		t.Errorf("首条积分应为 135：%.1f", res.Reading.PointsAdded)
	}
	if res.Batch.AccumulatedPoints != 135 {
		t.Errorf("累计积分应为 135：%.1f", res.Batch.AccumulatedPoints)
	}
	// 第二条：间隔 5 分钟
	res2, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 30, Humidity: 90, Timestamp: base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Reading.IntervalMinutes != 5 {
		t.Errorf("间隔应为 5 分钟：%.1f", res2.Reading.IntervalMinutes)
	}
	if res2.Batch.AccumulatedPoints != 270 {
		t.Errorf("累计积分应为 270：%.1f", res2.Batch.AccumulatedPoints)
	}
}

func TestSubmitReadingRejectsTerminalBatch(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-F2")
	if _, err := svc.Batches.CompleteBatch(ctx, b.ID, "tester", ""); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 30, Humidity: 90, Timestamp: time.Now(),
	})
	if err == nil {
		t.Error("终态批次采集应失败")
	}
}

func TestDeviceLinkage(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-F3")

	base := time.Now().UTC().Truncate(time.Second)
	// 温度 25（低于下限 28）-> 应开启加热
	res, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 25, Humidity: 90, Timestamp: base,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLinkage(res.Linkages, domain.DeviceHeater, domain.DeviceActionOn) {
		t.Errorf("低温应开启加热：%+v", res.Linkages)
	}
	// 第二条：温度回到 30 -> 加热应关闭；湿度 70（低于下限 85）-> 应开启加湿
	res2, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 30, Humidity: 70, Timestamp: base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLinkage(res2.Linkages, domain.DeviceHeater, domain.DeviceActionOff) {
		t.Errorf("温度恢复应关闭加热：%+v", res2.Linkages)
	}
	if !hasLinkage(res2.Linkages, domain.DeviceHumidifier, domain.DeviceActionOn) {
		t.Errorf("低湿应开启加湿：%+v", res2.Linkages)
	}
	// 第三条：温湿度回到区间 -> 加湿应关闭
	res3, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 30, Humidity: 90, Timestamp: base.Add(10 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLinkage(res3.Linkages, domain.DeviceHumidifier, domain.DeviceActionOff) {
		t.Errorf("湿度恢复应关闭加湿：%+v", res3.Linkages)
	}
	// 设备日志应已写入
	logs, err := svc.Store.ListDeviceLogsByBatch(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) < 3 {
		t.Errorf("设备日志应至少 3 条，得到 %d", len(logs))
	}
}

func TestSustainedDeviationAlert(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-F4")

	base := time.Now().UTC().Truncate(time.Second)
	// 持续低温 25℃（低于阈值 26）：
	// t0、t0+5min、t0+11min 均偏离，跨度 11 分钟 >= 10 -> 生成告警
	if _, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 25, Humidity: 90, Timestamp: base,
	}); err != nil {
		t.Fatal(err)
	}
	res2, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 25, Humidity: 90, Timestamp: base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.NewAlerts) != 0 {
		t.Errorf("5 分钟跨度不应告警：%d", len(res2.NewAlerts))
	}
	res3, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 25, Humidity: 90, Timestamp: base.Add(11 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res3.NewAlerts) != 1 {
		t.Fatalf("11 分钟持续偏离应生成 1 条温度告警：%d", len(res3.NewAlerts))
	}
	if res3.NewAlerts[0].Type != domain.DeviationTemperature {
		t.Errorf("告警类型错误：%s", res3.NewAlerts[0].Type)
	}
}

func TestAlertDedupWindow(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-F5")

	base := time.Now().UTC().Truncate(time.Second)
	submit := func(d time.Duration) *SubmitReadingResult {
		res, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
			Temperature: 25, Humidity: 90, Timestamp: base.Add(d),
		})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	// 触发首条告警
	submit(0)
	submit(5 * time.Minute)
	r := submit(11 * time.Minute)
	if len(r.NewAlerts) != 1 {
		t.Fatalf("应生成首条告警：%d", len(r.NewAlerts))
	}
	// 15 分钟内同类型不重复告警
	r = submit(16 * time.Minute)
	if len(r.NewAlerts) != 0 {
		t.Errorf("16 分钟时距上次告警 5 分钟（<15）不应重复告警：%d", len(r.NewAlerts))
	}
	// 超过去重窗口（上次告警 11 分钟后 +16 分钟 = 27 分钟 > 15）应再次告警
	r = submit(27 * time.Minute)
	if len(r.NewAlerts) != 1 {
		t.Errorf("超过去重窗口应再次告警：%d", len(r.NewAlerts))
	}
}

func TestSamplingSuggestionAt80Percent(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()

	// 构造目标积分小的曲线：30*90*1*1*10/100 = 270
	curve, err := svc.Curves.CreateCurve(ctx, SaveCurveInput{
		Name:              "短时测试曲线",
		TeaType:           "测试",
		TargetTempMin:     28,
		TargetTempMax:     32,
		TargetHumidityMin: 85,
		TargetHumidityMax: 95,
		TargetDurationMin: 10,
		TargetDurationMax: 10,
		TempWeight:        1.0,
		HumidityWeight:    1.0,
	}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Batches.CreateBatch(ctx, CreateBatchInput{
		BatchNo: "S-1", RoomID: "R-S", TeaGrade: "特级",
		InputAmount: 100, TargetCurveID: curve.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Batches.StartBatch(ctx, b.ID, "tester"); err != nil {
		t.Fatal(err)
	}

	base := time.Now().UTC().Truncate(time.Second)
	// 第一条 5 分钟间隔：135 积分 -> 50%
	r1, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 30, Humidity: 90, Timestamp: base,
	})
	if err != nil {
		t.Fatal(err)
	}
	if r1.SamplingNowDue {
		t.Error("50% 进度不应提示取样")
	}
	// 第二条 5 分钟间隔：累计 270 -> 100% >= 80% 提示取样
	r2, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 30, Humidity: 90, Timestamp: base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r2.SamplingNowDue {
		t.Error("100% 进度应提示取样")
	}
	if !r2.Batch.SamplingSuggested {
		t.Error("批次应标记已提示取样")
	}
}

func TestDeviceFaultKeepWarm(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-F6")

	updated, err := svc.Ferment.ReportDeviceFault(ctx, b.ID, DeviceFaultInput{
		Device: domain.DeviceHeater, Reason: "加热管烧毁", Operator: "tester",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Mode != domain.BatchModeKeepWarm {
		t.Errorf("设备故障后应进入保温维持：%s", updated.Mode)
	}
	// 恢复
	recovered, err := svc.Ferment.RecoverDevice(ctx, b.ID, DeviceFaultInput{
		Device: domain.DeviceHeater, Reason: "已更换", Operator: "tester",
	})
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Mode != domain.BatchModeNormal {
		t.Errorf("恢复后应退出保温维持：%s", recovered.Mode)
	}
	// 非保温模式重复恢复应失败
	if _, err := svc.Ferment.RecoverDevice(ctx, b.ID, DeviceFaultInput{
		Device: domain.DeviceHeater, Reason: "x", Operator: "tester",
	}); err == nil {
		t.Error("非保温模式恢复应失败")
	}
	// 故障告警应存在
	alerts, _ := svc.Store.ListAlerts(ctx, store.AlertFilter{BatchID: b.ID})
	if len(alerts) == 0 {
		t.Error("设备故障应生成告警")
	}
}

func hasLinkage(linkages []*domain.Linkage, device domain.DeviceType, action domain.DeviceAction) bool {
	for _, l := range linkages {
		if l.Device == device && l.Action == action {
			return true
		}
	}
	return false
}
