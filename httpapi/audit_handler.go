package httpapi

import (
	"net/http"

	"example.com/tea-fermentation-control-service/service"
)

// AuditHandler 操作审计日志 REST API。
type AuditHandler struct {
	svc *service.Services
}

// List 审计日志列表：GET /api/audit-logs?limit=&offset=。
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	page, err := parsePagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	// 仓储的 ListAuditLogs(0, 0) 返回全量倒序日志，用于准确计算 total。
	list, err := h.svc.Store.ListAuditLogs(r.Context(), 0, 0)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(list, page)
	writeList(w, r, items, total, page)
}
