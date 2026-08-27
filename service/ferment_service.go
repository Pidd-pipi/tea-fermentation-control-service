package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/store"
)

// FermentService 发酵过程服务：环境采集、有效积分、设备联动、偏离告警。
type FermentService struct {
	store  store.Store
	cfg    *config.Config
	audits *AuditService
	now    func() time.Time

	// deviceState 记录批次内设备当前开关状态（heater/humidifier -> on/off），
	// 用于联动关闭动作的判断。
	mu          sync.Mutex
	deviceState map[string]map[string]string
}

// SubmitReadingInput 环境采集请求参数。
type SubmitReadingInput struct {
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	Timestamp   time.Time `json:"timestamp"`
	Operator    string    `json:"operator"`
}

// SubmitReadingResult 采集结果：记录 + 联动动作 + 新告警 + 进度提示。
type SubmitReadingResult struct {
	Reading        *domain.EnvReading       `json:"reading"`
	Batch          *domain.FermentBatch     `json:"batch"`
	Linkages       []*domain.Linkage        `json:"linkages"`
	NewAlerts      []*domain.DeviationAlert `json:"newAlerts"`
	SamplingNowDue bool                     `json:"samplingNowDue"`
}

// SubmitReading 提交一条环境采集记录，完成：
//  1. 偏离判定（超过 2℃ / 5%RH）；
//  2. 有效积分累计与进度更新；
//  3. 设备联动（温度低于下限 -> 加热开，湿度低于下限 -> 加湿开）；
//  4. 持续偏离 >= 10 分钟生成告警（15 分钟内同类型去重）；
//  5. 进度达 80% 提示取样。
func (s *FermentService) SubmitReading(ctx context.Context, batchID string, in SubmitReadingInput) (*SubmitReadingResult, error) {
	b, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	if b.Status != domain.BatchStatusFermenting && b.Status != domain.BatchStatusSampling {
		return nil, domain.NewErrorf(domain.ErrCodeInvalidState,
			"只有发酵中/取样中的批次可上报环境数据，当前状态 %s", b.Status.HumanName())
	}

	curve, err := s.store.GetCurve(ctx, b.TargetCurveID)
	if err != nil {
		return nil, err
	}

	ts := in.Timestamp
	if ts.IsZero() {
		ts = s.now()
	}
	r := &domain.EnvReading{
		BatchID:     batchID,
		RoomID:      b.RoomID,
		Temperature: in.Temperature,
		Humidity:    in.Humidity,
		Timestamp:   ts.UTC(),
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}

	// 偏离判定
	r.MarkDeviation(curve, s.cfg.TempDeviationC, s.cfg.HumidityDeviationRH)
	r.InKeepWarmMode = b.Mode == domain.BatchModeKeepWarm

	// 间隔分钟：首条记录使用默认间隔，其余使用与上一条的差值。
	last, err := s.store.LastReadingByBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	interval := s.cfg.DefaultIntervalMinutes
	if last != nil {
		interval = r.Timestamp.Sub(last.Timestamp).Minutes()
		if interval < 0 {
			interval = 0
		}
	}
	r.IntervalMinutes = interval

	// 有效积分累计与进度更新
	points := EffectivePoints(r.Temperature, r.Humidity,
		curve.TempWeight, curve.HumidityWeight, interval, s.cfg.TargetPointsScale)
	r.PointsAdded = points
	b.AccumulatedPoints += points
	b.UpdateProgress(b.TargetPoints)

	// 进度达阈值提示取样
	samplingNowDue := false
	if !b.SamplingSuggested && b.SuggestSamplingAt(s.cfg.SamplingSuggestProgress) {
		b.MarkSamplingSuggested()
		samplingNowDue = true
	}

	// 设备联动：温度低于下限开加热，湿度低于下限开加湿。
	linkages := s.decideLinkages(b, curve, r.Temperature, r.Humidity)

	// 生成偏离告警（持续 >= 10 分钟、15 分钟去重）。
	newAlerts, err := s.Alerts().GenerateIfSustained(ctx, b, curve, r)
	if err != nil {
		return nil, err
	}

	// 持久化：先写读数，再更新批次。
	r.ID = s.store.NewID()
	if err := s.store.CreateReading(ctx, r); err != nil {
		return nil, err
	}
	if err := s.store.UpdateBatch(ctx, b); err != nil {
		return nil, err
	}
	for _, l := range linkages {
		_ = s.writeDeviceLog(ctx, l, b)
		_ = s.audits.RecordBatchAction(ctx, domain.ActionDeviceLinkage, b.ID, in.Operator,
			fmt.Sprintf("%s -> %s：%s", l.Device.HumanName(), l.Action, l.Reason), "")
	}
	if samplingNowDue {
		_ = s.audits.RecordBatchAction(ctx, domain.ActionSamplingSuggest, b.ID, in.Operator,
			fmt.Sprintf("批次 %s 进度达 %.0f%%，提示取样", b.BatchNo, s.cfg.SamplingSuggestProgress), "")
	}

	return &SubmitReadingResult{
		Reading:        r,
		Batch:          b,
		Linkages:       linkages,
		NewAlerts:      newAlerts,
		SamplingNowDue: samplingNowDue,
	}, nil
}

