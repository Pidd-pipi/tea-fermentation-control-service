package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := Default()
	if cfg.Port != "8080" {
		t.Errorf("默认端口应为 8080，得到 %s", cfg.Port)
	}
	if cfg.TempDeviationC != 2.0 || cfg.HumidityDeviationRH != 5.0 {
		t.Errorf("默认偏离阈值错误：temp=%.1f hum=%.1f", cfg.TempDeviationC, cfg.HumidityDeviationRH)
	}
	if cfg.SustainedMinutes != 10 || cfg.AlertDedupMinutes != 15 {
		t.Errorf("默认持续/去重窗口错误：%d/%d", cfg.SustainedMinutes, cfg.AlertDedupMinutes)
	}
	if cfg.SamplingSuggestProgress != 80.0 {
		t.Errorf("默认取样提示阈值错误：%.0f", cfg.SamplingSuggestProgress)
	}
}

func TestFromEnvOverrides(t *testing.T) {
	os.Setenv("PORT", "9999")
	os.Setenv("TEMP_DEVIATION_C", "3")
	os.Setenv("ALERT_DEDUP_MINUTES", "30")
	os.Setenv("DATA_FILE", "/tmp/x.json")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("TEMP_DEVIATION_C")
		os.Unsetenv("ALERT_DEDUP_MINUTES")
		os.Unsetenv("DATA_FILE")
	}()

	cfg := FromEnv()
	if cfg.Port != "9999" {
		t.Errorf("PORT 覆盖失败：%s", cfg.Port)
	}
	if cfg.TempDeviationC != 3.0 {
		t.Errorf("TEMP_DEVIATION_C 覆盖失败：%v", cfg.TempDeviationC)
	}
	if cfg.AlertDedupMinutes != 30 {
		t.Errorf("ALERT_DEDUP_MINUTES 覆盖失败：%d", cfg.AlertDedupMinutes)
	}
	if cfg.DataFile != "/tmp/x.json" {
		t.Errorf("DATA_FILE 覆盖失败：%s", cfg.DataFile)
	}
}

func TestNormalize(t *testing.T) {
	cfg := &Config{
		Port:                    "",
		TempDeviationC:          -1,
		HumidityDeviationRH:     0,
		SustainedMinutes:        -5,
		AlertDedupMinutes:       0,
		SamplingSuggestProgress: 200,
		TargetPointsScale:       0,
		DefaultIntervalMinutes:  -1,
	}
	cfg.Normalize()
	if cfg.Port != "8080" || cfg.TempDeviationC != 2.0 || cfg.SustainedMinutes != 10 {
		t.Errorf("Normalize 未恢复默认值：%+v", cfg)
	}
	if cfg.SamplingSuggestProgress != 80.0 || cfg.TargetPointsScale != 100.0 {
		t.Errorf("Normalize 未恢复百分比/缩放默认值：%+v", cfg)
	}
}

func TestServerTimeouts(t *testing.T) {
	cfg := Default()
	if cfg.ServerReadTimeout <= 0 || cfg.ServerWriteTimeout <= 0 {
		t.Errorf("超时配置非法：%v/%v", cfg.ServerReadTimeout, cfg.ServerWriteTimeout)
	}
	if cfg.ServerReadTimeout != 10*time.Second {
		t.Errorf("读超时默认错误：%v", cfg.ServerReadTimeout)
	}
}
