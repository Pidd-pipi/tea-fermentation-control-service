// tea-fermentation-control-service 茶叶发酵工艺曲线控制服务。
// Go 后端 + go:embed 原生前端（HTML/CSS/JS，无外部 CDN）。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"example.com/tea-fermentation-control-service/config"
	"example.com/tea-fermentation-control-service/httpapi"
	"example.com/tea-fermentation-control-service/service"
	"example.com/tea-fermentation-control-service/store"
	"example.com/tea-fermentation-control-service/web"
)

func main() {
	cfg := config.FromEnv()
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		slog.Error("配置校验失败", "error", err)
		os.Exit(1)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: config.ParseLogLevel(cfg.LogLevel),
	})))
	slog.Info("加载配置", "config", cfg.Description(), "logLevel", cfg.LogLevel)

	// 初始化内存仓储（可选 JSON 文件持久化）。
	st := store.NewMemoryStore(cfg.DataFile, cfg.PersistOnWrite)
	ctx := context.Background()
	if err := st.Load(ctx); err != nil {
		slog.Error("加载持久化数据失败", "error", err)
		os.Exit(1)
	}
	if cfg.SeedCurves {
		n, err := st.SeedDefaultCurves(ctx, cfg.TargetPointsScale)
		if err != nil {
			slog.Error("写入默认工艺曲线失败", "error", err)
			os.Exit(1)
		}
		if n > 0 {
			slog.Info("已写入默认工艺曲线", "count", n)
		}
	}
	defer func() {
		if err := st.Close(ctx); err != nil {
			slog.Error("仓储关闭失败", "error", err)
		}
	}()

	svc := service.NewServices(st, cfg)
	router := httpapi.NewRouter(svc, web.Files)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.Handler(),
		ReadTimeout:       cfg.ServerReadTimeout,
		ReadHeaderTimeout: cfg.ServerReadHeaderTimeout,
		WriteTimeout:      cfg.ServerWriteTimeout,
		IdleTimeout:       cfg.ServerIdleTimeout,
	}

	// 优雅停机。
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		slog.Info("收到退出信号，正在优雅停机")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("优雅停机失败", "error", err)
		}
	}()

	slog.Info("服务启动", "addr", ":"+cfg.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("服务启动失败", "error", err)
		os.Exit(1)
	}
	slog.Info("服务已退出")
}
