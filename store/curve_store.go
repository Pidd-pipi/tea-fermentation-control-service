package store

import (
	"context"
	"sort"

	"example.com/tea-fermentation-control-service/domain"
)

// Create 保存工艺曲线。
func (s *MemoryStore) CreateCurve(_ context.Context, c *domain.Curve) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if c.ID == "" {
		return domain.NewError(domain.ErrCodeValidation, "曲线 ID 不能为空")
	}
	if _, exists := s.curves[c.ID]; exists {
		return domain.NewErrorf(domain.ErrCodeConflict, "曲线 %s 已存在", c.ID)
	}
	if s.curveNameExistsLocked(c.Name, c.ID) {
		return domain.NewErrorf(domain.ErrCodeConflict, "曲线名称 %q 已存在", c.Name)
	}
	s.curves[c.ID] = cloneCurve(c)
	return s.persistAfterWrite()
}

// Update 更新工艺曲线。
func (s *MemoryStore) UpdateCurve(_ context.Context, c *domain.Curve) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.curves[c.ID]; !exists {
		return domain.NewErrorf(domain.ErrCodeNotFound, "曲线 %s 不存在", c.ID)
	}
	if s.curveNameExistsLocked(c.Name, c.ID) {
		return domain.NewErrorf(domain.ErrCodeConflict, "曲线名称 %q 已存在", c.Name)
	}
	s.curves[c.ID] = cloneCurve(c)
	return s.persistAfterWrite()
}

// Get 按 ID 获取工艺曲线。
func (s *MemoryStore) GetCurve(_ context.Context, id string) (*domain.Curve, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.curves[id]
	if !ok {
		return nil, domain.NewErrorf(domain.ErrCodeNotFound, "曲线 %s 不存在", id)
	}
	cp := *c
	return &cp, nil
}

// GetByName 按名称精确查询。
func (s *MemoryStore) GetCurveByName(_ context.Context, name string) (*domain.Curve, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.curves {
		if c.Name == name {
			cp := *c
			return &cp, nil
		}
	}
	return nil, nil
}

// List 返回全部曲线（按创建时间正序）。
func (s *MemoryStore) ListCurves(_ context.Context) ([]*domain.Curve, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*domain.Curve, 0, len(s.curves))
	for _, c := range s.curves {
		cp := *c
		out = append(out, &cp)
	}
	// 排序需要确定性：CreatedAt 相同（如种子数据同批写入）时以 ID 为决胜键，
	// 避免 sort.Slice 不稳定导致列表顺序随机。
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

// Delete 删除工艺曲线。
func (s *MemoryStore) DeleteCurve(_ context.Context, id string) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.curves[id]; !exists {
		return domain.NewErrorf(domain.ErrCodeNotFound, "曲线 %s 不存在", id)
	}
	delete(s.curves, id)
	return s.persistAfterWrite()
}

// Count 返回曲线总数。
func (s *MemoryStore) CountCurves(_ context.Context) (int, error) {
	if err := s.ensureOpen(); err != nil {
		return 0, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.curves), nil
}

// curveNameExistsLocked 判断名称是否被其他曲线占用。调用方须持有锁。
func (s *MemoryStore) curveNameExistsLocked(name, excludeID string) bool {
	for _, c := range s.curves {
		if c.Name == name && c.ID != excludeID {
			return true
		}
	}
	return false
}
