package httpapi

import (
	"context"
	"net/http"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/service"
	"example.com/tea-fermentation-control-service/store"
)

// DashboardHandler 发酵车间总览 REST API。
type DashboardHandler struct {
	svc *service.Services
}

// Get 总览聚合数据：GET /api/dashboard。
func (h *DashboardHandler) Get(w http.ResponseWriter, r *http.Request) {
	if ms, ok := h.svc.Store.(interface {
		BuildDashboard(ctx context.Context) (*store.DashboardSnapshot, error)
	}); ok {
		snap, err := ms.BuildDashboard(r.Context())
		if err != nil {
			writeError(w, r, err)
			return
		}
		writeOK(w, r, snap)
		return
	}
	writeError(w, r, domain.NewError(domain.ErrCodeInternal, "存储实现不支持总览聚合"))
}
