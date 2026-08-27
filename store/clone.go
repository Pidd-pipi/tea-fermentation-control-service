package store

import (
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// cloneBatch 深拷贝批次，避免外部修改污染仓储内数据。
func cloneBatch(b *domain.FermentBatch) *domain.FermentBatch {
	if b == nil {
		return nil
	}
	c := *b
	c.StartedAt = cloneTime(b.StartedAt)
	c.SamplingAt = cloneTime(b.SamplingAt)
	c.CompletedAt = cloneTime(b.CompletedAt)
	c.DisposedAt = cloneTime(b.DisposedAt)
	return &c
}

// cloneReading 深拷贝环境采集记录。
func cloneReading(r *domain.EnvReading) *domain.EnvReading {
	if r == nil {
		return nil
	}
	c := *r
	return &c
}

// cloneCurve 深拷贝工艺曲线。
func cloneCurve(c *domain.Curve) *domain.Curve {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}

// cloneSample 深拷贝取样记录。
func cloneSample(s *domain.SampleRecord) *domain.SampleRecord {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}

// cloneDeviceLog 深拷贝设备日志。
func cloneDeviceLog(d *domain.DeviceLog) *domain.DeviceLog {
	if d == nil {
		return nil
	}
	cp := *d
	return &cp
}

// cloneAlert 深拷贝偏离告警。
func cloneAlert(a *domain.DeviationAlert) *domain.DeviationAlert {
	if a == nil {
		return nil
	}
	cp := *a
	cp.ResolvedAt = cloneTime(a.ResolvedAt)
	return &cp
}

// cloneAuditLog 深拷贝审计日志。
func cloneAuditLog(a *domain.AuditLog) *domain.AuditLog {
	if a == nil {
		return nil
	}
	cp := *a
	return &cp
}

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := *t
	return &v
}
