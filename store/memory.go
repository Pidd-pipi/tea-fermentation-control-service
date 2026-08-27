package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// MemoryStore 内存仓储：全部数据保存在 map 中，由 RWMutex 保护。
// 支持通过 JSON 文件持久化到磁盘（可选）。
type MemoryStore struct {
	mu sync.RWMutex

	batches  map[string]*domain.FermentBatch
	readings map[string]*domain.EnvReading
	curves   map[string]*domain.Curve
	samples  map[string]*domain.SampleRecord
	devices  map[string]*domain.DeviceLog
	alerts   map[string]*domain.DeviationAlert
	audits   map[string]*domain.AuditLog

	// 索引：roomID -> 进行中批次
	activeByRoom map[string]string
	// 索引：batchID -> 读数 id 列表（保持时间序）
	readingIDsByBatch map[string][]string
	// 索引：batchID -> 取样 id 列表
	sampleIDsByBatch map[string][]string
	// 索引：batchID -> 设备日志 id 列表
	deviceIDsByBatch map[string][]string
	// 索引：batchID+type -> 最近告警 id
	recentAlertByBatchType map[string]string

	persistenceFile string
	persistOnWrite  bool
	now             func() time.Time
	seq             uint64
	closed          bool
}

// NewMemoryStore 创建内存仓储。
// persistFile 为空串表示纯内存（不落盘）。
func NewMemoryStore(persistFile string, persistOnWrite bool) *MemoryStore {
	s := &MemoryStore{
		batches:                make(map[string]*domain.FermentBatch),
		readings:               make(map[string]*domain.EnvReading),
		curves:                 make(map[string]*domain.Curve),
		samples:                make(map[string]*domain.SampleRecord),
		devices:                make(map[string]*domain.DeviceLog),
		alerts:                 make(map[string]*domain.DeviationAlert),
		audits:                 make(map[string]*domain.AuditLog),
		activeByRoom:           make(map[string]string),
		readingIDsByBatch:      make(map[string][]string),
		sampleIDsByBatch:       make(map[string][]string),
		deviceIDsByBatch:       make(map[string][]string),
		recentAlertByBatchType: make(map[string]string),
		persistenceFile:        persistFile,
		persistOnWrite:         persistOnWrite,
		now:                    time.Now,
	}
	return s
}

// SetPersistenceFile 设置持久化文件路径；空串表示不落盘。
func (s *MemoryStore) SetPersistenceFile(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.persistenceFile = path
}

// Now 返回仓储当前时间（便于测试替换时钟）。
func (s *MemoryStore) Now() time.Time {
	s.mu.RLock()
	fn := s.now
	s.mu.RUnlock()
	return fn().UTC()
}

// SetClock 替换时间函数（测试用）。
func (s *MemoryStore) SetClock(fn func() time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fn != nil {
		s.now = fn
	}
}

// NewID 生成全局唯一 ID：时间戳 + 随机字节（hex 编码）。
func (s *MemoryStore) NewID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	s.mu.Lock()
	s.seq++
	seq := s.seq
	s.mu.Unlock()
	return fmt.Sprintf("%s-%d-%s",
		time.Now().UTC().Format("20060102T150405"), seq, hex.EncodeToString(buf)[:8])
}

// Persist 将全部数据写入持久化文件。使用写锁串行化快照与落盘，
// 避免多个并发 Persist/写操作产生交叉覆盖或共享指针竞态。
func (s *MemoryStore) Persist(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.persistLocked(ctx)
}

// Close 关闭仓储；若启用持久化则执行一次最终落盘。
func (s *MemoryStore) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if s.persistenceFile == "" || !s.persistOnWrite {
		return nil
	}
	return s.persistLocked(ctx)
}

// ensureOpen 检查仓储是否已关闭。
func (s *MemoryStore) ensureOpen() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return domain.NewError(domain.ErrCodeInternal, "仓储已关闭")
	}
	return nil
}
