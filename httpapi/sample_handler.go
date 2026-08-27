package httpapi

import (
	"example.com/tea-fermentation-control-service/service"
	"net/http"
)

// SampleHandler 取样判定 REST API。
type SampleHandler struct {
	svc *service.Services
}

// Create 取样判定：POST /api/batches/{id}/samples。
func (h *SampleHandler) Create(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in service.RecordSampleInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	if in.Sampler == "" {
		in.Sampler = operator(r)
	}
	res, err := h.svc.Samples.RecordSample(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeCreated(w, r, res)
}

// List 批次取样记录：GET /api/batches/{id}/samples?limit=&offset=。
func (h *SampleHandler) List(w http.ResponseWriter, r *http.Request) {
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
	list, err := h.svc.Samples.ListSamples(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(list, page)
	writeList(w, r, items, total, page)
}

// ListAll 全部取样记录：GET /api/samples?limit=&offset=。
func (h *SampleHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	page, err := parsePagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	list, err := h.svc.Samples.ListAllSamples(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(list, page)
	writeList(w, r, items, total, page)
}
