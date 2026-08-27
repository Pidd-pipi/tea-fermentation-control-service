package store

import (
	"context"
	"sort"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// RoomLatest 发酵间最新环境快照。
type RoomLatest struct {
	RoomID            string    `json:"roomId"`
	BatchID           string    `json:"batchId,omitempty"`
	BatchNo           string    `json:"batchNo,omitempty"`
	Temperature       float64   `json:"temperature"`
	Humidity          float64   `json:"humidity"`
	Timestamp         time.Time `json:"timestamp"`
	TempDeviation     bool      `json:"tempDeviation"`
	HumidityDeviation bool      `json:"humidityDeviation"`
	InKeepWarmMode    bool      `json:"inKeepWarmMode"`
}

// DashboardSnapshot 总览页聚合数据。
type DashboardSnapshot struct {
	ActiveBatches   []*domain.FermentBatch   `json:"activeBatches"`
	Rooms           []*RoomLatest            `json:"rooms"`
	OpenAlerts      []*domain.DeviationAlert `json:"openAlerts"`
	CurveCount      int                      `json:"curveCount"`
	SampleCount     int                      `json:"sampleCount"`
	TotalBatchCount int                      `json:"totalBatchCount"`
}

// BuildDashboard 聚合总览页所需数据：
// 进行中批次、各发酵间最新环境、待处置告警、统计信息。
func (s *MemoryStore) BuildDashboard(ctx context.Context) (*DashboardSnapshot, error) {
	batches, err := s.ListBatches(ctx)
	if err != nil {
		return nil, err
	}
	active := make([]*domain.FermentBatch, 0, 4)
	for _, b := range batches {
		if b.IsActive() {
			active = append(active, b)
		}
	}
	sort.Slice(active, func(i, j int) bool { return active[i].InputTime.Before(active[j].InputTime) })

	alerts, err := s.ListAlerts(ctx, AlertFilter{Status: string(domain.AlertStatusOpen)})
	if err != nil {
		return nil, err
	}
	curveCount, err := s.CountCurves(ctx)
	if err != nil {
		return nil, err
	}
	samples, err := s.ListSamples(ctx)
	if err != nil {
		return nil, err
	}

	rooms := s.buildRoomLatest(ctx, active)

	return &DashboardSnapshot{
		ActiveBatches:   active,
		Rooms:           rooms,
		OpenAlerts:      alerts,
		CurveCount:      curveCount,
		SampleCount:     len(samples),
		TotalBatchCount: len(batches),
	}, nil
}

// buildRoomLatest 为每个进行中批次所在的发酵间汇总最新环境快照。
func (s *MemoryStore) buildRoomLatest(ctx context.Context, active []*domain.FermentBatch) []*RoomLatest {
	byRoom := make(map[string]*RoomLatest)
	var order []string
	for _, b := range active {
		if _, ok := byRoom[b.RoomID]; !ok {
			byRoom[b.RoomID] = &RoomLatest{RoomID: b.RoomID}
			order = append(order, b.RoomID)
		}
		last, err := s.LastReadingByBatch(ctx, b.ID)
		if err != nil || last == nil {
			continue
		}
		rl := byRoom[b.RoomID]
		rl.BatchID = b.ID
		rl.BatchNo = b.BatchNo
		rl.Temperature = last.Temperature
		rl.Humidity = last.Humidity
		rl.Timestamp = last.Timestamp
		rl.TempDeviation = last.TempDeviation
		rl.HumidityDeviation = last.HumidityDeviation
		rl.InKeepWarmMode = b.Mode == domain.BatchModeKeepWarm
	}
	out := make([]*RoomLatest, 0, len(order))
	for _, room := range order {
		out = append(out, byRoom[room])
	}
	return out
}
