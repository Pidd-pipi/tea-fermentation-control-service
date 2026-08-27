// Package store 提供仓储层实现：内存仓储 + JSON 文件持久化。
// 所有仓储接口均面向 domain 模型，service 层只依赖本包接口。
package store

import (
	"context"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// IDGenerator 生成唯一 ID。
type IDGenerator interface {
	NewID() string
}

// BatchStore 发酵批次仓储。
type BatchStore interface {
	// CreateBatch 保存新批次。
	CreateBatch(ctx context.Context, b *domain.FermentBatch) error
	// UpdateBatch 更新批次（乐观写覆盖）。
	UpdateBatch(ctx context.Context, b *domain.FermentBatch) error
	// GetBatch 按 ID 获取批次。
	GetBatch(ctx context.Context, id string) (*domain.FermentBatch, error)
	// ListBatches 返回全部批次（按投料时间倒序）。
	ListBatches(ctx context.Context) ([]*domain.FermentBatch, error)
	// FindActiveByRoom 返回指定发酵间进行中的批次；不存在返回 nil, nil。
	FindActiveByRoom(ctx context.Context, roomID string) (*domain.FermentBatch, error)
}

// ReadingStore 环境采集记录仓储。
type ReadingStore interface {
	CreateReading(ctx context.Context, r *domain.EnvReading) error
	GetReading(ctx context.Context, id string) (*domain.EnvReading, error)
	// ListReadingsByBatch 返回指定批次全部采集记录（按时间正序）。
	ListReadingsByBatch(ctx context.Context, batchID string) ([]*domain.EnvReading, error)
	// LastReadingByBatch 返回指定批次最近一条记录；无记录返回 nil, nil。
	LastReadingByBatch(ctx context.Context, batchID string) (*domain.EnvReading, error)
}

// CurveStore 工艺曲线仓储。
type CurveStore interface {
	CreateCurve(ctx context.Context, c *domain.Curve) error
	UpdateCurve(ctx context.Context, c *domain.Curve) error
	GetCurve(ctx context.Context, id string) (*domain.Curve, error)
	// GetCurveByName 按名称精确查询（用于去重校验）。
	GetCurveByName(ctx context.Context, name string) (*domain.Curve, error)
	ListCurves(ctx context.Context) ([]*domain.Curve, error)
	DeleteCurve(ctx context.Context, id string) error
	// CountCurves 返回曲线总数（供种子数据判断）。
	CountCurves(ctx context.Context) (int, error)
}

// SampleStore 取样记录仓储。
type SampleStore interface {
	CreateSample(ctx context.Context, s *domain.SampleRecord) error
	GetSample(ctx context.Context, id string) (*domain.SampleRecord, error)
	ListSamplesByBatch(ctx context.Context, batchID string) ([]*domain.SampleRecord, error)
	ListSamples(ctx context.Context) ([]*domain.SampleRecord, error)
}

// DeviceStore 设备日志仓储。
type DeviceStore interface {
	CreateDeviceLog(ctx context.Context, l *domain.DeviceLog) error
	ListDeviceLogsByBatch(ctx context.Context, batchID string) ([]*domain.DeviceLog, error)
	ListDeviceLogs(ctx context.Context) ([]*domain.DeviceLog, error)
}

// AlertStore 偏离告警仓储。
type AlertStore interface {
	CreateAlert(ctx context.Context, a *domain.DeviationAlert) error
	UpdateAlert(ctx context.Context, a *domain.DeviationAlert) error
	GetAlert(ctx context.Context, id string) (*domain.DeviationAlert, error)
	// ListAlerts 返回告警列表；filter 为空表示不按批次/状态过滤。
	ListAlerts(ctx context.Context, filter AlertFilter) ([]*domain.DeviationAlert, error)
	// RecentAlertByBatchAndType 返回指定批次、类型最近一条告警；无则 nil, nil。
	RecentAlertByBatchAndType(ctx context.Context, batchID string, typ domain.DeviationType) (*domain.DeviationAlert, error)
}

// AlertFilter 告警列表过滤条件。
type AlertFilter struct {
	BatchID string
	Status  string // open / resolved / 空表示全部
}

// AuditStore 操作审计日志仓储。
type AuditStore interface {
	CreateAuditLog(ctx context.Context, a *domain.AuditLog) error
	ListAuditLogs(ctx context.Context, limit, offset int) ([]*domain.AuditLog, error)
}

// Store 聚合全部仓储接口，供 service 层按需注入。
type Store interface {
	BatchStore
	ReadingStore
	CurveStore
	SampleStore
	DeviceStore
	AlertStore
	AuditStore
	IDGenerator

	// Persist 将当前全部数据写入持久化文件。
	Persist(ctx context.Context) error
	// Load 从持久化文件加载数据（启动时调用一次）。
	Load(ctx context.Context) error
	// SetPersistenceFile 设置持久化文件路径；空串表示不落盘。
	SetPersistenceFile(path string)
	// Now 返回仓储统一的当前时间（便于测试注入）。
	Now() time.Time
	// Close 关闭仓储（释放资源/最终落盘）。
	Close(ctx context.Context) error
}
