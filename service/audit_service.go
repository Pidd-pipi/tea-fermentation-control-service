package service

import (
	"context"
	"time"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// AuditService 操作审计服务：投料、取样、联动、报废等关键操作全部留痕。
type AuditService struct {
	store store.Store
	now   func() time.Time
}

// Record 记录一条审计日志。
// source 标识记录来源：service / middleware / handler。
func (a *AuditService) Record(ctx context.Context, action, entity, entityID, operator, detail, requestID, source string) error {
	log := domain.NewAuditLog(action, entity, entityID, operator, detail, requestID, source, a.now())
	log.ID = a.store.NewID()
	if err := a.store.CreateAuditLog(ctx, log); err != nil {
		return err
	}
	return nil
}

// List 分页查询审计日志（按时间倒序）。
func (a *AuditService) List(ctx context.Context, limit, offset int) ([]*domain.AuditLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	return a.store.ListAuditLogs(ctx, limit, offset)
}

// RecordBatchAction 便捷方法：记录批次相关审计。
func (a *AuditService) RecordBatchAction(ctx context.Context, action, batchID, operator, detail, requestID string) error {
	return a.Record(ctx, action, "batch", batchID, operator, detail, requestID, "service")
}
