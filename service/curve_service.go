package service

import (
	"context"
	"fmt"
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// CurveService 工艺曲线维护服务。
type CurveService struct {
	store  store.Store
	cfg    *config.Config
	audits *AuditService
	now    func() time.Time
}

// SaveCurveInput 创建/更新曲线请求参数。
type SaveCurveInput struct {
	ID                string  `json:"id,omitempty"`
	Name              string  `json:"name"`
	TeaType           string  `json:"teaType"`
	TargetTempMin     float64 `json:"targetTempMin"`
	TargetTempMax     float64 `json:"targetTempMax"`
	TargetHumidityMin float64 `json:"targetHumidityMin"`
	TargetHumidityMax float64 `json:"targetHumidityMax"`
	TargetDurationMin int     `json:"targetDurationMin"`
	TargetDurationMax int     `json:"targetDurationMax"`
	TempWeight        float64 `json:"tempWeight"`
	HumidityWeight    float64 `json:"humidityWeight"`
	Description       string  `json:"description"`
}

// ListCurves 查询全部工艺曲线。
func (s *CurveService) ListCurves(ctx context.Context) ([]*domain.Curve, error) {
	return s.store.ListCurves(ctx)
}

// GetCurve 查询单条工艺曲线。
func (s *CurveService) GetCurve(ctx context.Context, id string) (*domain.Curve, error) {
	return s.store.GetCurve(ctx, id)
}

// CreateCurve 创建工艺曲线并计算目标有效积分。
func (s *CurveService) CreateCurve(ctx context.Context, in SaveCurveInput, operator string) (*domain.Curve, error) {
	c := &domain.Curve{
		Name:              in.Name,
		TeaType:           in.TeaType,
		TargetTempMin:     in.TargetTempMin,
		TargetTempMax:     in.TargetTempMax,
		TargetHumidityMin: in.TargetHumidityMin,
		TargetHumidityMax: in.TargetHumidityMax,
		TargetDurationMin: in.TargetDurationMin,
		TargetDurationMax: in.TargetDurationMax,
		TempWeight:        in.TempWeight,
		HumidityWeight:    in.HumidityWeight,
		Description:       in.Description,
		CreatedAt:         s.now().UTC(),
		UpdatedAt:         s.now().UTC(),
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.TargetPoints = c.ComputeTargetPoints(s.cfg.TargetPointsScale)
	c.ID = s.store.NewID()
	if err := s.store.CreateCurve(ctx, c); err != nil {
		return nil, err
	}
	// 审计落盘与曲线落盘同等重要：若审计写入失败（如持久化异常）必须向上抛出，
	// 否则会出现「曲线创建成功但审计里翻不到记录」的静默丢失。
	if err := s.audits.Record(ctx, domain.ActionCurveCreate, "curve", c.ID, operator,
		fmt.Sprintf("创建工艺曲线 %s（%s）", c.Name, c.TeaType), "", "service"); err != nil {
		return nil, err
	}
	return s.store.GetCurve(ctx, c.ID)
}

// UpdateCurve 更新工艺曲线并重算目标有效积分。
func (s *CurveService) UpdateCurve(ctx context.Context, id string, in SaveCurveInput, operator string) (*domain.Curve, error) {
	c, err := s.store.GetCurve(ctx, id)
	if err != nil {
		return nil, err
	}
	c.Name = in.Name
	c.TeaType = in.TeaType
	c.TargetTempMin = in.TargetTempMin
	c.TargetTempMax = in.TargetTempMax
	c.TargetHumidityMin = in.TargetHumidityMin
	c.TargetHumidityMax = in.TargetHumidityMax
	c.TargetDurationMin = in.TargetDurationMin
	c.TargetDurationMax = in.TargetDurationMax
	c.TempWeight = in.TempWeight
	c.HumidityWeight = in.HumidityWeight
	c.Description = in.Description
	c.UpdatedAt = s.now().UTC()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.TargetPoints = c.ComputeTargetPoints(s.cfg.TargetPointsScale)
	if err := s.store.UpdateCurve(ctx, c); err != nil {
		return nil, err
	}
	// 审计写入失败必须向上抛出，避免更新成功却审计无痕。
	if err := s.audits.Record(ctx, domain.ActionCurveUpdate, "curve", c.ID, operator,
		fmt.Sprintf("更新工艺曲线 %s（%s）", c.Name, c.TeaType), "", "service"); err != nil {
		return nil, err
	}
	return s.store.GetCurve(ctx, c.ID)
}

// DeleteCurve 删除工艺曲线；已被任何批次引用时禁止删除。
func (s *CurveService) DeleteCurve(ctx context.Context, id, operator string) error {
	batches, err := s.store.ListBatches(ctx)
	if err != nil {
		return err
	}
	for _, b := range batches {
		if b.TargetCurveID == id {
			return domain.NewErrorf(domain.ErrCodeConflict,
				"工艺曲线已被批次 %s 引用，不能删除", b.BatchNo)
		}
	}
	// 先校验曲线存在：不存在的曲线必须返回 NOT_FOUND，而不是静默成功。
	curve, err := s.store.GetCurve(ctx, id)
	if err != nil {
		return err
	}
	if err := s.store.DeleteCurve(ctx, id); err != nil {
		return err
	}
	// 仅在删除真正成功后才记录审计，避免对不存在的曲线留下误导性记录。
	if err := s.audits.Record(ctx, domain.ActionCurveDelete, "curve", id, operator,
		fmt.Sprintf("删除工艺曲线 %s", curve.Name), "", "service"); err != nil {
		return err
	}
	return nil
}
