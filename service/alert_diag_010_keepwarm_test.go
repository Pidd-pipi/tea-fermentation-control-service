package service

import (
	"context"
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

// TestKeepWarmDeviationNoAlert 保温维持期间（设备故障）偏离属于预期，不应生成告警。
func TestKeepWarmDeviationNoAlert(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-AL5")

	if _, err := svc.Ferment.ReportDeviceFault(ctx, b.ID, DeviceFaultInput{
		Device: domain.DeviceHumidifier, Reason: "加湿器故障", Operator: "tester",
	}); err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC().Truncate(time.Second)
	submit(t, svc, b.ID, 25, 90, base)
	submit(t, svc, b.ID, 25, 90, base.Add(5*time.Minute))
	res := submit(t, svc, b.ID, 25, 90, base.Add(11*time.Minute))
	if len(res.NewAlerts) != 0 {
		t.Fatalf("保温维持期间偏离不应生成告警，得到 %d 条", len(res.NewAlerts))
	}
}
