// Package domain 定义茶叶发酵工艺曲线控制服务的领域模型、
// 共享枚举与业务规则。前端 web/enums.js 中的常量与本文件保持一致，
// 具体对应关系见 README「枚举/常量对照表」。
package domain

import "fmt"

// BatchStatus 发酵批次状态机状态。
// 迁移关系：input → fermenting → sampling → completed / disposed，
// 详见 batch.go 中的 transitionTable。
type BatchStatus string

const (
	// BatchStatusInput 已投料，尚未开始发酵。
	BatchStatusInput BatchStatus = "input"
	// BatchStatusFermenting 发酵中，持续采集温湿度并累计有效积分。
	BatchStatusFermenting BatchStatus = "fermenting"
	// BatchStatusSampling 取样中，已进入取样判定阶段。
	BatchStatusSampling BatchStatus = "sampling"
	// BatchStatusCompleted 已完成。
	BatchStatusCompleted BatchStatus = "completed"
	// BatchStatusDisposed 已报废（判定过度或主动报废）。
	BatchStatusDisposed BatchStatus = "disposed"
)

// AllBatchStatuses 返回全部合法批次状态。
func AllBatchStatuses() []BatchStatus {
	return []BatchStatus{
		BatchStatusInput,
		BatchStatusFermenting,
		BatchStatusSampling,
		BatchStatusCompleted,
		BatchStatusDisposed,
	}
}

// ValidBatchStatus 判断字符串是否为合法批次状态。
func ValidBatchStatus(s string) bool {
	for _, st := range AllBatchStatuses() {
		if string(st) == s {
			return true
		}
	}
	return false
}

// ActiveStatuses 返回「进行中」的状态集合，用于发酵间唯一性校验。
func ActiveStatuses() []BatchStatus {
	return []BatchStatus{BatchStatusInput, BatchStatusFermenting, BatchStatusSampling}
}

// IsActive 判断批次是否处于进行中（占用发酵间）。
func (s BatchStatus) IsActive() bool {
	for _, st := range ActiveStatuses() {
		if s == st {
			return true
		}
	}
	return false
}

// Verdict 取样判定结论。
type Verdict string

const (
	// VerdictInsufficient 发酵不足。
	VerdictInsufficient Verdict = "insufficient"
	// VerdictProper 发酵适中。
	VerdictProper Verdict = "proper"
	// VerdictOverFermented 发酵过度（只能报废）。
	VerdictOverFermented Verdict = "over_fermented"
)

// AllVerdicts 返回全部判定结论。
func AllVerdicts() []Verdict {
	return []Verdict{VerdictInsufficient, VerdictProper, VerdictOverFermented}
}

// ValidVerdict 判断是否为合法判定结论。
func ValidVerdict(s string) bool {
	for _, v := range AllVerdicts() {
		if string(v) == s {
			return true
		}
	}
	return false
}

// DeriveVerdict 依据发酵度(1~5)推导判定结论：
// 1~2 不足；3 适中；4~5 过度。
func DeriveVerdict(degree int) Verdict {
	switch {
	case degree <= 2:
		return VerdictInsufficient
	case degree == 3:
		return VerdictProper
	default:
		return VerdictOverFermented
	}
}

// DeviationType 偏离告警类型。
type DeviationType string

const (
	// DeviationTemperature 温度偏离。
	DeviationTemperature DeviationType = "temperature"
	// DeviationHumidity 湿度偏离。
	DeviationHumidity DeviationType = "humidity"
)

// ValidDeviationType 判断是否为合法偏离类型。
func ValidDeviationType(s string) bool {
	return s == string(DeviationTemperature) || s == string(DeviationHumidity)
}

// DeviceType 设备类型。
type DeviceType string

const (
	// DeviceHeater 加热设备。
	DeviceHeater DeviceType = "heater"
	// DeviceHumidifier 加湿设备。
	DeviceHumidifier DeviceType = "humidifier"
	// DeviceVentilator 通风设备。
	DeviceVentilator DeviceType = "ventilator"
)

