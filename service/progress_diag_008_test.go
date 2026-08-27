package service

import (
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

func predFixture() (*domain.FermentBatch, *domain.Curve, time.Time) {
	curve := &domain.Curve{
		TargetTempMin: 28, TargetTempMax: 32,
		TargetHumidityMin: 85, TargetHumidityMax: 95,
		TargetDurationMin: 180, TargetDurationMax: 300,
		TempWeight: 1.0, HumidityWeight: 1.0,
	}
	curve.TargetPoints = 6480
	now := time.Now().UTC().Truncate(time.Second)
	input := now.Add(-4 * time.Hour)
	started := now.Add(-2 * time.Hour)
	b := &domain.FermentBatch{
		TargetPoints: 6480, AccumulatedPoints: 3240,
		Progress: 50, InputTime: input, StartedAt: &started,
	}
	return b, curve, now
}

// TestProgressElapsedFromStartedAt 已发酵时长必须从开始发酵时间起算，而非投料时间。
func TestProgressElapsedFromStartedAt(t *testing.T) {
	b, curve, now := predFixture()
	last := &domain.EnvReading{Temperature: 30, Humidity: 90}
	pred := PredictProgress(b, curve, last, 100, 80, now)
	if pred.ElapsedMinutes < 119 || pred.ElapsedMinutes > 121 {
		t.Fatalf("已发酵时长应从开始发酵时间起算约 120 分钟，得到 %.1f", pred.ElapsedMinutes)
	}
}

// TestPredictedFinishFromNow 预计完成时间必须基于当前时刻推算，不能倒退到过去。
func TestPredictedFinishFromNow(t *testing.T) {
	b, curve, now := predFixture()
	last := &domain.EnvReading{Temperature: 30, Humidity: 90}
	pred := PredictProgress(b, curve, last, 100, 80, now)
	if pred.PredictedFinishTime == nil {
		t.Fatal("应有预计完成时间")
	}
	ft, err := time.Parse(time.RFC3339, *pred.PredictedFinishTime)
	if err != nil {
		t.Fatal(err)
	}
	if ft.Before(now) {
		t.Fatalf("预计完成时间不应早于当前时间：%s < %s", ft.Format(time.RFC3339), now.Format(time.RFC3339))
	}
	want := now.Add(2 * time.Hour)
	diff := ft.Sub(want)
	if diff < -5*time.Minute || diff > 5*time.Minute {
		t.Fatalf("预计完成时间应在 now+2h 附近，得到 %s（差 %s）", ft.Format(time.RFC3339), diff)
	}
}

// TestCurrentRateUsesLastReading 当前速率必须参考最近一次真实读数。
func TestCurrentRateUsesLastReading(t *testing.T) {
	b, curve, now := predFixture()
	// 最近读数 20℃/60%RH -> 当前速率 20*60*1*1*60/100 = 720/h（预期中点速率 1620/h）
	last := &domain.EnvReading{Temperature: 20, Humidity: 60}
	pred := PredictProgress(b, curve, last, 100, 80, now)
	if pred.CurrentRatePerHour < 700 || pred.CurrentRatePerHour > 740 {
		t.Fatalf("当前速率应参考最近读数约 720/h，得到 %.1f", pred.CurrentRatePerHour)
	}
}
