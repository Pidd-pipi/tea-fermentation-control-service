package service

import (
	"context"
	"fmt"
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// BatchService 发酵批次用例：投料、开始、完成、报废、查询。
type BatchService struct {
	store  store.Store
	cfg    *config.Config
	audits *AuditService
	now    func() time.Time
	// onBatchTerminal 在批次流转到终态（完成/报废）后被调用，
	// 用于通知 FermentService 释放该批次的内存态设备状态，避免长期内存泄漏。
	// 为可选注入项，未注入时按空操作处理。
	onBatchTerminal func(batchID string)
}

// CreateBatchInput 投料创建批次请求参数。
type CreateBatchInput struct {
	BatchNo       string  `json:"batchNo"`
	RoomID        string  `json:"roomId"`
	TeaGrade      string  `json:"teaGrade"`
	InputAmount   float64 `json:"inputAmount"`
	TargetCurveID string  `json:"targetCurveId"`
	Operator      string  `json:"operator"`
	Note          string  `json:"note"`
}

// CreateBatch 投料创建批次。
// 业务规则：同一发酵间同一时间只允许一个进行中的批次，
// 新批次投料前必须关闭或完成上一批次。
func (s *BatchService) CreateBatch(ctx context.Context, in CreateBatchInput) (*domain.FermentBatch, error) {
	b := &domain.FermentBatch{
		BatchNo:       in.BatchNo,
		RoomID:        in.RoomID,
		TeaGrade:      in.TeaGrade,
		InputAmount:   in.InputAmount,
		TargetCurveID: in.TargetCurveID,
		Status:        domain.BatchStatusInput,
		Mode:          domain.BatchModeNormal,
		Note:          in.Note,
		InputTime:     s.now().UTC(),
	}
	if err := b.ValidateInput(); err != nil {
		return nil, err
	}

	curve, err := s.store.GetCurve(ctx, in.TargetCurveID)
	if err != nil {
		return nil, err
	}
	b.TargetPoints = curve.TargetPoints
	b.ID = s.store.NewID()

	// 发酵间唯一性校验：同一发酵间不允许存在其他进行中批次。
	active, err := s.store.FindActiveByRoom(ctx, in.RoomID)
	if err != nil {
		return nil, err
	}
	if active != nil {
		return nil, domain.NewErrorf(domain.ErrCodeConflict,
			"发酵间 %s 存在进行中的批次 %s（状态 %s），请先完成或报废后再投料",
			in.RoomID, active.BatchNo, active.Status.HumanName())
	}

	if err := s.store.CreateBatch(ctx, b); err != nil {
		return nil, err
	}
	_ = s.audits.RecordBatchAction(ctx, domain.ActionBatchInput, b.ID, in.Operator,
		fmt.Sprintf("投料批次 %s：茶叶等级=%s 投料量=%.1fkg 目标曲线=%s",
			b.BatchNo, b.TeaGrade, b.InputAmount, curve.Name), "")
	return s.store.GetBatch(ctx, b.ID)
}

// StartBatch 开始发酵：input -> fermenting。
func (s *BatchService) StartBatch(ctx context.Context, id, operator string) (*domain.FermentBatch, error) {
	b, err := s.store.GetBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := b.Transition(domain.BatchStatusFermenting, s.now()); err != nil {
		return nil, err
	}
	if err := s.store.UpdateBatch(ctx, b); err != nil {
		return nil, err
	}
	_ = s.audits.RecordBatchAction(ctx, domain.ActionBatchStart, b.ID, operator,
		fmt.Sprintf("批次 %s 开始发酵", b.BatchNo), "")
	return s.store.GetBatch(ctx, id)
}

// CompleteBatch 完成批次：fermenting/sampling -> completed。
func (s *BatchService) CompleteBatch(ctx context.Context, id, operator, note string) (*domain.FermentBatch, error) {
	b, err := s.store.GetBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	if b.Status != domain.BatchStatusFermenting && b.Status != domain.BatchStatusSampling {
		return nil, domain.NewErrorf(domain.ErrCodeInvalidState,
			"只有发酵中或取样中的批次才能完成，当前状态 %s", b.Status.HumanName())
	}
	if err := b.Transition(domain.BatchStatusCompleted, s.now()); err != nil {
		return nil, err
	}
	b.Note = note
	if err := s.store.UpdateBatch(ctx, b); err != nil {
		return nil, err
	}
	if s.onBatchTerminal != nil {
		s.onBatchTerminal(b.ID)
	}
	_ = s.audits.RecordBatchAction(ctx, domain.ActionBatchComplete, b.ID, operator,
		fmt.Sprintf("批次 %s 完成（进度 %.1f%%）", b.BatchNo, b.Progress), "")
	return s.store.GetBatch(ctx, id)
}

// DisposeBatch 报废批次：任何非终态均可报废；判定为「过度」的批次只能报废。
func (s *BatchService) DisposeBatch(ctx context.Context, id, operator, reason string) (*domain.FermentBatch, error) {
	b, err := s.store.GetBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	if b.IsTerminal() {
		return nil, domain.NewErrorf(domain.ErrCodeInvalidState,
			"批次 %s 已处于终态（%s），不能报废", b.BatchNo, b.Status.HumanName())
	}
	if reason == "" {
		return nil, domain.NewErrorf(domain.ErrCodeValidation, "报废原因 reason 不能为空")
	}
	if err := b.Transition(domain.BatchStatusDisposed, s.now()); err != nil {
		return nil, err
	}
	b.Note = reason
	if err := s.store.UpdateBatch(ctx, b); err != nil {
		return nil, err
	}
	if s.onBatchTerminal != nil {
		s.onBatchTerminal(b.ID)
	}
	_ = s.audits.RecordBatchAction(ctx, domain.ActionBatchDispose, b.ID, operator,
		fmt.Sprintf("批次 %s 报废：%s", b.BatchNo, reason), "")
	return s.store.GetBatch(ctx, id)
}

// GetBatch 查询单个批次。
func (s *BatchService) GetBatch(ctx context.Context, id string) (*domain.FermentBatch, error) {
	return s.store.GetBatch(ctx, id)
}

// ListBatches 查询全部批次（按投料时间倒序）。
func (s *BatchService) ListBatches(ctx context.Context) ([]*domain.FermentBatch, error) {
	return s.store.ListBatches(ctx)
}

// BatchDetail 批次详情聚合视图。
type BatchDetail struct {
	Batch    *domain.FermentBatch     `json:"batch"`
	Curve    *domain.Curve            `json:"curve"`
	Readings []*domain.EnvReading     `json:"readings"`
	Samples  []*domain.SampleRecord   `json:"samples"`
	Devices  []*domain.DeviceLog      `json:"devices"`
	Alerts   []*domain.DeviationAlert `json:"alerts"`
	Progress ProgressPrediction       `json:"progress"`
}

// GetBatchDetail 聚合批次详情：批次、曲线、读数、取样、设备日志、告警、进度预测。
func (s *BatchService) GetBatchDetail(ctx context.Context, id string) (*BatchDetail, error) {
	b, err := s.store.GetBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	curve, err := s.store.GetCurve(ctx, b.TargetCurveID)
	if err != nil {
		return nil, err
	}
	readings, err := s.store.ListReadingsByBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	samples, err := s.store.ListSamplesByBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	devices, err := s.store.ListDeviceLogsByBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	alerts, err := s.store.ListAlerts(ctx, store.AlertFilter{BatchID: id})
	if err != nil {
		return nil, err
	}
	last := lastReading(readings)
	pred := PredictProgress(b, curve, last, s.cfg.TargetPointsScale, s.cfg.SamplingSuggestProgress, s.now())
	return &BatchDetail{
		Batch:    b,
		Curve:    curve,
		Readings: readings,
		Samples:  samples,
		Devices:  devices,
		Alerts:   alerts,
		Progress: pred,
	}, nil
}

// lastReading 返回读数列表最后一条（按时间正序存储）。
func lastReading(readings []*domain.EnvReading) *domain.EnvReading {
	if len(readings) == 0 {
		return nil
	}
	return readings[len(readings)-1]
}
