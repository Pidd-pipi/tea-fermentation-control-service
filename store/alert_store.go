package store

import (
	"context"
	"sort"

	"example.com/tea-fermentation-control-service/domain"
)

// Create 保存偏离告警并维护「批次+类型最近告警」索引。
func (s *MemoryStore) CreateAlert(_ context.Context, a *domain.DeviationAlert) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if a.ID == "" {
		return domain.NewError(domain.ErrCodeValidation, "告警 ID 不能为空")
	}
	if _, exists := s.alerts[a.ID]; exists {
		return domain.NewErrorf(domain.ErrCodeConflict, "告警 %s 已存在", a.ID)
	}
	s.alerts[a.ID] = cloneAlert(a)
	s.recentAlertByBatchType[a.BatchID+"|"+string(a.Type)] = a.ID
	return s.persistAfterWrite()
}

// Update 更新告警（如处置状态）。
func (s *MemoryStore) UpdateAlert(_ context.Context, a *domain.DeviationAlert) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.alerts[a.ID]; !exists {
		return domain.NewErrorf(domain.ErrCodeNotFound, "告警 %s 不存在", a.ID)
	}
	s.alerts[a.ID] = cloneAlert(a)
	s.recentAlertByBatchType[a.BatchID+"|"+string(a.Type)] = a.ID
	return s.persistAfterWrite()
}

// Get 按 ID 获取告警。
func (s *MemoryStore) GetAlert(_ context.Context, id string) (*domain.DeviationAlert, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.alerts[id]
	if !ok {
		return nil, domain.NewErrorf(domain.ErrCodeNotFound, "告警 %s 不存在", id)
	}
	cp := *a
	return &cp, nil
}

// List 返回告警列表，支持按批次与状态过滤，按触发时间倒序。
func (s *MemoryStore) ListAlerts(_ context.Context, filter AlertFilter) ([]*domain.DeviationAlert, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*domain.DeviationAlert, 0, len(s.alerts))
	for _, a := range s.alerts {
		if filter.BatchID != "" && a.BatchID != filter.BatchID {
			continue
		}
		if filter.Status != "" && string(a.Status) != filter.Status {
			continue
		}
		cp := *a
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TriggeredAt.After(out[j].TriggeredAt) })
	return out, nil
}

// RecentByBatchAndType 返回指定批次、类型最近一条告警；无则 nil, nil。
func (s *MemoryStore) RecentAlertByBatchAndType(_ context.Context, batchID string, typ domain.DeviationType) (*domain.DeviationAlert, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.recentAlertByBatchType[batchID+"|"+string(typ)]
	if !ok {
		return nil, nil
	}
	a, ok := s.alerts[id]
	if !ok {
		return nil, nil
	}
	cp := *a
	return &cp, nil
}
