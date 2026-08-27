package domain

import (
	"time"
)

// DeviceLog 设备日志：记录设备联动（加热/加湿/通风）与故障/恢复动作。
// 温度低于下限自动开启加热，湿度低于下限自动开启加湿，
// 设备故障时批次进入保温维持模式。
type DeviceLog struct {
	ID        string       `json:"id"`
	BatchID   string       `json:"batchId"`
	RoomID    string       `json:"roomId"`
	Device    DeviceType   `json:"device"`
	Action    DeviceAction `json:"action"`
	Reason    string       `json:"reason"`
	CreatedAt time.Time    `json:"createdAt"`
}

// Validate 校验设备日志字段。
func (d *DeviceLog) Validate() error {
	if d.BatchID == "" {
		return NewErrorf(ErrCodeValidation, "批次 id 不能为空")
	}
	if !ValidDeviceType(string(d.Device)) {
		return NewErrorf(ErrCodeValidation, "非法设备类型 %q", d.Device)
	}
	if !ValidDeviceAction(string(d.Action)) {
		return NewErrorf(ErrCodeValidation, "非法设备动作 %q", d.Action)
	}
	if d.CreatedAt.IsZero() {
		return NewErrorf(ErrCodeValidation, "设备日志时间不能为空")
	}
	return nil
}

// Linkage 描述一次自动联动决策。
type Linkage struct {
	Device DeviceType   `json:"device"`
	Action DeviceAction `json:"action"`
	Reason string       `json:"reason"`
}

// IsOn 判断联动是否为开启动作。
func (l *Linkage) IsOn() bool { return l.Action == DeviceActionOn }

// String 返回联动描述。
func (l *Linkage) String() string {
	return l.Device.String() + "." + l.Action.String() + "(" + l.Reason + ")"
}
