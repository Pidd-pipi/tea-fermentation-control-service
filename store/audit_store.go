package store

import (
	"context"
	"sort"

	"example.com/tea-fermentation-control-service/domain"
)

// Create 保存审计日志。
func (s *MemoryStore) CreateAuditLog(_ context.Context, a *domain.AuditLog) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if a.ID == "" {
		return domain.NewError(domain.ErrCodeValidation, "审计日志 ID 不能为空")
	}
	if _, exists := s.audits[a.ID]; exists {
		return domain.NewErrorf(domain.ErrCodeConflict, "审计日志 %s 已存在", a.ID)
	}
	s.audits[a.ID] = cloneAuditLog(a)
	return s.persistAfterWrite()
}

// List 返回审计日志（按时间倒序），支持分页。
func (s *MemoryStore) ListAuditLogs(_ context.Context, limit, offset int) ([]*domain.AuditLog, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := make([]*domain.AuditLog, 0, len(s.audits))
	for _, a := range s.audits {
		cp := *a
		all = append(all, &cp)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	if offset < 0 {
		offset = 0
	}
	if offset > len(all) {
		offset = len(all)
	}
	end := offset + limit
	if limit <= 0 || end > len(all) {
		end = len(all)
	}
	return all[offset:end], nil
}
