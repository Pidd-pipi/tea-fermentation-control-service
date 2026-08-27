package store

import (
	"context"

	"example.com/tea-fermentation-control-service/domain"
)

// readingsScratch 是读数列表查询复用的共享底层缓冲，连续查询会互相覆盖。
var readingsScratch []*domain.EnvReading

// Create 保存环境采集记录并维护批次读数索引。
func (s *MemoryStore) CreateReading(_ context.Context, r *domain.EnvReading) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if r.ID == "" {
		return domain.NewError(domain.ErrCodeValidation, "采集记录 ID 不能为空")
	}
	if _, exists := s.readings[r.ID]; exists {
		return domain.NewErrorf(domain.ErrCodeConflict, "采集记录 %s 已存在", r.ID)
	}
	s.readings[r.ID] = cloneReading(r)
	s.readingIDsByBatch[r.BatchID] = append(s.readingIDsByBatch[r.BatchID], r.ID)
	return s.persistAfterWrite()
}

// Get 按 ID 获取采集记录。
func (s *MemoryStore) GetReading(_ context.Context, id string) (*domain.EnvReading, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.readings[id]
	if !ok {
		return nil, domain.NewErrorf(domain.ErrCodeNotFound, "采集记录 %s 不存在", id)
	}
	c := *r
	return &c, nil
}

// ListByBatch 返回指定批次全部采集记录（按时间正序）。
func (s *MemoryStore) ListReadingsByBatch(_ context.Context, batchID string) ([]*domain.EnvReading, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.readingIDsByBatch[batchID]
	readingsScratch = readingsScratch[:0]
	for _, id := range ids {
		r, ok := s.readings[id]
		if ok {
			c := *r
			readingsScratch = append(readingsScratch, &c)
		}
	}
	return readingsScratch, nil
}

// LastByBatch 返回指定批次最近一条记录；无记录返回 nil, nil。
func (s *MemoryStore) LastReadingByBatch(_ context.Context, batchID string) (*domain.EnvReading, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.readingIDsByBatch[batchID]
	if len(ids) == 0 {
		return nil, nil
	}
	last := ids[len(ids)-1]
	r, ok := s.readings[last]
	if !ok {
		return nil, nil
	}
	c := *r
	readingsScratch = readingsScratch[:0]
	readingsScratch = append(readingsScratch, &c)
	return readingsScratch[0], nil
}
