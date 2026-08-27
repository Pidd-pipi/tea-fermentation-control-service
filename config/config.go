// Package config 集中管理服务的运行配置与领域规则阈值。
// 偏离阈值、积分权重、告警去重窗口等关键参数均在此定义，
// 支持通过环境变量覆盖，便于测试与部署调参。
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 保存服务运行所需的全部配置项。
type Config struct {
	// Port HTTP 监听端口，默认 8080，可用 PORT 环境变量覆盖。
	Port string
	// DataFile JSON 持久化文件路径；为空表示仅使用内存仓储（不落盘）。
	DataFile string
	// TempDeviationC 温度偏离阈值（摄氏度），实时温度超出目标区间该值即视为偏离。
	TempDeviationC float64
	// HumidityDeviationRH 湿度偏离阈值（%RH）。
	HumidityDeviationRH float64
	// SustainedMinutes 偏离需持续的最小时长（分钟），达到后才会生成告警。
	SustainedMinutes int
	// AlertDedupMinutes 同批次同类型告警的去重窗口（分钟）。
	AlertDedupMinutes int
	// SamplingSuggestProgress 进度达到该百分比时提示取样（%）。
	SamplingSuggestProgress float64
	// TargetPointsScale 有效积分计算的缩放系数。
	TargetPointsScale float64
	// DefaultIntervalMinutes 首条采集记录默认折算的间隔分钟数。
	DefaultIntervalMinutes float64
	// PersistOnWrite 每次变更后是否立即写盘。
	PersistOnWrite bool
	// SeedCurves 启动时是否写入默认工艺曲线（仅当曲线库为空时）。
	SeedCurves bool
	// ServerReadTimeout 服务端读超时。
	ServerReadTimeout time.Duration
	// ServerReadHeaderTimeout 读取请求头超时。
	ServerReadHeaderTimeout time.Duration
	// ServerWriteTimeout 服务端写超时。
	ServerWriteTimeout time.Duration
	// ServerIdleTimeout 空闲连接超时。
	ServerIdleTimeout time.Duration
	// ShutdownTimeout 优雅停机等待超时。
	ShutdownTimeout time.Duration
	// LogLevel 结构化日志级别：debug / info / warn / error。
	LogLevel string
}

// Default 返回带默认值的配置。
func Default() *Config {
	return &Config{
		Port:                    "8080",
		DataFile:                "data/fermentation_data.json",
		TempDeviationC:          2.0,
		HumidityDeviationRH:     5.0,
		SustainedMinutes:        10,
		AlertDedupMinutes:       15,
		SamplingSuggestProgress: 80.0,
		TargetPointsScale:       100.0,
		DefaultIntervalMinutes:  5.0,
		PersistOnWrite:          true,
		SeedCurves:              true,
		ServerReadTimeout:       10 * time.Second,
		ServerReadHeaderTimeout: 5 * time.Second,
		ServerWriteTimeout:      15 * time.Second,
		ServerIdleTimeout:       60 * time.Second,
		ShutdownTimeout:         5 * time.Second,
		LogLevel:                "info",
	}
}

