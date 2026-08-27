package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// TestAuditTimestampUsesInjectedClock 审计时间必须来自注入时钟，而非真实当前时间。
func TestAuditTimestampUsesInjectedClock(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	fixed := time.Date(2026, 8, 25, 10, 30, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return fixed })

	if _, err := svc.Batches.CreateBatch(ctx, CreateBatchInput{
		BatchNo: "AUD-1", RoomID: "R-AUD", TeaGrade: "特级",
		InputAmount: 100, TargetCurveID: curveID(t, svc), Operator: "tester",
	}); err != nil {
		t.Fatal(err)
	}
	logs, err := svc.Audits.List(ctx, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) == 0 {
		t.Fatal("应有审计日志")
	}
	found := false
	for _, l := range logs {
		if l.Action != domain.ActionBatchInput {
			continue
		}
		found = true
		if !l.CreatedAt.Equal(fixed) {
			t.Fatalf("审计时间应来自注入时钟 %s，得到 %s", fixed, l.CreatedAt)
		}
	}
	if !found {
		t.Fatal("应存在 batch.input 审计日志")
	}
}

// failAuditStore 让审计写入失败的仓储包装。
type failAuditStore struct {
	store.Store
}

func (f failAuditStore) CreateAuditLog(_ context.Context, _ *domain.AuditLog) error {
	return fmt.Errorf("audit store down")
}

// TestAuditWriteFailurePropagated 审计写失败必须向上传播，不得静默吞掉。
func TestAuditWriteFailurePropagated(t *testing.T) {
	st := store.NewMemoryStore("", false)
	cfg := config.Default()
	cfg.DataFile = ""
	cfg.PersistOnWrite = false
	svc := NewServices(failAuditStore{Store: st}, cfg)
	err := svc.Audits.Record(context.Background(), domain.ActionBatchInput, "batch", "b1",
		"tester", "投料", "", "service")
	if err == nil {
		t.Fatal("审计写失败应向上传播，不得静默吞掉")
	}
}
