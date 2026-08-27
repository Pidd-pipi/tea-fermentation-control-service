package service

import (
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

func TestEffectivePoints(t *testing.T) {
	// 30 * 88 * 1 * 1 * 5 / 100 = 132
	got := EffectivePoints(30, 88, 1, 1, 5, 100)
	if got != 132 {
		t.Errorf("有效积分应为 132，得到 %.1f", got)
	}
	// 权重参与：温度权重 2，湿度权重 0.5 => 30*88*2*0.5*5/100 = 132
	got = EffectivePoints(30, 88, 2, 0.5, 5, 100)
	if got != 132 {
		t.Errorf("加权积分错误：%.1f", got)
	}
	// 非法缩放回退 100
	got = EffectivePoints(30, 88, 1, 1, 5, 0)
	if got != 132 {
		t.Errorf("scale=0 回退错误：%.1f", got)
	}
	// 负间隔按 0 处理
	got = EffectivePoints(30, 88, 1, 1, -3, 100)
	if got != 0 {
		t.Errorf("负间隔应为 0：%.1f", got)
	}
}

func TestComputeProgress(t *testing.T) {
	if p := ComputeProgress(800, 1000); p != 80 {
		t.Errorf("进度应为 80：%.1f", p)
	}
	if p := ComputeProgress(1200, 1000); p != 100 {
		t.Errorf("进度应封顶：%.1f", p)
	}
	if p := ComputeProgress(100, 0); p != 0 {
		t.Errorf("目标为 0 进度应为 0：%.1f", p)
	}
	if p := ComputeProgress(-5, 100); p != 0 {
		t.Errorf("负积分进度应为 0：%.1f", p)
	}
}

func TestPredictProgress(t *testing.T) {
	curve := &domain.Curve{
		TargetTempMin: 28, TargetTempMax: 32,
		TargetHumidityMin: 85, TargetHumidityMax: 95,
		TargetDurationMin: 180, TargetDurationMax: 300,
		TempWeight: 1.0, HumidityWeight: 1.0,
	}
	curve.TargetPoints = 6480
	now := time.Now()
	started := now.Add(-2 * time.Hour)

	b := &domain.FermentBatch{
		TargetPoints: 6480, AccumulatedPoints: 3240,
		Progress: 50, StartedAt: &started,
	}
	last := &domain.EnvReading{Temperature: 30, Humidity: 90}
	pred := PredictProgress(b, curve, last, 100, 80, now)

	if pred.Progress != 50 {
		t.Errorf("进度应为 50：%.1f", pred.Progress)
	}
	if pred.EstimatedRemainingMin == nil {
		t.Fatal("应有剩余时间预测")
	}
	// 当前速率 = 30*90*1*1*60/100 = 1620/h；剩余 = 3240/1620*60 = 120 分钟
	if *pred.EstimatedRemainingMin < 119 || *pred.EstimatedRemainingMin > 121 {
		t.Errorf("剩余时间应在 120 附近：%.1f", *pred.EstimatedRemainingMin)
	}
	if pred.PredictedFinishTime == nil {
		t.Error("应有预计完成时间")
	}
	if pred.ExpectedRatePerHour != 1620 {
		t.Errorf("预期速率应为 1620：%.1f", pred.ExpectedRatePerHour)
	}
	if pred.TargetDurationMidMin != 240 {
		t.Errorf("目标时长中点应为 240：%d", pred.TargetDurationMidMin)
	}
}
