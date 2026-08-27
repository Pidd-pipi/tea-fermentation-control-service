package domain

import (
	"testing"
	"time"
)

func TestBatchStateMachineTransitions(t *testing.T) {
	now := time.Now()

	cases := []struct {
		from BatchStatus
		to   BatchStatus
		ok   bool
	}{
		{BatchStatusInput, BatchStatusFermenting, true},
		{BatchStatusInput, BatchStatusDisposed, true},
		{BatchStatusInput, BatchStatusCompleted, false},
		{BatchStatusInput, BatchStatusSampling, false},
		{BatchStatusFermenting, BatchStatusSampling, true},
		{BatchStatusFermenting, BatchStatusCompleted, true},
		{BatchStatusFermenting, BatchStatusDisposed, true},
		{BatchStatusFermenting, BatchStatusInput, false},
		{BatchStatusSampling, BatchStatusFermenting, true},
		{BatchStatusSampling, BatchStatusCompleted, true},
		{BatchStatusSampling, BatchStatusDisposed, true},
		{BatchStatusSampling, BatchStatusInput, false},
		{BatchStatusCompleted, BatchStatusFermenting, false},
		{BatchStatusCompleted, BatchStatusDisposed, false},
		{BatchStatusDisposed, BatchStatusCompleted, false},
	}

	for _, c := range cases {
		if got := CanTransit(c.from, c.to); got != c.ok {
			t.Errorf("CanTransit(%s, %s) = %v, want %v", c.from, c.to, got, c.ok)
		}
	}

	b := &FermentBatch{Status: BatchStatusInput}
	if err := b.Transition(BatchStatusFermenting, now); err != nil {
		t.Fatalf("input->fermenting 应成功：%v", err)
	}
	if b.StartedAt == nil {
		t.Error("开始发酵后应记录 StartedAt")
	}
	if err := b.Transition(BatchStatusInput, now); err == nil {
		t.Error("非法迁移应报错")
	}
}

func TestBatchTransitionTimestamps(t *testing.T) {
	now := time.Now()
	started := now.Add(-time.Hour)
	b := &FermentBatch{Status: BatchStatusFermenting, StartedAt: &started}
	if err := b.Transition(BatchStatusSampling, now); err != nil {
		t.Fatal(err)
	}
	if b.SamplingAt == nil {
		t.Error("进入取样应记录 SamplingAt")
	}
	// 判定不足回发酵：清空 SamplingAt
	if err := b.Transition(BatchStatusFermenting, now); err != nil {
		t.Fatal(err)
	}
	if b.SamplingAt != nil {
		t.Error("判定不足回发酵后应清空 SamplingAt")
	}
	if b.StartedAt == nil {
		t.Error("回发酵不应清空 StartedAt")
	}
}

func TestBatchIsActive(t *testing.T) {
	for _, s := range []BatchStatus{BatchStatusInput, BatchStatusFermenting, BatchStatusSampling} {
		if !(&FermentBatch{Status: s}).IsActive() {
			t.Errorf("%s 应为进行中", s)
		}
	}
	for _, s := range []BatchStatus{BatchStatusCompleted, BatchStatusDisposed} {
		if (&FermentBatch{Status: s}).IsActive() {
			t.Errorf("%s 不应为进行中", s)
		}
	}
}

func TestBatchProgress(t *testing.T) {
	b := &FermentBatch{TargetPoints: 1000, AccumulatedPoints: 800}
	b.UpdateProgress(b.TargetPoints)
	if b.Progress != 80 {
		t.Errorf("进度应为 80，得到 %.1f", b.Progress)
	}
	if !b.SuggestSamplingAt(80) {
		t.Error("进度 80 应提示取样")
	}
	b.AccumulatedPoints = 1200
	b.UpdateProgress(b.TargetPoints)
	if b.Progress != 100 {
		t.Errorf("进度应封顶 100，得到 %.1f", b.Progress)
	}
	b.TargetPoints = 0
	b.UpdateProgress(b.TargetPoints)
	if b.Progress != 0 {
		t.Errorf("目标积分为 0 时进度应为 0")
	}
}

func TestBatchValidation(t *testing.T) {
	b := &FermentBatch{}
	if err := b.ValidateInput(); err == nil {
		t.Error("空批次应校验失败")
	}
	b = &FermentBatch{
		BatchNo: "B1", RoomID: "R1", TeaGrade: "特级",
		InputAmount: 100, TargetCurveID: "c1",
	}
	if err := b.ValidateInput(); err != nil {
		t.Errorf("合法批次应通过校验：%v", err)
	}
	b.InputAmount = -5
	if err := b.ValidateInput(); err == nil {
		t.Error("负投料量应校验失败")
	}
}

func TestKeepWarmMode(t *testing.T) {
	b := &FermentBatch{}
	b.EnterKeepWarm("加热器故障")
	if b.Mode != BatchModeKeepWarm || b.KeepWarmReason != "加热器故障" {
		t.Errorf("保温维持模式设置失败：%+v", b)
	}
	b.ExitKeepWarm()
	if b.Mode != BatchModeNormal || b.KeepWarmReason != "" {
		t.Errorf("退出保温维持失败：%+v", b)
	}
}
