package httpapi

import (
	"net/http"
	"time"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/service"
)

// ReadingHandler 环境采集与设备相关 REST API。
type ReadingHandler struct {
	svc *service.Services
}

// Submit 环境采集：POST /api/batches/{id}/readings。
func (h *ReadingHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in service.SubmitReadingInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	in.Operator = operator(r)
	// 时间戳缺省时由服务层使用当前时间。
	if in.Timestamp.IsZero() {
		in.Timestamp = time.Time{}
	}
	res, err := h.svc.Ferment.SubmitReading(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, res)
}

// List 批次采集历史：GET /api/batches/{id}/readings?limit=&offset=。
func (h *ReadingHandler) List(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	page, err := parsePagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	readings, err := h.svc.Store.ListReadingsByBatch(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(readings, page)
	writeList(w, r, items, total, page)
}

// DeviceLog 手动写入设备联动日志：POST /api/batches/{id}/device-log。
func (h *ReadingHandler) DeviceLog(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in struct {
		Device domain.DeviceType   `json:"device"`
		Action domain.DeviceAction `json:"action"`
		Reason string              `json:"reason"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	b, err := h.svc.Batches.GetBatch(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !domain.ValidDeviceType(string(in.Device)) {
		writeError(w, r, domain.NewErrorf(domain.ErrCodeValidation, "非法设备类型 %q", in.Device))
		return
	}
	if !domain.ValidDeviceAction(string(in.Action)) {
		writeError(w, r, domain.NewErrorf(domain.ErrCodeValidation, "非法设备动作 %q", in.Action))
		return
	}
	if in.Reason == "" {
		writeError(w, r, domain.NewError(domain.ErrCodeValidation, "设备日志原因 reason 不能为空"))
		return
	}
	log := &domain.DeviceLog{
		ID:        h.svc.Store.NewID(),
		BatchID:   b.ID,
		RoomID:    b.RoomID,
		Device:    in.Device,
		Action:    in.Action,
		Reason:    in.Reason,
		CreatedAt: time.Now().UTC(),
	}
	if err := h.svc.Store.CreateDeviceLog(r.Context(), log); err != nil {
		writeError(w, r, err)
		return
	}
	writeCreated(w, r, log)
}

// ListDeviceLogs 批次设备日志：GET /api/batches/{id}/device-logs?limit=&offset=。
func (h *ReadingHandler) ListDeviceLogs(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	page, err := parsePagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	logs, err := h.svc.Store.ListDeviceLogsByBatch(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(logs, page)
	writeList(w, r, items, total, page)
}

// DeviceFault 设备故障上报：POST /api/batches/{id}/device-fault。
func (h *ReadingHandler) DeviceFault(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in service.DeviceFaultInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	in.Operator = operator(r)
	b, err := h.svc.Ferment.ReportDeviceFault(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, b)
}

// DeviceRecover 设备恢复：POST /api/batches/{id}/device-recover。
func (h *ReadingHandler) DeviceRecover(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in service.DeviceFaultInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	in.Operator = operator(r)
	b, err := h.svc.Ferment.RecoverDevice(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, b)
}
