package service

import (
	"context"
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// newTestServices 构造测试用服务容器（纯内存，不落盘）。
func newTestServices(t *testing.T) *Services {
	t.Helper()
	cfg := config.Default()
	cfg.PersistOnWrite = false
	cfg.DataFile = ""
	st := store.NewMemoryStore("", false)
	svc := NewServices(st, cfg)
	// 写入一条测试曲线
	ctx := context.Background()
	curve, err := svc.Curves.CreateCurve(ctx, SaveCurveInput{
		Name:              "测试曲线",
		TeaType:           "红茶",
		TargetTempMin:     28,
		TargetTempMax:     32,
		TargetHumidityMin: 85,
		TargetHumidityMax: 95,
		TargetDurationMin: 180,
		TargetDurationMax: 300,
		TempWeight:        1.0,
		HumidityWeight:    1.0,
		Description:       "test",
	}, "tester")
	if err != nil {
		t.Fatalf("创建测试曲线失败：%v", err)
	}
	t.Cleanup(func() { _ = st.Close(ctx) })
	_ = curve
	return svc
}

// createTestBatch 创建并开始一个测试批次。
func createTestBatch(t *testing.T, svc *Services, roomID string) *domain.FermentBatch {
	t.Helper()
	ctx := context.Background()
	b, err := svc.Batches.CreateBatch(ctx, CreateBatchInput{
		BatchNo:       "T-" + roomID + "-" + time.Now().Format("150405"),
		RoomID:        roomID,
		TeaGrade:      "特级",
		InputAmount:   100,
		TargetCurveID: curveID(t, svc),
		Operator:      "tester",
	})
	if err != nil {
		t.Fatalf("创建批次失败：%v", err)
	}
	started, err := svc.Batches.StartBatch(ctx, b.ID, "tester")
	if err != nil {
		t.Fatalf("开始发酵失败：%v", err)
	}
	return started
}

// curveID 获取测试曲线 ID（通过查询）。
func curveID(t *testing.T, svc *Services) string {
	t.Helper()
	curves, err := svc.Curves.ListCurves(context.Background())
	if err != nil || len(curves) == 0 {
		t.Fatalf("无可用曲线：%v", err)
	}
	return curves[0].ID
}
