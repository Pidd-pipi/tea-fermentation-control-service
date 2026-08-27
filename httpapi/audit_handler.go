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
	// 经服务层做一次分页后，又在 handler 二次切片，导致翻页错位。
	list, err := h.svc.Audits.List(r.Context(), page.Limit, page.Offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(list, page)
	writeList(w, r, items, total, page)
}
