package domain

import (
	"fmt"
	"math"
	"time"
)

// FermentBatch 发酵批次聚合根。
// 状态机：input → fermenting → sampling → completed / disposed。
// 同一发酵间同一时间只允许一个进行中的批次。
type FermentBatch struct {
	ID                string      `json:"id"`
	BatchNo           string      `json:"batchNo"`
	RoomID            string      `json:"roomId"`
	TeaGrade          string      `json:"teaGrade"`
	InputAmount       float64     `json:"inputAmount"` // 投料量（kg）
	TargetCurveID     string      `json:"targetCurveId"`
	Status            BatchStatus `json:"status"`
	Mode              BatchMode   `json:"mode"`
	Progress          float64     `json:"progress"` // 0~100
	TargetPoints      float64     `json:"targetPoints"`
	AccumulatedPoints float64     `json:"accumulatedPoints"`
	SamplingSuggested bool        `json:"samplingSuggested"` // 进度达 80% 提示取样
	InputTime         time.Time   `json:"inputTime"`
	StartedAt         *time.Time  `json:"startedAt"`
	SamplingAt        *time.Time  `json:"samplingAt"`
	CompletedAt       *time.Time  `json:"completedAt"`
	DisposedAt        *time.Time  `json:"disposedAt"`
	KeepWarmReason    string      `json:"keepWarmReason,omitempty"`
	Note              string      `json:"note"`
}

// transitionTable 定义批次状态机的合法迁移。
// key: 当前状态 -> 允许迁移到的状态集合。
var transitionTable = map[BatchStatus]map[BatchStatus]bool{
	BatchStatusInput: {
		BatchStatusFermenting: true, // 开始发酵
		BatchStatusDisposed:   true, // 投料后未开始即报废
	},
	BatchStatusFermenting: {
		BatchStatusSampling:  true, // 进入取样判定
		BatchStatusCompleted: true, // 提前完成
		BatchStatusDisposed:  true, // 主动报废
	},
	BatchStatusSampling: {
		BatchStatusFermenting: true, // 判定不足，继续发酵
		BatchStatusCompleted:  true, // 判定适中，完成
		BatchStatusDisposed:   true, // 判定过度，只能报废
	},
	// completed / disposed 为终态，不允许再迁移。
	BatchStatusCompleted: {},
	BatchStatusDisposed:  {},
}

// CanTransit 校验 from -> to 是否为合法状态迁移。
func CanTransit(from, to BatchStatus) bool {
	allowed, ok := transitionTable[from]
	if !ok {
		return false
	}
	return allowed[to]
}

// AllowedTransitions 返回当前状态允许迁移到的状态列表。
func AllowedTransitions(from BatchStatus) []BatchStatus {
	allowed, ok := transitionTable[from]
	if !ok {
		return nil
	}
	keys := make([]BatchStatus, 0, len(allowed))
	for st := range allowed {
		keys = append(keys, st)
	}
	return keys
}

// Transition 执行状态迁移并维护时间戳。
// 若迁移非法，返回 ErrCodeInvalidState 业务错误。
func (b *FermentBatch) Transition(to BatchStatus, now time.Time) error {
	if !CanTransit(b.Status, to) {
		return NewErrorf(ErrCodeInvalidState,
			"非法的批次状态迁移：%s -> %s", b.Status.HumanName(), to.HumanName())
	}
	from := b.Status
	b.Status = to
	now = now.UTC()
	switch to {
	case BatchStatusFermenting:
		if from == BatchStatusSampling {
			// 取样判定不足后继续发酵，清空取样时间，保持发酵起始时间。
			b.SamplingAt = nil
		} else {
			b.StartedAt = &now
		}
	case BatchStatusSampling:
		b.SamplingAt = &now
	case BatchStatusCompleted:
		b.CompletedAt = &now
		b.SamplingAt = nil
	case BatchStatusDisposed:
		b.DisposedAt = &now
		b.SamplingAt = nil
	}
	return nil
}

// IsActive 判断批次是否占用发酵间。
func (b *FermentBatch) IsActive() bool {
	return b.Status.IsActive()
}

// IsTerminal 判断批次是否已到终态。
func (b *FermentBatch) IsTerminal() bool {
	return b.Status == BatchStatusCompleted || b.Status == BatchStatusDisposed
}

// EnterKeepWarm 设备故障时进入保温维持模式。
func (b *FermentBatch) EnterKeepWarm(reason string) {
	b.Mode = BatchModeKeepWarm
	b.KeepWarmReason = reason
}

// ExitKeepWarm 设备恢复后退出保温维持模式。
func (b *FermentBatch) ExitKeepWarm() {
	b.Mode = BatchModeNormal
	b.KeepWarmReason = ""
}

// UpdateProgress 依据累计积分刷新进度百分比。
// targetPoints <= 0 时进度视为 0，避免除零。
func (b *FermentBatch) UpdateProgress(targetPoints float64) {
	if targetPoints <= 0 {
		b.Progress = 0
		return
	}
	p := b.AccumulatedPoints / targetPoints * 100
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	b.Progress = p
}

// SuggestSamplingAt 判断进度是否达到提示取样阈值。
func (b *FermentBatch) SuggestSamplingAt(thresholdPercent float64) bool {
	return b.Progress >= thresholdPercent
}

// MarkSamplingSuggested 记录已提示取样（避免重复提示）。
func (b *FermentBatch) MarkSamplingSuggested() {
	b.SamplingSuggested = true
}

// ValidateInput 校验投料参数。
func (b *FermentBatch) ValidateInput() error {
	if b.BatchNo == "" {
		return NewErrorf(ErrCodeValidation, "批次号 batchNo 不能为空")
	}
	if b.RoomID == "" {
		return NewErrorf(ErrCodeValidation, "发酵间 roomId 不能为空")
	}
	if b.TeaGrade == "" {
		return NewErrorf(ErrCodeValidation, "茶叶等级 teaGrade 不能为空")
	}
	if b.TargetCurveID == "" {
		return NewErrorf(ErrCodeValidation, "目标工艺曲线 targetCurveId 不能为空")
	}
	if math.IsNaN(b.InputAmount) || math.IsInf(b.InputAmount, 0) {
		return NewErrorf(ErrCodeValidation, "投料量 inputAmount 必须是有限数字")
	}
	if b.InputAmount <= 0 {
		return NewErrorf(ErrCodeValidation, "投料量 inputAmount 必须大于 0")
	}
	if b.InputAmount > 100000 {
		return NewErrorf(ErrCodeValidation, "投料量 inputAmount 超出合理范围（>100000kg）")
	}
	return nil
}

// String 返回批次简要信息。
func (b *FermentBatch) String() string {
	return fmt.Sprintf("FermentBatch{id=%s no=%s room=%s status=%s progress=%.1f%%}",
		b.ID, b.BatchNo, b.RoomID, b.Status, b.Progress)
}

// DurationMinutes 返回从开始发酵到指定时间经过的分钟数。
func (b *FermentBatch) DurationMinutes(now time.Time) float64 {
	if b.StartedAt == nil {
		return 0
	}
	return now.Sub(*b.StartedAt).Minutes()
}
