package domain

import (
	"time"
)

// DeviationAlert 偏离告警：温度或湿度持续偏离目标曲线时生成。
// 同批次同类型 15 分钟内不重复告警（去重窗口）。
type DeviationAlert struct {
	ID          string        `json:"id"`
	BatchID     string        `json:"batchId"`
	RoomID      string        `json:"roomId"`
	Type        DeviationType `json:"type"`
	Message     string        `json:"message"`
	Status      AlertStatus   `json:"status"`
	TriggeredAt time.Time     `json:"triggeredAt"`
	ResolvedAt  *time.Time    `json:"resolvedAt"`
	Resolution  string        `json:"resolution"`
}

// NewDeviationAlert 构造一条待处置告警。
func NewDeviationAlert(batchID, roomID string, typ DeviationType, message string, now time.Time) *DeviationAlert {
	return &DeviationAlert{
		ID:          "",
		BatchID:     batchID,
		RoomID:      roomID,
		Type:        typ,
		Message:     message,
		Status:      AlertStatusOpen,
		TriggeredAt: now.UTC(),
	}
}

// IsOpen 判断告警是否待处置。
func (a *DeviationAlert) IsOpen() bool { return a.Status == AlertStatusOpen }

// Resolve 处置告警并记录处置说明。
func (a *DeviationAlert) Resolve(resolution string, now time.Time) error {
	if a.Status != AlertStatusOpen {
		return NewErrorf(ErrCodeInvalidState, "告警 %s 已处置，不能重复处置", a.ID)
	}
	if resolution == "" {
		return NewErrorf(ErrCodeValidation, "处置说明 resolution 不能为空")
	}
	t := now.UTC()
	a.Status = AlertStatusResolved
	a.ResolvedAt = &t
	a.Resolution = resolution
	return nil
}

// TypeHuman 返回告警类型中文名。
func (a *DeviationAlert) TypeHuman() string { return a.Type.HumanName() }
