package service

import (
	"context"
	"fmt"
	"testing"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// TestDeleteMissingCurveReturnsError 删除不存在的曲线必须返回错误，不得静默成功。
func TestDeleteMissingCurveReturnsError(t *testing.T) {
	svc := newTestServices(t)
	if err := svc.Curves.DeleteCurve(context.Background(), "no-such-curve-006", "tester"); err == nil {
		t.Fatal("删除不存在的曲线应返回错误")
	}
}

// failingAuditStore 让审计写入必然失败的仓储包装。
type failingAuditStore struct {
	store.Store
}

func (f failingAuditStore) CreateAuditLog(_ context.Context, _ *domain.AuditLog) error {
	return fmt.Errorf("审计存储不可用")
}

// TestCurveAuditFailureNotSilent 审计写失败时创建/更新曲线不得静默吞掉错误。
func TestCurveAuditFailureNotSilent(t *testing.T) {
	st := store.NewMemoryStore("", false)
	cfg := config.Default()
	cfg.DataFile = ""
	cfg.PersistOnWrite = false
	svc := NewServices(failingAuditStore{Store: st}, cfg)
	ctx := context.Background()

	in := SaveCurveInput{
		Name: "审计失败曲线", TeaType: "红茶",
		TargetTempMin: 28, TargetTempMax: 32,
		TargetHumidityMin: 85, TargetHumidityMax: 95,
		TargetDurationMin: 180, TargetDurationMax: 300,
		TempWeight: 1.0, HumidityWeight: 1.0,
	}
	if _, err := svc.Curves.CreateCurve(ctx, in, "tester"); err == nil {
		t.Fatal("审计写失败时创建曲线不应静默成功")
	}
	// 先创建一条正常曲线，再验证更新路径。
	okStore := store.NewMemoryStore("", false)
	okSvc := NewServices(okStore, cfg)
	c, err := okSvc.Curves.CreateCurve(ctx, in, "tester")
	if err != nil {
		t.Fatal(err)
	}
	in.Name = "审计失败曲线-改"
	failSvc := NewServices(failingAuditStore{Store: okStore}, cfg)
	if _, err := failSvc.Curves.UpdateCurve(ctx, c.ID, in, "tester"); err == nil {
		t.Fatal("审计写失败时更新曲线不应静默成功")
	}
}