// Alerts 返回告警服务（供采集流程复用告警生成逻辑）。
func (s *FermentService) Alerts() *AlertService {
	return &AlertService{store: s.store, cfg: s.cfg, audits: s.audits, now: s.now}
}

// decideLinkages 依据实时温湿度与目标区间决策设备联动动作。
// 规则：温度低于下限 -> 开启加热；湿度低于下限 -> 开启加湿；
// 若设备此前已开启且当前回到区间内 -> 记录关闭动作。
//
// deviceState 是跨请求共享的可变状态，并发提交采集记录时多个 goroutine
// 会同时读写这张 map，必须全程持有 s.mu 保护读写与按需创建内层 map。
func (s *FermentService) decideLinkages(b *domain.FermentBatch, curve *domain.Curve, temp, humidity float64) []*domain.Linkage {
	var out []*domain.Linkage

	s.mu.Lock()
	defer s.mu.Unlock()

	state := s.deviceState[b.ID]
	if state == nil {
		state = make(map[string]string)
		s.deviceState[b.ID] = state
	}

	if l := s.decideDevice(curve, "temp", temp, state); l != nil {
		out = append(out, l)
	}
	if l := s.decideDevice(curve, "humidity", humidity, state); l != nil {
		out = append(out, l)
	}
	return out
}

// forgetBatch 释放批次对应的内存态设备状态。
// 批次进入终态（完成/报废）后不再有采集记录，其 deviceState 条目已无意义，
// 清理可避免长期运行下随历史批次无限增长导致的内存泄漏。由 BatchService /
// SampleService 在批次流转到终态时调用，自身加锁故无需调用方持锁。
func (s *FermentService) forgetBatch(batchID string) {
	s.mu.Lock()
	delete(s.deviceState, batchID)
	s.mu.Unlock()
}

// decideDevice 决策单台设备动作。typ: temp -> heater / humidity -> humidifier。
func (s *FermentService) decideDevice(curve *domain.Curve, typ string, value float64, state map[string]string) *domain.Linkage {
	var device domain.DeviceType
	var below bool
	switch typ {
	case "temp":
		device = domain.DeviceHeater
		below = value < curve.TargetTempMin
	case "humidity":
		device = domain.DeviceHumidifier
		below = value < curve.TargetHumidityMin
	}
	key := string(device)
	current := state[key]
	if below {
		if current != "on" {
			state[key] = "on"
			return &domain.Linkage{
				Device: device,
				Action: domain.DeviceActionOn,
				Reason: fmt.Sprintf("%s低于目标下限 %.1f，自动开启%s",
					typName(typ), lowerBound(curve, typ), device.HumanName()),
			}
		}
	} else {
		if current == "on" {
			state[key] = "off"
			return &domain.Linkage{
				Device: device,
				Action: domain.DeviceActionOff,
				Reason: fmt.Sprintf("%s回到目标区间，自动关闭%s", typName(typ), device.HumanName()),
			}
		}
	}
	return nil
}

func typName(typ string) string {
	if typ == "temp" {
		return "温度"
	}
	return "湿度"
}

func lowerBound(curve *domain.Curve, typ string) float64 {
	if typ == "temp" {
		return curve.TargetTempMin
	}
	return curve.TargetHumidityMin
}

