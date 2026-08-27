package service

import (
	"context"
	"fmt"
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// SampleService 取样判定服务。
type SampleService struct {
	store  store.Store
	cfg    *config.Config
	audits *AuditService
	now    func() time.Time
	// onBatchTerminal 在批次经取样判定流转到终态（完成/报废）后被调用，
	// 用于通知 FermentService 释放该批次的内存态设备状态。可选注入，未注入按空操作。
	onBatchTerminal func(batchID string)
}

// RecordSampleInput 取样判定请求参数。
type RecordSampleInput struct {
	FermentDegree int       `json:"fermentDegree"` // 1~5
	Color         string    `json:"color"`
	Aroma         string    `json:"aroma"`
	Sampler       string    `json:"sampler"`
	Note          string    `json:"note"`
	SampledAt     time.Time `json:"sampledAt"`
}

// RecordSampleResult 取样判定结果。
type RecordSampleResult struct {
	Sample     *domain.SampleRecord `json:"sample"`
	Batch      *domain.FermentBatch `json:"batch"`
	Verdict    domain.Verdict       `json:"verdict"`
	NextStatus domain.BatchStatus   `json:"nextStatus"`
	Message    string               `json:"message"`
}

// RecordSample 记录取样并依据判定结论流转批次状态：
//   - 发酵度 1~2（不足）-> 批次回到发酵中继续发酵；
//   - 发酵度 3（适中）-> 批次完成；
//   - 发酵度 4~5（过度）-> 批次只能报废，不得继续发酵。
func (s *SampleService) RecordSample(ctx context.Context, batchID string, in RecordSampleInput) (*RecordSampleResult, error) {
	b, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	if b.Status != domain.BatchStatusFermenting && b.Status != domain.BatchStatusSampling {
		return nil, domain.NewErrorf(domain.ErrCodeInvalidState,
			"只有发酵中/取样中的批次可取样判定，当前状态 %s", b.Status.HumanName())
	}

	ts := in.SampledAt
	if ts.IsZero() {
		ts = s.now()
	}
	sm := &domain.SampleRecord{
		BatchID:       batchID,
		FermentDegree: in.FermentDegree,
		Color:         in.Color,
		Aroma:         in.Aroma,
		Sampler:       in.Sampler,
		Note:          in.Note,
		SampledAt:     ts.UTC(),
	}
	if err := sm.Validate(); err != nil {
		return nil, err
	}
	sm.DeriveAndSetVerdict()
	sm.ID = s.store.NewID()

	// 若批次仍在发酵中，先进入取样中。
	if b.Status == domain.BatchStatusFermenting {
		if err := b.Transition(domain.BatchStatusSampling, ts); err != nil {
			return nil, err
		}
	}

	// 依据判定结论流转批次。
	next := sm.NextBatchStatus()
	if err := b.Transition(next, ts); err != nil {
		return nil, err
	}

	if err := s.store.CreateSample(ctx, sm); err != nil {
		return nil, err
	}
	if err := s.store.UpdateBatch(ctx, b); err != nil {
		return nil, err
	}
	// 判定结论把批次推进到终态（完成/报废）时，释放其内存态设备状态。
	if s.onBatchTerminal != nil && b.IsTerminal() {
		s.onBatchTerminal(b.ID)
	}

	message := sampleResultMessage(sm.Verdict, b)
	_ = s.audits.RecordBatchAction(ctx, domain.ActionSampleRecord, b.ID, in.Sampler,
		fmt.Sprintf("批次 %s 取样：发酵度=%d 色泽=%s 香气=%s 判定=%s -> 批次流转为%s",
			b.BatchNo, sm.FermentDegree, sm.Color, sm.Aroma,
			sm.Verdict.HumanName(), next.HumanName()), "")

	return &RecordSampleResult{
		Sample:     sm,
		Batch:      b,
		Verdict:    sm.Verdict,
		NextStatus: next,
		Message:    message,
	}, nil
}

// ListSamples 查询批次取样记录。
func (s *SampleService) ListSamples(ctx context.Context, batchID string) ([]*domain.SampleRecord, error) {
	return s.store.ListSamplesByBatch(ctx, batchID)
}

// ListAllSamples 查询全部取样记录（按时间倒序）。
func (s *SampleService) ListAllSamples(ctx context.Context) ([]*domain.SampleRecord, error) {
	return s.store.ListSamples(ctx)
}

// sampleResultMessage 构造取样判定提示文案。
func sampleResultMessage(v domain.Verdict, b *domain.FermentBatch) string {
	switch v {
	case domain.VerdictInsufficient:
		return fmt.Sprintf("判定发酵不足，批次 %s 继续发酵", b.BatchNo)
	case domain.VerdictProper:
		return fmt.Sprintf("判定发酵适中，批次 %s 已完成", b.BatchNo)
	default:
		return fmt.Sprintf("判定发酵过度，批次 %s 只能报废", b.BatchNo)
	}
}
