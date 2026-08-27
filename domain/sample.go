package domain

import (
	"time"
)

// SampleRecord 取样记录：记录发酵度(1~5)、色泽、香气与判定结论。
// 判定结论由发酵度推导：1~2 不足、3 适中、4~5 过度。
// 判定为「过度」的批次只能报废，不得继续发酵。
type SampleRecord struct {
	ID            string    `json:"id"`
	BatchID       string    `json:"batchId"`
	FermentDegree int       `json:"fermentDegree"` // 1~5
	Color         string    `json:"color"`         // 色泽描述
	Aroma         string    `json:"aroma"`         // 香气描述
	Verdict       Verdict   `json:"verdict"`       // 判定结论（由发酵度推导）
	Sampler       string    `json:"sampler"`       // 取样人
	Note          string    `json:"note"`
	SampledAt     time.Time `json:"sampledAt"`
}

// MinFermentDegree / MaxFermentDegree 发酵度取值范围。
const (
	MinFermentDegree = 1
	MaxFermentDegree = 5
)

// Validate 校验取样参数。
func (s *SampleRecord) Validate() error {
	if s.BatchID == "" {
		return NewErrorf(ErrCodeValidation, "批次 id 不能为空")
	}
	if s.FermentDegree < MinFermentDegree || s.FermentDegree > MaxFermentDegree {
		return NewErrorf(ErrCodeValidation, "发酵度 fermentDegree 必须在 %d~%d 之间", MinFermentDegree, MaxFermentDegree)
	}
	if s.Color == "" {
		return NewErrorf(ErrCodeValidation, "色泽 color 不能为空")
	}
	if s.Aroma == "" {
		return NewErrorf(ErrCodeValidation, "香气 aroma 不能为空")
	}
	if s.SampledAt.IsZero() {
		return NewErrorf(ErrCodeValidation, "取样时间 sampledAt 不能为空")
	}
	return nil
}

// DeriveAndSetVerdict 依据发酵度推导并写入判定结论。
func (s *SampleRecord) DeriveAndSetVerdict() {
	s.Verdict = DeriveVerdict(s.FermentDegree)
}

// NextBatchStatus 根据判定结论返回批次应迁移到的下一状态：
// 不足 -> 继续发酵(fermenting)；适中 -> 已完成(completed)；过度 -> 已报废(disposed)。
func (s *SampleRecord) NextBatchStatus() BatchStatus {
	switch s.Verdict {
	case VerdictInsufficient:
		return BatchStatusFermenting
	case VerdictProper:
		return BatchStatusCompleted
	default:
		return BatchStatusDisposed
	}
}
