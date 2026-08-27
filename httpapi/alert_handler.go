package httpapi

import (
	"net/http"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/service"
	"example.com/tea-fermentation-control-service/store"
)

// AlertHandler 偏离告警 REST API。
type AlertHandler struct {
	svc *service.Services
}

// List 告警列表：GET /api/alerts?batchId=&status=&limit=&offset=。
func (h *AlertHandler) List(w http.ResponseWriter, r *http.Request) {
	page, err := parsePagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	filter := store.AlertFilter{
		BatchID: queryParam(r, "batchId"),
		Status:  queryParam(r, "status"),
	}
	list, err := h.svc.Alerts.ListAlerts(r.Context(), filter)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(list, page)
	writeList(w, r, items, total, page)
}

// Resolve 处置告警：POST /api/alerts/{id}/resolve。
func (h *AlertHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	id, err := requirePathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in struct {
		Resolution string `json:"resolution"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	if in.Resolution == "" {
		writeError(w, r, domain.NewError(domain.ErrCodeValidation, "处置说明 resolution 不能为空"))
		return
	}
	a, err := h.svc.Alerts.ResolveAlert(r.Context(), id, in.Resolution, operator(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, a)
}
