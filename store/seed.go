package store

import (
	"context"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// defaultCurveSpecs 默认工艺曲线定义：首次启动且曲线库为空时写入，
// 保证页面开箱可用。
var defaultCurveSpecs = []struct {
	name        string
	teaType     string
	tempMin     float64
	tempMax     float64
	humidityMin float64
	humidityMax float64
	durMin      int
	durMax      int
	tempWeight  float64
	humWeight   float64
	desc        string
}{
	{
		name: "红茶全发酵标准曲线", teaType: "红茶",
		tempMin: 28, tempMax: 32, humidityMin: 85, humidityMax: 95,
		durMin: 180, durMax: 300, tempWeight: 1.0, humWeight: 1.0,
		desc: "红茶标准全发酵：温度 28~32℃，湿度 85~95%RH，时长 3~5 小时。",
	},
	{
		name: "乌龙茶半发酵曲线", teaType: "乌龙茶",
		tempMin: 25, tempMax: 28, humidityMin: 80, humidityMax: 90,
		durMin: 120, durMax: 240, tempWeight: 1.2, humWeight: 0.8,
		desc: "乌龙茶半发酵：温度 25~28℃，湿度 80~90%RH，时长 2~4 小时。",
	},
	{
		name: "白茶轻发酵曲线", teaType: "白茶",
		tempMin: 22, tempMax: 25, humidityMin: 75, humidityMax: 85,
		durMin: 90, durMax: 180, tempWeight: 0.9, humWeight: 1.1,
		desc: "白茶轻发酵：温度 22~25℃，湿度 75~85%RH，时长 1.5~3 小时。",
	},
}

// SeedDefaultCurves 若曲线库为空则写入默认工艺曲线。
// 返回本次实际写入的曲线数量。
func (s *MemoryStore) SeedDefaultCurves(ctx context.Context, scale float64) (int, error) {
	count, err := s.CountCurves(ctx)
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, nil
	}
	now := time.Now().UTC()
	for _, spec := range defaultCurveSpecs {
		c := &domain.Curve{
			ID:                s.NewID(),
			Name:              spec.name,
			TeaType:           spec.teaType,
			TargetTempMin:     spec.tempMin,
			TargetTempMax:     spec.tempMax,
			TargetHumidityMin: spec.humidityMin,
			TargetHumidityMax: spec.humidityMax,
			TargetDurationMin: spec.durMin,
			TargetDurationMax: spec.durMax,
			TempWeight:        spec.tempWeight,
			HumidityWeight:    spec.humWeight,
			Description:       spec.desc,
			CreatedAt:         now,
			UpdatedAt:         now,
		}
		c.TargetPoints = c.ComputeTargetPoints(scale)
		if err := s.CreateCurve(ctx, c); err != nil {
			return 0, err
		}
	}
	return len(defaultCurveSpecs), nil
}
