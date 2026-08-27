package httpapi

import (
	"net/http"
	"time"
)

// HealthStatus 健康检查响应。
type HealthStatus struct {
	Status    string    `json:"status"`
	Service   string    `json:"service"`
	Time      time.Time `json:"time"`
	UptimeSec int64     `json:"uptimeSec"`
}

// HealthHandler 健康检查处理器。
type HealthHandler struct {
	startedAt time.Time
}

// NewHealthHandler 构造健康检查处理器。
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{startedAt: time.Now()}
}

// Healthz 处理 GET /healthz 与 GET /api/healthz。
func (h *HealthHandler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeOK(w, r, HealthStatus{
		Status:    "ok",
		Service:   "tea-fermentation-control-service",
		Time:      time.Now().UTC(),
		UptimeSec: int64(time.Since(h.startedAt).Seconds()),
	})
}
