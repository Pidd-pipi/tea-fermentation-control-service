package store

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// snapshot 是落盘数据的顶层结构，包含版本号便于后续迁移。
type snapshot struct {
	Version  int                      `json:"version"`
	SavedAt  time.Time                `json:"savedAt"`
	Batches  []*domain.FermentBatch   `json:"batches"`
	Readings []*domain.EnvReading     `json:"readings"`
	Curves   []*domain.Curve          `json:"curves"`
	Samples  []*domain.SampleRecord   `json:"samples"`
	Devices  []*domain.DeviceLog      `json:"devices"`
	Alerts   []*domain.DeviationAlert `json:"alerts"`
	Audits   []*domain.AuditLog       `json:"audits"`
}

const snapshotVersion = 1

// persistLocked 将数据序列化为 JSON，并通过「临时文件 + fsync + 原子重命名」
// 持久化到磁盘。调用方必须持有 s.mu 的写锁，避免并发写串行化。
func (s *MemoryStore) persistLocked(_ context.Context) error {
	if s.persistenceFile == "" {
		return nil
	}
	snap := s.buildSnapshotLocked()
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return domain.NewError(domain.ErrCodeInternal, "序列化数据失败").WithDetail(err.Error())
	}
	dir := filepath.Dir(s.persistenceFile)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return domain.NewError(domain.ErrCodeInternal, "创建数据目录失败").WithDetail(err.Error())
		}
	}

	base := filepath.Base(s.persistenceFile)
	tmp, err := os.CreateTemp(dir, "."+base+".tmp-*")
	if err != nil {
		return domain.NewError(domain.ErrCodeInternal, "创建临时文件失败").WithDetail(err.Error())
	}
	tmpName := tmp.Name()
	// 无论后续写/Sync/Close/Rename 在哪一步失败，都要清理残留的临时文件，
	// 否则数据目录会堆积大量 .tmp-* 文件且无法自动清除。
	// 成功路径在 Rename 后将 tmpName 置空，defer 即视为已完成、不再删除。
	defer func() {
		if tmpName != "" {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return domain.NewError(domain.ErrCodeInternal, "设置持久化文件权限失败").WithDetail(err.Error())
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return domain.NewError(domain.ErrCodeInternal, "写入临时文件失败").WithDetail(err.Error())
	}
	// 先 fsync 文件，再关闭句柄；最后重命名为目标文件。
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return domain.NewError(domain.ErrCodeInternal, "同步临时文件失败").WithDetail(err.Error())
	}
	if err := tmp.Close(); err != nil {
		return domain.NewError(domain.ErrCodeInternal, "关闭临时文件失败").WithDetail(err.Error())
	}
	if err := os.Rename(tmpName, s.persistenceFile); err != nil {
		return domain.NewError(domain.ErrCodeInternal, "原子替换持久化文件失败").WithDetail(err.Error())
	}
	// Rename 成功：临时文件已不存在，置空以免 defer 误删目标文件。
	tmpName = ""

	// 尽力同步目录，确保 rename 在断电后同样持久。
	if dir == "" {
		dir = "."
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// buildSnapshotLocked 从各 map 构建快照（保持时间序）。
// 此处仅构建顶层切片；各元素在写入前由仓储做深拷贝，避免共享内部指针。
func (s *MemoryStore) buildSnapshotLocked() *snapshot {
	snap := &snapshot{Version: snapshotVersion, SavedAt: time.Now().UTC()}
	for _, b := range s.batches {
		snap.Batches = append(snap.Batches, cloneBatch(b))
	}
	for _, r := range s.readings {
		snap.Readings = append(snap.Readings, cloneReading(r))
	}
	for _, c := range s.curves {
		snap.Curves = append(snap.Curves, cloneCurve(c))
	}
	for _, sm := range s.samples {
		snap.Samples = append(snap.Samples, cloneSample(sm))
	}
	for _, d := range s.devices {
		snap.Devices = append(snap.Devices, cloneDeviceLog(d))
	}
	for _, a := range s.alerts {
		snap.Alerts = append(snap.Alerts, cloneAlert(a))
	}
	for _, a := range s.audits {
		snap.Audits = append(snap.Audits, cloneAuditLog(a))
	}
	return snap
}

// Load 从持久化文件加载数据；文件不存在时视为首次启动（空数据）。
// 若文件存在但 JSON 损坏，则先将损坏文件备份为 .bak（自动加时间戳），
// 降级为空库启动并记录告警日志，保证服务不因历史数据损坏而不可用。
// 加载成功后重建全部索引。
func (s *MemoryStore) Load(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.resetMapsLocked()
	if s.persistenceFile == "" {
		return nil
	}
	data, err := os.ReadFile(s.persistenceFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return domain.NewError(domain.ErrCodeInternal, "读取持久化文件失败").WithDetail(err.Error())
	}
	var snap snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		backup := corruptedBackupPath(s.persistenceFile)
		if renameErr := os.Rename(s.persistenceFile, backup); renameErr != nil {
			return domain.NewError(domain.ErrCodeInternal, "持久化文件损坏且备份失败").WithDetail(err.Error())
		}
		slog.Error("持久化文件损坏，已备份并降级为空库启动",
			"file", s.persistenceFile,
			"backup", backup,
			"error", err,
		)
		return nil
	}

	for _, b := range snap.Batches {
		if b == nil {
			continue
		}
		cp := cloneBatch(b)
		s.batches[cp.ID] = cp
		if cp.IsActive() {
			s.activeByRoom[cp.RoomID] = cp.ID
		}
	}
	for _, r := range snap.Readings {
		if r == nil {
			continue
		}
		cp := cloneReading(r)
		s.readings[cp.ID] = cp
		s.readingIDsByBatch[cp.BatchID] = append(s.readingIDsByBatch[cp.BatchID], cp.ID)
	}
	for _, c := range snap.Curves {
		if c == nil {
			continue
		}
		cp := cloneCurve(c)
		s.curves[cp.ID] = cp
	}
	for _, sm := range snap.Samples {
		if sm == nil {
			continue
		}
		cp := cloneSample(sm)
		s.samples[cp.ID] = cp
		s.sampleIDsByBatch[cp.BatchID] = append(s.sampleIDsByBatch[cp.BatchID], cp.ID)
	}
	for _, d := range snap.Devices {
		if d == nil {
			continue
		}
		cp := cloneDeviceLog(d)
		s.devices[cp.ID] = cp
		s.deviceIDsByBatch[cp.BatchID] = append(s.deviceIDsByBatch[cp.BatchID], cp.ID)
	}
	for _, a := range snap.Alerts {
		if a == nil {
			continue
		}
		cp := cloneAlert(a)
		s.alerts[cp.ID] = cp
		s.recentAlertByBatchType[cp.BatchID+"|"+string(cp.Type)] = cp.ID
	}
	for _, a := range snap.Audits {
		if a == nil {
			continue
		}
		cp := cloneAuditLog(a)
		s.audits[cp.ID] = cp
	}
	return nil
}

// corruptedBackupPath 生成损坏文件的备份路径，避免覆盖既有备份。
func corruptedBackupPath(file string) string {
	candidate := file + ".bak"
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	return fmt.Sprintf("%s.bak.%s", file, time.Now().UTC().Format("20060102T150405"))
}

// resetMapsLocked 重置全部数据与索引为空库。调用方须持有写锁。
func (s *MemoryStore) resetMapsLocked() {
	s.batches = make(map[string]*domain.FermentBatch)
	s.readings = make(map[string]*domain.EnvReading)
	s.curves = make(map[string]*domain.Curve)
	s.samples = make(map[string]*domain.SampleRecord)
	s.devices = make(map[string]*domain.DeviceLog)
	s.alerts = make(map[string]*domain.DeviationAlert)
	s.audits = make(map[string]*domain.AuditLog)
	s.activeByRoom = make(map[string]string)
	s.readingIDsByBatch = make(map[string][]string)
	s.sampleIDsByBatch = make(map[string][]string)
	s.deviceIDsByBatch = make(map[string][]string)
	s.recentAlertByBatchType = make(map[string]string)
}
