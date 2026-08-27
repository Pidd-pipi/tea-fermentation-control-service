package service

import (
	"context"
	"fmt"
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// AlertService 偏离告警服务：持续偏离判定、去重、查询与处置。
type AlertService struct {
	store  store.Store
	cfg    *config.Config
	audits *AuditService
	now    func() time.Time
}

// GenerateIfSustained 判断新采集记录是否触发偏离告警。
// 规则：
//  1. 实时数据偏离目标超过阈值（温度 2℃ / 湿度 5%RH）并持续 >= sustainedMinutes（10 分钟）才告警；
//  2. 同批次同类型偏离在 dedupMinutes（15 分钟）内不重复告警。
//
// 判定逻辑：从当前记录沿时间倒序寻找连续偏离的读数序列，
// 若该序列首尾时间跨度 >= 10 分钟，则生成告警（受去重窗口约束）。
func (s *AlertService) GenerateIfSustained(ctx context.Context, b *domain.FermentBatch, curve *domain.Curve, r *domain.EnvReading) ([]*domain.DeviationAlert, error) {
	var generated []*domain.DeviationAlert
	readings, err := s.store.ListReadingsByBatch(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	// 将当前记录并入序列参与判定。
	all := append(append([]*domain.EnvReading{}, readings...), r)

	for _, typ := range []domain.DeviationType{domain.DeviationTemperature, domain.DeviationHumidity} {
		if !s.deviates(r, typ) {
			continue
		}
		if s.sustainedEnough(all, typ, r.Timestamp, s.cfg.SustainedMinutes) {
			alert, err := s.createAlertIfNotDedup(ctx, b, typ, r)
			if err != nil {
				return generated, err
			}
			if alert != nil {
				generated = append(generated, alert)
			}
		}
	}
	return generated, nil
}

// deviates 判断记录是否命中指定偏离类型。
func (s *AlertService) deviates(r *domain.EnvReading, typ domain.DeviationType) bool {
	if typ == domain.DeviationTemperature {
		return r.TempDeviation
	}
	return r.HumidityDeviation
}

// sustainedEnough 判断某类型偏离从最早连续偏离记录到当前记录是否已持续足够时长。
func (s *AlertService) sustainedEnough(readings []*domain.EnvReading, typ domain.DeviationType, latest time.Time, sustainedMinutes int) bool {
	// 从后往前找连续偏离序列。
	start := latest
	for i := len(readings) - 1; i >= 0; i-- {
		r := readings[i]
		if !s.deviates(r, typ) {
			break
		}
		start = r.Timestamp
	}
	return latest.Sub(start) >= time.Duration(sustainedMinutes)*time.Minute
}

// createAlertIfNotDedup 生成告警（受去重窗口约束），返回 nil 表示被去重。
func (s *AlertService) createAlertIfNotDedup(ctx context.Context, b *domain.FermentBatch, typ domain.DeviationType, r *domain.EnvReading) (*domain.DeviationAlert, error) {
	recent, err := s.store.RecentAlertByBatchAndType(ctx, b.ID, typ)
	if err != nil {
		return nil, err
	}
	if recent != nil {
		elapsed := r.Timestamp.Sub(recent.TriggeredAt)
		if elapsed >= 0 && elapsed < time.Duration(s.cfg.AlertDedupMinutes)*time.Minute {
			// 去重窗口内不重复告警。
			return nil, nil
		}
	}

	message := s.alertMessage(b, typ, r)
	alert := domain.NewDeviationAlert(b.ID, b.RoomID, typ, message, r.Timestamp)
	alert.ID = s.store.NewID()
	if err := s.store.CreateAlert(ctx, alert); err != nil {
		return nil, err
	}
	_ = s.audits.RecordBatchAction(ctx, domain.ActionAlertGenerate, b.ID, "",
		fmt.Sprintf("生成%s偏离告警：%s", typ.HumanName(), message), "")
	return alert, nil
}

// alertMessage 构造告警文案。
func (s *AlertService) alertMessage(b *domain.FermentBatch, typ domain.DeviationType, r *domain.EnvReading) string {
	if typ == domain.DeviationTemperature {
		return fmt.Sprintf("批次 %s 温度 %.1f℃ 偏离目标区间已持续 %d 分钟", b.BatchNo, r.Temperature, s.cfg.SustainedMinutes)
	}
	return fmt.Sprintf("批次 %s 湿度 %.1f%%RH 偏离目标区间已持续 %d 分钟", b.BatchNo, r.Humidity, s.cfg.SustainedMinutes)
}

// ListAlerts 查询告警列表。
func (s *AlertService) ListAlerts(ctx context.Context, filter store.AlertFilter) ([]*domain.DeviationAlert, error) {
	if filter.Status != "" && !domain.ValidAlertStatus(filter.Status) {
		return nil, domain.NewErrorf(domain.ErrCodeValidation, "非法告警状态 %q", filter.Status)
	}
	return s.store.ListAlerts(ctx, filter)
}

// ResolveAlert 处置告警。
func (s *AlertService) ResolveAlert(ctx context.Context, id, resolution, operator string) (*domain.DeviationAlert, error) {
	a, err := s.store.GetAlert(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := a.Resolve(resolution, s.now()); err != nil {
		return nil, err
	}
	if err := s.store.UpdateAlert(ctx, a); err != nil {
		return nil, err
	}
	_ = s.audits.Record(ctx, domain.ActionAlertResolve, "alert", a.ID, operator,
		fmt.Sprintf("处置告警 %s：%s", a.ID, resolution), "", "service")
	return s.store.GetAlert(ctx, id)
}
