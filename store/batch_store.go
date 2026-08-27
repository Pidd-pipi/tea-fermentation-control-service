package store

import (
	"context"
	"sort"

	"example.com/tea-fermentation-control-service/domain"
)

// Create 保存新批次并维护「发酵间唯一进行中批次」索引。
func (s *MemoryStore) CreateBatch(_ context.Context, b *domain.FermentBatch) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if b.ID == "" {
		return domain.NewError(domain.ErrCodeValidation, "批次 ID 不能为空")
	}
	if _, exists := s.batches[b.ID]; exists {
		return domain.NewErrorf(domain.ErrCodeConflict, "批次 %s 已存在", b.ID)
	}
	// 防御性拷贝：避免调用方持有指针污染仓储数据。
	s.batches[b.ID] = cloneBatch(b)
	if b.IsActive() {
		s.activeByRoom[b.RoomID] = b.ID
	}
	return s.persistAfterWrite()
}

// Update 更新批次；若批次由非活跃变为活跃或反之，同步维护房间索引。
func (s *MemoryStore) UpdateBatch(_ context.Context, b *domain.FermentBatch) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	old, exists := s.batches[b.ID]
	if !exists {
		return domain.NewErrorf(domain.ErrCodeNotFound, "批次 %s 不存在", b.ID)
	}
	// 维护房间索引：以新状态为准。
	// 若批次换了发酵间（领域上不允许，但防御处理），清理旧房间索引。
	if old.RoomID != b.RoomID && s.activeByRoom[old.RoomID] == b.ID {
		delete(s.activeByRoom, old.RoomID)
	}
	if b.IsActive() {
		s.activeByRoom[b.RoomID] = b.ID
	} else if s.activeByRoom[b.RoomID] == b.ID {
		delete(s.activeByRoom, b.RoomID)
	}
	s.batches[b.ID] = cloneBatch(b)
	return s.persistAfterWrite()
}

// Get 按 ID 获取批次。
func (s *MemoryStore) GetBatch(_ context.Context, id string) (*domain.FermentBatch, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.batches[id]
	if !ok {
		return nil, domain.NewErrorf(domain.ErrCodeNotFound, "批次 %s 不存在", id)
	}
	return cloneBatch(b), nil
}

// List 返回全部批次（按投料时间倒序）。
func (s *MemoryStore) ListBatches(_ context.Context) ([]*domain.FermentBatch, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*domain.FermentBatch, 0, len(s.batches))
	for _, b := range s.batches {
		out = append(out, cloneBatch(b))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].InputTime.After(out[j].InputTime)
	})
	return out, nil
}

// FindActiveByRoom 返回指定发酵间进行中的批次。
func (s *MemoryStore) FindActiveByRoom(_ context.Context, roomID string) (*domain.FermentBatch, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.activeByRoom[roomID]
	if !ok {
		return nil, nil
	}
	b, ok := s.batches[id]
	if !ok {
		return nil, nil
	}
	return cloneBatch(b), nil
}

// persistAfterWrite 若启用随写持久化，则落盘；失败不阻断主流程但返回错误。
func (s *MemoryStore) persistAfterWrite() error {
	if !s.persistOnWrite || s.persistenceFile == "" {
		return nil
	}
	return s.persistLocked(context.Background())
}
