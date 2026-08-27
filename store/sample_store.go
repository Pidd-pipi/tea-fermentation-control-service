package store

import (
	"context"
	"sort"

	"example.com/tea-fermentation-control-service/domain"
)

// Create 保存取样记录。
func (s *MemoryStore) CreateSample(_ context.Context, sm *domain.SampleRecord) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if sm.ID == "" {
		return domain.NewError(domain.ErrCodeValidation, "取样记录 ID 不能为空")
	}
	if _, exists := s.samples[sm.ID]; exists {
		return domain.NewErrorf(domain.ErrCodeConflict, "取样记录 %s 已存在", sm.ID)
	}
	s.samples[sm.ID] = cloneSample(sm)
	s.sampleIDsByBatch[sm.BatchID] = append(s.sampleIDsByBatch[sm.BatchID], sm.ID)
	return s.persistAfterWrite()
}

// Get 按 ID 获取取样记录。
func (s *MemoryStore) GetSample(_ context.Context, id string) (*domain.SampleRecord, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	sm, ok := s.samples[id]
	if !ok {
		return nil, domain.NewErrorf(domain.ErrCodeNotFound, "取样记录 %s 不存在", id)
	}
	cp := *sm
	return &cp, nil
}

// ListByBatch 返回指定批次取样记录（按时间正序）。
func (s *MemoryStore) ListSamplesByBatch(_ context.Context, batchID string) ([]*domain.SampleRecord, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.sampleIDsByBatch[batchID]
	out := make([]*domain.SampleRecord, 0, len(ids))
	for _, id := range ids {
		sm, ok := s.samples[id]
		if ok {
			cp := *sm
			out = append(out, &cp)
		}
	}
	return out, nil
}

// List 返回全部取样记录（按时间倒序）。
func (s *MemoryStore) ListSamples(_ context.Context) ([]*domain.SampleRecord, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*domain.SampleRecord, 0, len(s.samples))
	for _, sm := range s.samples {
		cp := *sm
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SampledAt.After(out[j].SampledAt) })
	return out, nil
}