// FromEnv 基于默认配置读取环境变量并覆盖对应字段。
// 支持：PORT、DATA_FILE、TEMP_DEVIATION_C、HUMIDITY_DEVIATION_RH、
// SUSTAINED_MINUTES、ALERT_DEDUP_MINUTES、SAMPLING_SUGGEST_PROGRESS、
// TARGET_POINTS_SCALE、DEFAULT_INTERVAL_MINUTES、LOG_LEVEL 以及各 HTTP 超时。
func FromEnv() *Config {
	cfg := Default()

	if v := os.Getenv("PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("DATA_FILE"); v != "" {
		cfg.DataFile = v
	}
	cfg.TempDeviationC = envFloat("TEMP_DEVIATION_C", cfg.TempDeviationC)
	cfg.HumidityDeviationRH = envFloat("HUMIDITY_DEVIATION_RH", cfg.HumidityDeviationRH)
	cfg.SustainedMinutes = envInt("SUSTAINED_MINUTES", cfg.SustainedMinutes)
	cfg.AlertDedupMinutes = envInt("ALERT_DEDUP_MINUTES", cfg.AlertDedupMinutes)
	cfg.SamplingSuggestProgress = envFloat("SAMPLING_SUGGEST_PROGRESS", cfg.SamplingSuggestProgress)
	cfg.TargetPointsScale = envFloat("TARGET_POINTS_SCALE", cfg.TargetPointsScale)
	cfg.DefaultIntervalMinutes = envFloat("DEFAULT_INTERVAL_MINUTES", cfg.DefaultIntervalMinutes)
	cfg.LogLevel = strings.ToLower(strings.TrimSpace(envString("LOG_LEVEL", cfg.LogLevel)))
	cfg.ServerReadTimeout = envDuration("SERVER_READ_TIMEOUT", cfg.ServerReadTimeout)
	cfg.ServerReadHeaderTimeout = envDuration("SERVER_READ_HEADER_TIMEOUT", cfg.ServerReadHeaderTimeout)
	cfg.ServerWriteTimeout = envDuration("SERVER_WRITE_TIMEOUT", cfg.ServerWriteTimeout)
	cfg.ServerIdleTimeout = envDuration("SERVER_IDLE_TIMEOUT", cfg.ServerIdleTimeout)
	cfg.ShutdownTimeout = envDuration("SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout)
	return cfg
}

// Normalize 对配置做合法性归一化，避免非法阈值导致运行期错误。
func (c *Config) Normalize() {
	if c.Port == "" {
		c.Port = "8080"
	}
	if c.TempDeviationC <= 0 {
		c.TempDeviationC = 2.0
	}
	if c.HumidityDeviationRH <= 0 {
		c.HumidityDeviationRH = 5.0
	}
	if c.SustainedMinutes <= 0 {
		c.SustainedMinutes = 10
	}
	if c.AlertDedupMinutes <= 0 {
		c.AlertDedupMinutes = 15
	}
	if c.SamplingSuggestProgress <= 0 || c.SamplingSuggestProgress > 100 {
		c.SamplingSuggestProgress = 80.0
	}
	if c.TargetPointsScale <= 0 {
		c.TargetPointsScale = 100.0
	}
	if c.DefaultIntervalMinutes <= 0 {
		c.DefaultIntervalMinutes = 5.0
	}
}

// Description 返回便于日志打印的配置摘要。
func (c *Config) Description() string {
	var sb strings.Builder
	sb.WriteString("port=" + c.Port)
	sb.WriteString(", dataFile=" + c.DataFile)
	sb.WriteString(", tempDeviationC=" + strconv.FormatFloat(c.TempDeviationC, 'f', 1, 64))
	sb.WriteString(", humidityDeviationRH=" + strconv.FormatFloat(c.HumidityDeviationRH, 'f', 1, 64))
	sb.WriteString(", sustainedMinutes=" + strconv.Itoa(c.SustainedMinutes))
	sb.WriteString(", alertDedupMinutes=" + strconv.Itoa(c.AlertDedupMinutes))
	sb.WriteString(", samplingSuggestProgress=" + strconv.FormatFloat(c.SamplingSuggestProgress, 'f', 0, 64))
	return sb.String()
}

func envFloat(key string, def float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

func envString(key string, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func envDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}

// Validate 校验配置合法性。建议在 Normalize 之后调用。
func (c *Config) Validate() error {
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("PORT 必须是 1~65535 的整数，当前值 %q", c.Port)
	}
	if c.TempDeviationC <= 0 || c.HumidityDeviationRH <= 0 ||
		c.SustainedMinutes <= 0 || c.AlertDedupMinutes <= 0 ||
		c.SamplingSuggestProgress <= 0 || c.SamplingSuggestProgress > 100 ||
		c.TargetPointsScale <= 0 || c.DefaultIntervalMinutes <= 0 {
		return fmt.Errorf("阈值/积分配置必须为正数，且取样提示进度在 1~100 之间")
	}
	if c.ServerReadTimeout <= 0 || c.ServerReadHeaderTimeout <= 0 ||
		c.ServerWriteTimeout <= 0 || c.ServerIdleTimeout <= 0 || c.ShutdownTimeout <= 0 {
		return fmt.Errorf("HTTP 超时与停机超时必须为正数")
	}
	if _, ok := parseLogLevel(c.LogLevel); !ok {
		return fmt.Errorf("LOG_LEVEL 仅支持 debug/info/warn/error，当前值 %q", c.LogLevel)
	}
	return nil
}

// ParseLogLevel 将字符串转换为 slog.Level；非法值回退为 Info。
func ParseLogLevel(s string) slog.Level {
	lvl, _ := parseLogLevel(s)
	return lvl
}

func parseLogLevel(s string) (slog.Level, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug, true
	case "info", "":
		return slog.LevelInfo, true
	case "warn", "warning":
		return slog.LevelWarn, true
	case "error":
		return slog.LevelError, true
	default:
		return slog.LevelInfo, false
	}
}