// writeDeviceLog 写设备日志。
func (s *FermentService) writeDeviceLog(ctx context.Context, l *domain.Linkage, b *domain.FermentBatch) error {
	log := &domain.DeviceLog{
		ID:        s.store.NewID(),
		BatchID:   b.ID,
		RoomID:    b.RoomID,
		Device:    l.Device,
		Action:    l.Action,
		Reason:    l.Reason,
		CreatedAt: s.now().UTC(),
	}
	return s.store.CreateDeviceLog(ctx, log)
}

// DeviceFaultInput 设备故障上报参数。
type DeviceFaultInput struct {
	Device   domain.DeviceType `json:"device"`
	Reason   string            `json:"reason"`
	Operator string            `json:"operator"`
}

// ReportDeviceFault 设备故障：批次进入保温维持模式并生成告警。
func (s *FermentService) ReportDeviceFault(ctx context.Context, batchID string, in DeviceFaultInput) (*domain.FermentBatch, error) {
	b, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	if b.IsTerminal() {
		return nil, domain.NewErrorf(domain.ErrCodeInvalidState,
			"批次 %s 已处于终态，设备故障上报无效", b.BatchNo)
	}
	if !domain.ValidDeviceType(string(in.Device)) {
		return nil, domain.NewErrorf(domain.ErrCodeValidation, "非法设备类型 %q", in.Device)
	}
	if in.Reason == "" {
		return nil, domain.NewErrorf(domain.ErrCodeValidation, "故障原因 reason 不能为空")
	}

	b.EnterKeepWarm(in.Reason)
	if err := s.store.UpdateBatch(ctx, b); err != nil {
		return nil, err
	}
	faultLog := &domain.DeviceLog{
		ID:        s.store.NewID(),
		BatchID:   b.ID,
		RoomID:    b.RoomID,
		Device:    in.Device,
		Action:    domain.DeviceActionFault,
		Reason:    in.Reason,
		CreatedAt: s.now().UTC(),
	}
	if err := s.store.CreateDeviceLog(ctx, faultLog); err != nil {
		return nil, err
	}
	alert := domain.NewDeviationAlert(b.ID, b.RoomID, deviationTypeForDevice(in.Device),
		fmt.Sprintf("设备 %s 故障（%s），批次 %s 进入保温维持模式", in.Device.HumanName(), in.Reason, b.BatchNo),
		s.now())
	alert.ID = s.store.NewID()
	if err := s.store.CreateAlert(ctx, alert); err != nil {
		return nil, err
	}
	_ = s.audits.RecordBatchAction(ctx, domain.ActionDeviceFault, b.ID, in.Operator,
		fmt.Sprintf("设备 %s 故障：%s，进入保温维持", in.Device.HumanName(), in.Reason), "")
	return s.store.GetBatch(ctx, batchID)
}

// RecoverDevice 设备恢复：退出保温维持模式。
func (s *FermentService) RecoverDevice(ctx context.Context, batchID string, in DeviceFaultInput) (*domain.FermentBatch, error) {
	b, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	if b.Mode != domain.BatchModeKeepWarm {
		return nil, domain.NewErrorf(domain.ErrCodeInvalidState,
			"批次 %s 未处于保温维持模式，无需恢复", b.BatchNo)
	}
	if !domain.ValidDeviceType(string(in.Device)) {
		return nil, domain.NewErrorf(domain.ErrCodeValidation, "非法设备类型 %q", in.Device)
	}
	b.ExitKeepWarm()
	if err := s.store.UpdateBatch(ctx, b); err != nil {
		return nil, err
	}
	recoverLog := &domain.DeviceLog{
		ID:        s.store.NewID(),
		BatchID:   b.ID,
		RoomID:    b.RoomID,
		Device:    in.Device,
		Action:    domain.DeviceActionRecover,
		Reason:    in.Reason,
		CreatedAt: s.now().UTC(),
	}
	if err := s.store.CreateDeviceLog(ctx, recoverLog); err != nil {
		return nil, err
	}
	_ = s.audits.RecordBatchAction(ctx, domain.ActionDeviceRecover, b.ID, in.Operator,
		fmt.Sprintf("设备 %s 恢复，退出保温维持", in.Device.HumanName()), "")
	return s.store.GetBatch(ctx, batchID)
}

// deviationTypeForDevice 将设备类型映射为告警偏离类型。
func deviationTypeForDevice(d domain.DeviceType) domain.DeviationType {
	if d == domain.DeviceHumidifier {
		return domain.DeviationHumidity
	}
	return domain.DeviationTemperature
}
