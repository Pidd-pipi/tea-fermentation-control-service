package store

import (
	"context"

	"example.com/tea-fermentation-control-service/domain"
)

// Create 保存设备日志。
func (s *MemoryStore) CreateDeviceLog(_ context.Context, l *domain.DeviceLog) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if l.ID == "" {
		return domain.NewError(domain.ErrCodeValidation, "设备日志 ID 不能为空")
	}
	if _, exists := s.devices[l.ID]; exists {
		return domain.NewErrorf(domain.ErrCodeConflict, "设备日志 %s 已存在", l.ID)
	}
	s.devices[l.ID] = cloneDeviceLog(l)
	s.deviceIDsByBatch[l.BatchID] = append(s.deviceIDsByBatch[l.BatchID], l.ID)
	return s.persistAfterWrite()
}

// ListByBatch 返回指定批次设备日志（按时间正序）。
func (s *MemoryStore) ListDeviceLogsByBatch(_ context.Context, batchID string) ([]*domain.DeviceLog, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.deviceIDsByBatch[batchID]
	out := make([]*domain.DeviceLog, 0, len(ids))
	for _, id := range ids {
		l, ok := s.devices[id]
		if ok {
			cp := *l
			out = append(out, &cp)
		}
	}
	return out, nil
}

// List 返回全部设备日志（按时间倒序，最多返回 limit 条）。
func (s *MemoryStore) ListDeviceLogs(_ context.Context) ([]*domain.DeviceLog, error) {
	if err := s.ensureOpen(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*domain.DeviceLog, 0, len(s.devices))
	for _, l := range s.devices {
		cp := *l
		out = append(out, &cp)
	}
	// 按时间倒序
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].CreatedAt.After(out[j-1].CreatedAt); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}
