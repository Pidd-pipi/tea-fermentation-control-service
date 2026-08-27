package service

import (
	"context"
	"testing"

	"example.com/tea-fermentation-control-service/domain"
)

func TestCreateBatchRoomUniqueness(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()

	b1 := createTestBatch(t, svc, "R-A")
	// 同一房间再投料应冲突
	_, err := svc.Batches.CreateBatch(ctx, CreateBatchInput{
		BatchNo: "B2", RoomID: "R-A", TeaGrade: "一级",
		InputAmount: 50, TargetCurveID: curveID(t, svc),
	})
	if err == nil {
		t.Fatal("同一发酵间存在进行中批次时投料应冲突")
	}
	appErr, ok := err.(*domain.AppError)
	if !ok || appErr.Code != domain.ErrCodeConflict {
		t.Errorf("应返回 CONFLICT 错误，得到 %v", err)
	}

	// 完成上一批次后可再投料
	if _, err := svc.Batches.CompleteBatch(ctx, b1.ID, "tester", ""); err != nil {
		t.Fatalf("完成批次失败：%v", err)
	}
	b2, err := svc.Batches.CreateBatch(ctx, CreateBatchInput{
		BatchNo: "B2", RoomID: "R-A", TeaGrade: "一级",
		InputAmount: 50, TargetCurveID: curveID(t, svc),
	})
	if err != nil {
		t.Fatalf("上一批次完成后应可投料：%v", err)
	}
	if b2.Status != domain.BatchStatusInput {
		t.Errorf("新批次初始状态应为 input：%s", b2.Status)
	}
}

func TestCreateBatchValidation(t *testing.T) {
	svc := newTestServices(t)
	_, err := svc.Batches.CreateBatch(context.Background(), CreateBatchInput{
		BatchNo: "B1", RoomID: "R1", TeaGrade: "",
		InputAmount: 100, TargetCurveID: curveID(t, svc),
	})
	if err == nil {
		t.Error("缺茶叶等级应校验失败")
	}
	_, err = svc.Batches.CreateBatch(context.Background(), CreateBatchInput{
		BatchNo: "B1", RoomID: "R1", TeaGrade: "特级",
		InputAmount: 0, TargetCurveID: curveID(t, svc),
	})
	if err == nil {
		t.Error("投料量为 0 应校验失败")
	}
}

func TestStartCompleteDisposeFlow(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-B")
	if b.Status != domain.BatchStatusFermenting {
		t.Fatalf("开始后应为 fermenting：%s", b.Status)
	}
	// input 状态下直接完成应失败
	b2 := mustCreateBatch(t, svc, "R-C")
	if _, err := svc.Batches.CompleteBatch(ctx, b2.ID, "tester", ""); err == nil {
		t.Error("input 状态完成应失败")
	}
	// 正常完成
	done, err := svc.Batches.CompleteBatch(ctx, b.ID, "tester", "达标")
	if err != nil {
		t.Fatalf("完成失败：%v", err)
	}
	if done.Status != domain.BatchStatusCompleted || done.CompletedAt == nil {
		t.Errorf("完成状态错误：%+v", done)
	}
	// 终态再完成应失败
	if _, err := svc.Batches.CompleteBatch(ctx, b.ID, "tester", ""); err == nil {
		t.Error("终态完成应失败")
	}
}

func TestDisposeRequiresReason(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-D")
	if _, err := svc.Batches.DisposeBatch(ctx, b.ID, "tester", ""); err == nil {
		t.Error("报废缺少原因应失败")
	}
	d, err := svc.Batches.DisposeBatch(ctx, b.ID, "tester", "品质异常")
	if err != nil {
		t.Fatalf("报废失败：%v", err)
	}
	if d.Status != domain.BatchStatusDisposed {
		t.Errorf("报废后状态错误：%s", d.Status)
	}
}

func TestGetBatchDetail(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-E")
	detail, err := svc.Batches.GetBatchDetail(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Curve == nil || detail.Batch == nil {
		t.Error("详情应包含批次与曲线")
	}
	if detail.Progress.Progress < 0 {
		t.Error("进度不应为负")
	}
}

func mustCreateBatch(t *testing.T, svc *Services, room string) *domain.FermentBatch {
	t.Helper()
	b, err := svc.Batches.CreateBatch(context.Background(), CreateBatchInput{
		BatchNo: "M-" + room, RoomID: room, TeaGrade: "特级",
		InputAmount: 100, TargetCurveID: curveID(t, svc),
	})
	if err != nil {
		t.Fatalf("创建批次失败：%v", err)
	}
	return b
}