// ValidDeviceType 判断是否为合法设备类型。
func ValidDeviceType(s string) bool {
	switch s {
	case string(DeviceHeater), string(DeviceHumidifier), string(DeviceVentilator):
		return true
	default:
		return false
	}
}

// DeviceAction 设备动作。
type DeviceAction string

const (
	// DeviceActionOn 开启。
	DeviceActionOn DeviceAction = "on"
	// DeviceActionOff 关闭。
	DeviceActionOff DeviceAction = "off"
	// DeviceActionFault 故障。
	DeviceActionFault DeviceAction = "fault"
	// DeviceActionRecover 恢复。
	DeviceActionRecover DeviceAction = "recover"
)

// ValidDeviceAction 判断是否为合法设备动作。
func ValidDeviceAction(s string) bool {
	switch s {
	case string(DeviceActionOn), string(DeviceActionOff), string(DeviceActionFault), string(DeviceActionRecover):
		return true
	default:
		return false
	}
}

// AlertStatus 告警状态。
type AlertStatus string

const (
	// AlertStatusOpen 待处置。
	AlertStatusOpen AlertStatus = "open"
	// AlertStatusResolved 已处置。
	AlertStatusResolved AlertStatus = "resolved"
)

// ValidAlertStatus 判断是否为合法告警状态。
func ValidAlertStatus(s string) bool {
	return s == string(AlertStatusOpen) || s == string(AlertStatusResolved)
}

// BatchMode 批次运行模式。
type BatchMode string

const (
	// BatchModeNormal 正常发酵模式。
	BatchModeNormal BatchMode = "normal"
	// BatchModeKeepWarm 保温维持模式（设备故障时进入）。
	BatchModeKeepWarm BatchMode = "keep_warm"
)

// ValidBatchMode 判断是否为合法运行模式。
func ValidBatchMode(s string) bool {
	return s == string(BatchModeNormal) || s == string(BatchModeKeepWarm)
}

// String 实现 fmt.Stringer。
func (s BatchStatus) String() string { return string(s) }

// HumanName 返回批次状态的中文展示名，供前端渲染使用。
func (s BatchStatus) HumanName() string {
	switch s {
	case BatchStatusInput:
		return "已投料"
	case BatchStatusFermenting:
		return "发酵中"
	case BatchStatusSampling:
		return "取样中"
	case BatchStatusCompleted:
		return "已完成"
	case BatchStatusDisposed:
		return "已报废"
	default:
		return string(s)
	}
}

// String 实现 fmt.Stringer。
func (v Verdict) String() string { return string(v) }

// HumanName 返回判定结论中文名。
func (v Verdict) HumanName() string {
	switch v {
	case VerdictInsufficient:
		return "发酵不足"
	case VerdictProper:
		return "发酵适中"
	case VerdictOverFermented:
		return "发酵过度"
	default:
		return string(v)
	}
}

// String 实现 fmt.Stringer。
func (t DeviationType) String() string { return string(t) }

// HumanName 返回偏离类型中文名。
func (t DeviationType) HumanName() string {
	if t == DeviationTemperature {
		return "温度"
	}
	return "湿度"
}

// String 实现 fmt.Stringer。
func (d DeviceType) String() string { return string(d) }

// String 实现 fmt.Stringer。
func (a DeviceAction) String() string { return string(a) }

// HumanName 返回设备类型中文名。
func (d DeviceType) HumanName() string {
	switch d {
	case DeviceHeater:
		return "加热器"
	case DeviceHumidifier:
		return "加湿器"
	case DeviceVentilator:
		return "通风机"
	default:
		return string(d)
	}
}

// ParseBatchStatus 解析字符串为批次状态，非法值返回错误。
func ParseBatchStatus(s string) (BatchStatus, error) {
	if !ValidBatchStatus(s) {
		return "", fmt.Errorf("invalid batch status %q", s)
	}
	return BatchStatus(s), nil
}
