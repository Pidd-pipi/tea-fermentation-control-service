package httpapi

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/middleware"
	"example.com/tea-fermentation-control-service/service"
)

// Router 组装 HTTP 路由与中间件。
type Router struct {
	Services *service.Services
	WebFS    fs.FS
}

// NewRouter 构造路由实例。
func NewRouter(svc *service.Services, webFS fs.FS) *Router {
	return &Router{Services: svc, WebFS: webFS}
}

// Handler 构建最终 http.Handler（含中间件链）。
func (rt *Router) Handler() http.Handler {
	mux := http.NewServeMux()
	rt.registerAPI(mux)
	rt.registerWeb(mux)

	// 中间件顺序（从外到内）：请求ID -> 访问日志 -> HTTP审计 -> 安全头 -> panic恢复。
	var h http.Handler = mux
	h = middleware.ErrorHandler(h)
	h = middleware.SecurityHeaders(h)
	h = middleware.AccessLog(h)
	audit := middleware.NewAuditLogger(func(ctx context.Context, action, entity, entityID, operator, detail, requestID string) error {
		return rt.Services.Audits.Record(ctx, action, entity, entityID, operator, detail, requestID, "middleware")
	})
	h = audit.Middleware(h)
	h = middleware.RequestID(h)
	return h
}

// registerAPI 注册全部 REST API。
func (rt *Router) registerAPI(mux *http.ServeMux) {
	svc := rt.Services
	health := NewHealthHandler()
	batchH := &BatchHandler{svc: svc}
	readingH := &ReadingHandler{svc: svc}
	curveH := &CurveHandler{svc: svc}
	sampleH := &SampleHandler{svc: svc}
	alertH := &AlertHandler{svc: svc}
	auditH := &AuditHandler{svc: svc}
	dashboardH := &DashboardHandler{svc: svc}

	// 健康检查与就绪检查
	mux.HandleFunc("GET /healthz", health.Healthz)
	mux.HandleFunc("GET /readyz", health.Healthz)
	mux.HandleFunc("GET /api/healthz", health.Healthz)

	// 批次
	mux.HandleFunc("POST /api/batches", batchH.Create)
	mux.HandleFunc("GET /api/batches", batchH.List)
	mux.HandleFunc("GET /api/batches/{id}", batchH.Get)
	mux.HandleFunc("POST /api/batches/{id}/start", batchH.Start)
	mux.HandleFunc("POST /api/batches/{id}/readings", readingH.Submit)
	mux.HandleFunc("GET /api/batches/{id}/readings", readingH.List)
	mux.HandleFunc("GET /api/batches/{id}/progress", batchH.Progress)
	mux.HandleFunc("POST /api/batches/{id}/samples", sampleH.Create)
	mux.HandleFunc("GET /api/batches/{id}/samples", sampleH.List)
	mux.HandleFunc("POST /api/batches/{id}/complete", batchH.Complete)
	mux.HandleFunc("POST /api/batches/{id}/dispose", batchH.Dispose)
	mux.HandleFunc("POST /api/batches/{id}/device-log", readingH.DeviceLog)
	mux.HandleFunc("GET /api/batches/{id}/device-logs", readingH.ListDeviceLogs)
	mux.HandleFunc("POST /api/batches/{id}/device-fault", readingH.DeviceFault)
	mux.HandleFunc("POST /api/batches/{id}/device-recover", readingH.DeviceRecover)

	// 取样/告警/曲线/审计/总览
	mux.HandleFunc("GET /api/samples", sampleH.ListAll)
	mux.HandleFunc("GET /api/alerts", alertH.List)
	mux.HandleFunc("POST /api/alerts/{id}/resolve", alertH.Resolve)
	mux.HandleFunc("GET /api/curves", curveH.List)
	mux.HandleFunc("POST /api/curves", curveH.Create)
	mux.HandleFunc("GET /api/curves/{id}", curveH.Get)
	mux.HandleFunc("PUT /api/curves/{id}", curveH.Update)
	mux.HandleFunc("DELETE /api/curves/{id}", curveH.Delete)
	mux.HandleFunc("GET /api/audit-logs", auditH.List)
	mux.HandleFunc("GET /api/dashboard", dashboardH.Get)
}

// registerWeb 注册前端静态资源。
// go:embed 目录见 web/web.go；所有前端路由回退到 index.html。
func (rt *Router) registerWeb(mux *http.ServeMux) {
	fileServer := http.StripPrefix("/assets/", http.FileServer(http.FS(rt.WebFS)))
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		fileServer.ServeHTTP(w, r)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 未知 API/静态资源路径返回统一 JSON 错误。
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/assets/") {
			middleware.WriteError(w, r, domain.NewErrorf(domain.ErrCodeNotFound, "接口不存在：%s", r.URL.Path))
			return
		}
		// 前端路由（/batches、/batches/{id}、/curves、/sampling、/alerts）回退到 SPA 入口。
		index, err := fs.ReadFile(rt.WebFS, "index.html")
		if err != nil {
			slog.Error("读取内嵌首页失败", "error", err)
			http.Error(w, "index.html missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
}
