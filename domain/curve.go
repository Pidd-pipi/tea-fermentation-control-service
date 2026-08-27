package domain

import (
	"fmt"
	"math"
	"time"
)

// Curve 工艺曲线：定义目标温度区间、目标湿度区间、
// 目标发酵时长与目标有效积分，供批次投料时绑定。
type Curve struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	TeaType           string    `json:"teaType"` // 适用茶类，如 红茶/乌龙茶
	TargetTempMin     float64   `json:"targetTempMin"`
	TargetTempMax     float64   `json:"targetTempMax"`
	TargetHumidityMin float64   `json:"targetHumidityMin"`
	TargetHumidityMax float64   `json:"targetHumidityMax"`
	TargetDurationMin int       `json:"targetDurationMin"` // 分钟
	TargetDurationMax int       `json:"targetDurationMax"` // 分钟
	TempWeight        float64   `json:"tempWeight"`        // 温度加权
	HumidityWeight    float64   `json:"humidityWeight"`    // 湿度加权
	TargetPoints      float64   `json:"targetPoints"`      // 目标有效积分
	Description       string    `json:"description"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// Validate 校验曲线字段合法性。
func (c *Curve) Validate() error {
	if c.Name == "" {
		return NewErrorf(ErrCodeValidation, "曲线名称 name 不能为空")
	}
	if c.TeaType == "" {
		return NewErrorf(ErrCodeValidation, "适用茶类 teaType 不能为空")
	}
	if !finite(c.TargetTempMin) || !finite(c.TargetTempMax) || !finite(c.TargetHumidityMin) ||
		!finite(c.TargetHumidityMax) || !finite(c.TempWeight) || !finite(c.HumidityWeight) {
		return NewErrorf(ErrCodeValidation, "曲线数值字段必须是有限数字，不能为 NaN/Inf")
	}
	if c.TargetTempMin < 0 || c.TargetTempMax > 60 {
		return NewErrorf(ErrCodeValidation, "目标温度区间必须在 0~60℃ 之间")
	}
	if c.TargetTempMin >= c.TargetTempMax {
		return NewErrorf(ErrCodeValidation, "目标温度下限必须小于上限")
	}
	if c.TargetHumidityMin < 0 || c.TargetHumidityMax > 100 {
		return NewErrorf(ErrCodeValidation, "目标湿度区间必须在 0~100%%RH 之间")
	}
	if c.TargetHumidityMin >= c.TargetHumidityMax {
		return NewErrorf(ErrCodeValidation, "目标湿度下限必须小于上限")
	}
	if c.TargetDurationMin <= 0 || c.TargetDurationMax <= 0 {
		return NewErrorf(ErrCodeValidation, "目标发酵时长必须大于 0")
	}
	if c.TargetDurationMin > c.TargetDurationMax {
		return NewErrorf(ErrCodeValidation, "目标发酵时长下限必须小于等于上限")
	}
	if c.TempWeight <= 0 || c.HumidityWeight <= 0 {
		return NewErrorf(ErrCodeValidation, "温度/湿度权重必须大于 0")
	}
	return nil
}

// TempMid 返回目标温度区间中点。
func (c *Curve) TempMid() float64 {
	return (c.TargetTempMin + c.TargetTempMax) / 2
}

// HumidityMid 返回目标湿度区间中点。
func (c *Curve) HumidityMid() float64 {
	return (c.TargetHumidityMin + c.TargetHumidityMax) / 2
}

// DurationMid 返回目标发酵时长中点（分钟）。
func (c *Curve) DurationMid() int {
	return (c.TargetDurationMin + c.TargetDurationMax) / 2
}

// ComputeTargetPoints 依据目标温湿度中点与目标时长计算目标有效积分。
// 公式：target = tempMid * humidityMid * tempWeight * humidityWeight * durationMid / scale。
func (c *Curve) ComputeTargetPoints(scale float64) float64 {
	if scale <= 0 {
		scale = 100
	}
	return c.TempMid() * c.HumidityMid() * c.TempWeight * c.HumidityWeight *
		float64(c.DurationMid()) / scale
}

// TempDeviated 判断实时温度是否偏离目标区间超过阈值 thresholdC。
// 规则：低于 (min - thresholdC) 或高于 (max + thresholdC) 视为偏离。
func (c *Curve) TempDeviated(temp, thresholdC float64) bool {
	return temp < c.TargetTempMin-thresholdC || temp > c.TargetTempMax+thresholdC
}

// HumidityDeviated 判断实时湿度是否偏离目标区间超过阈值 thresholdRH。
func (c *Curve) HumidityDeviated(humidity, thresholdRH float64) bool {
	return humidity < c.TargetHumidityMin-thresholdRH || humidity > c.TargetHumidityMax+thresholdRH
}

// InTargetRange 判断温湿度是否都在目标区间内（不含阈值外扩）。
func (c *Curve) InTargetRange(temp, humidity float64) bool {
	return temp >= c.TargetTempMin && temp <= c.TargetTempMax &&
		humidity >= c.TargetHumidityMin && humidity <= c.TargetHumidityMax
}

// String 返回曲线简要信息。
func (c *Curve) String() string {
	return fmt.Sprintf("Curve{id=%s name=%s temp=[%.0f,%.0f] humidity=[%.0f,%.0f] duration=[%d,%d]min}",
		c.ID, c.Name, c.TargetTempMin, c.TargetTempMax,
		c.TargetHumidityMin, c.TargetHumidityMax, c.TargetDurationMin, c.TargetDurationMax)
}

// finite 判断浮点数是否为有限数字（非 NaN、非 Inf）。
func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
