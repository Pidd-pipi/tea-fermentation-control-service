package domain

import (
	"math"
	"time"
)

// EnvReading 环境采集记录：发酵间的温湿度快照。
// 每条记录携带是否偏离目标曲线、贡献的有效积分等信息。
type EnvReading struct {
	ID                string    `json:"id"`
	BatchID           string    `json:"batchId"`
	RoomID            string    `json:"roomId"`
	Temperature       float64   `json:"temperature"`
	Humidity          float64   `json:"humidity"`
	Timestamp         time.Time `json:"timestamp"`
	TempDeviation     bool      `json:"tempDeviation"`     // 是否温度偏离
	HumidityDeviation bool      `json:"humidityDeviation"` // 是否湿度偏离
	Deviated          bool      `json:"deviated"`          // 是否任一偏离
	PointsAdded       float64   `json:"pointsAdded"`       // 本记录贡献的有效积分
	IntervalMinutes   float64   `json:"intervalMinutes"`   // 与上一条记录的时间间隔（分钟）
	InKeepWarmMode    bool      `json:"inKeepWarmMode"`    // 采集时批次是否处于保温维持
}

// Validate 校验环境采集参数：
// 温度 0~60℃，湿度 0~100%RH，时间戳不可为零。
func (r *EnvReading) Validate() error {
	if math.IsNaN(r.Temperature) || math.IsInf(r.Temperature, 0) {
		return NewErrorf(ErrCodeValidation, "温度 temperature 必须是有限数字，不能为 NaN/Inf")
	}
	if math.IsNaN(r.Humidity) || math.IsInf(r.Humidity, 0) {
		return NewErrorf(ErrCodeValidation, "湿度 humidity 必须是有限数字，不能为 NaN/Inf")
	}
	if r.Temperature < 0 || r.Temperature > 60 {
		return NewErrorf(ErrCodeValidation, "温度 temperature 必须在 0~60℃ 之间，收到 %.1f", r.Temperature)
	}
	if r.Humidity < 0 || r.Humidity > 100 {
		return NewErrorf(ErrCodeValidation, "湿度 humidity 必须在 0~100%%RH 之间，收到 %.1f", r.Humidity)
	}
	if r.Timestamp.IsZero() {
		return NewErrorf(ErrCodeValidation, "采集时间戳 timestamp 不能为空")
	}
	if r.BatchID == "" {
		return NewErrorf(ErrCodeValidation, "批次 id 不能为空")
	}
	return nil
}

// DeviationTypes 返回本记录命中的偏离类型列表。
func (r *EnvReading) DeviationTypes() []DeviationType {
	var types []DeviationType
	if r.TempDeviation {
		types = append(types, DeviationTemperature)
	}
	if r.HumidityDeviation {
		types = append(types, DeviationHumidity)
	}
	return types
}

// MarkDeviation 依据曲线与阈值标记偏离标志。
func (r *EnvReading) MarkDeviation(curve *Curve, tempThresholdC, humidityThresholdRH float64) {
	r.TempDeviation = curve.TempDeviated(r.Temperature, tempThresholdC)
	r.HumidityDeviation = curve.HumidityDeviated(r.Humidity, humidityThresholdRH)
	r.Deviated = r.TempDeviation || r.HumidityDeviation
}
