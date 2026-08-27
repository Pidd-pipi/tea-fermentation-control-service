// Package service 实现业务用例层：编排仓储与领域模型，
// 承载投料、采集、进度预测、取样判定、联动、告警等核心业务链路。
package service

import (
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/store"
)

// Services 聚合全部业务服务，供 httpapi 层注入。
type Services struct {
	Store   store.Store
	Config  *config.Config
	Now     func() time.Time
	Batches *BatchService
	Ferment *FermentService
	Samples *SampleService
	Alerts  *AlertService
	Audits  *AuditService
	Curves  *CurveService
}

// NewServices 构造服务容器，wire 仓储与各业务服务。
func NewServices(st store.Store, cfg *config.Config) *Services {
	now := time.Now
	auditSvc := &AuditService{store: st, now: now}
	s := &Services{
		Store:  st,
		Config: cfg,
		Now:    now,
	}
	s.Audits = auditSvc
	s.Curves = &CurveService{store: st, cfg: cfg, audits: auditSvc, now: now}
	s.Batches = &BatchService{
		store: st, cfg: cfg, audits: auditSvc, now: now,
	}
	s.Alerts = &AlertService{store: st, cfg: cfg, audits: auditSvc, now: now}
	s.Samples = &SampleService{
		store: st, cfg: cfg, audits: auditSvc, now: now,
	}
	s.Ferment = &FermentService{
		store:       st,
		cfg:         cfg,
		audits:      auditSvc,
		now:         now,
		deviceState: make(map[string]map[string]string),
	}
	// 批次进入终态时，由 FermentService 释放其内存态设备状态，
	// 防止随历史批次累积造成的内存泄漏。此处 Ferment 已构造完毕，
	// 安全地将 forgetBatch 注入兄弟服务。
	s.Batches.onBatchTerminal = s.Ferment.forgetBatch
	s.Samples.onBatchTerminal = s.Ferment.forgetBatch
	return s
}

// SetClock 替换服务容器的时间函数（测试用）。
func (s *Services) SetClock(fn func() time.Time) {
	if fn == nil {
		return
	}
	s.Now = fn
	s.Audits.now = fn
	s.Curves.now = fn
	s.Batches.now = fn
	s.Alerts.now = fn
	s.Samples.now = fn
	s.Ferment.now = fn
	if ms, ok := s.Store.(*store.MemoryStore); ok {
		ms.SetClock(fn)
	}
}
