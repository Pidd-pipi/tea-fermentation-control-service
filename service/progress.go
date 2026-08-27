package service

import (
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// EffectivePoints 计算一次采集间隔贡献的有效温湿度积分。
// 公式：points = temp * humidity * tempWeight * humidityWeight * intervalMinutes / scale。
// 「温度×湿度加权累计」：温度与湿度各自按权重参与乘积，再按间隔分钟累计。
func EffectivePoints(temp, humidity, tempWeight, humidityWeight, intervalMinutes, scale float64) float64 {
	if intervalMinutes < 0 {
		intervalMinutes = 0
	}
	if scale <= 0 {
		scale = 100
	}
	if tempWeight <= 0 {
		tempWeight = 1
	}
	if humidityWeight <= 0 {
		humidityWeight = 1
	}
	return temp * humidity * tempWeight * humidityWeight * intervalMinutes / scale
}

// ComputeProgress 依据累计积分与目标积分计算进度百分比（0~100）。
func ComputeProgress(accumulated, target float64) float64 {
	if target <= 0 {
		return 0
	}
	p := accumulated / target * 100
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

// ProgressPrediction 发酵进度预测结果。
type ProgressPrediction struct {
	AccumulatedPoints     float64  `json:"accumulatedPoints"`
	TargetPoints          float64  `json:"targetPoints"`
	Progress              float64  `json:"progress"`
	SamplingSuggested     bool     `json:"samplingSuggested"`
	CurrentRatePerHour    float64  `json:"currentRatePerHour"` // 当前每小时积分速率
	ExpectedRatePerHour   float64  `json:"expectedRatePerHour"`
	EstimatedRemainingMin *float64 `json:"estimatedRemainingMin"`
	PredictedFinishTime   *string  `json:"predictedFinishTime"`
	RemainingPercent      float64  `json:"remainingPercent"`
	ElapsedMinutes        float64  `json:"elapsedMinutes"`
	TargetDurationMidMin  int      `json:"targetDurationMidMin"`
	ProgressBarPercent    float64  `json:"progressBarPercent"`
	SamplingThreshold     float64  `json:"samplingThreshold"`
}

// PredictProgress 计算批次进度并预测剩余发酵时间。
// 基于「当前速率 = 最近一条读数折算的每小时积分」与
// 「预期速率 = 目标温湿度中点折算的每小时积分」双口径预测。
func PredictProgress(b *domain.FermentBatch, curve *domain.Curve, last *domain.EnvReading, scale, samplingThreshold float64, now time.Time) ProgressPrediction {
	pred := ProgressPrediction{
		AccumulatedPoints:    b.AccumulatedPoints,
		TargetPoints:         b.TargetPoints,
		Progress:             b.Progress,
		SamplingSuggested:    b.SamplingSuggested,
		SamplingThreshold:    samplingThreshold,
		RemainingPercent:     100 - b.Progress,
		ElapsedMinutes:       b.DurationMinutes(now),
		TargetDurationMidMin: curve.DurationMid(),
	}

	// 预期速率：目标区间中点温湿度折算的每小时积分。
	midTemp, midHum := curve.TempMid(), curve.HumidityMid()
	pred.ExpectedRatePerHour = EffectivePoints(midTemp, midHum, curve.TempWeight, curve.HumidityWeight, 60, scale)

	// 当前速率：最近一条读数的瞬时速率。
	if last != nil {
		pred.CurrentRatePerHour = EffectivePoints(
			last.Temperature, last.Humidity,
			curve.TempWeight, curve.HumidityWeight, 60, scale,
		)
	} else {
		pred.CurrentRatePerHour = pred.ExpectedRatePerHour
	}

	remaining := b.TargetPoints - b.AccumulatedPoints
	if remaining > 0 && pred.CurrentRatePerHour > 0 {
		remainMin := remaining / pred.CurrentRatePerHour * 60
		pred.EstimatedRemainingMin = &remainMin
		finish := now.Add(time.Duration(remainMin) * time.Minute)
		ts := finish.Format(time.RFC3339)
		pred.PredictedFinishTime = &ts
	}

	pred.ProgressBarPercent = b.Progress
	return pred
}
