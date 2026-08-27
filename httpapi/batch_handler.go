package httpapi

import (
	"net/http"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/service"
)

// BatchHandler 批次相关 REST API。
type BatchHandler struct {
	svc *service.Services
}

// Create 投料创建批次：POST /api/batches。
func (h *BatchHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in service.CreateBatchInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	in.Operator = operator(r)
	b, err := h.svc.Batches.CreateBatch(r.Context(), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeCreated(w, r, b)
}

// List 批次列表：GET /api/batches?limit=&offset=。
func (h *BatchHandler) List(w http.ResponseWriter, r *http.Request) {
	page, err := parsePagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	list, err := h.svc.Batches.ListBatches(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(list, page)
	writeList(w, r, items, total, page)
}

// Get 批次详情：GET /api/batches/{id}。
func (h *BatchHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if id == "" {
		writeError(w, r, domain.NewError(domain.ErrCodeValidation, "缺少批次 id"))
		return
	}
	detail, err := h.svc.Batches.GetBatchDetail(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, detail)
}

// Start 开始发酵：POST /api/batches/{id}/start。
func (h *BatchHandler) Start(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	b, err := h.svc.Batches.StartBatch(r.Context(), id, operator(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, b)
}

// Progress 发酵进度与预测：GET /api/batches/{id}/progress。
func (h *BatchHandler) Progress(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if id == "" {
		writeError(w, r, domain.NewError(domain.ErrCodeValidation, "缺少批次 id"))
		return
	}
	b, err := h.svc.Batches.GetBatch(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	curve, err := h.svc.Curves.GetCurve(r.Context(), b.TargetCurveID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	readings, err := h.svc.Store.ListReadingsByBatch(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var last *domain.EnvReading
	if len(readings) > 0 {
		last = readings[len(readings)-1]
	}
	pred := service.PredictProgress(b, curve, last,
		h.svc.Config.TargetPointsScale, h.svc.Config.SamplingSuggestProgress, h.svc.Now())
	writeOK(w, r, pred)
}

// Complete 完成批次：POST /api/batches/{id}/complete。
func (h *BatchHandler) Complete(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	b, err := h.svc.Batches.CompleteBatch(r.Context(), id, operator(r), in.Note)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, b)
}

// Dispose 报废批次：POST /api/batches/{id}/dispose。
func (h *BatchHandler) Dispose(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	b, err := h.svc.Batches.DisposeBatch(r.Context(), id, operator(r), in.Reason)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, b)
}
