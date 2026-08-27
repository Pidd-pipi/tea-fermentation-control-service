package service

import (
	"context"
	"sync"
	"testing"
	"time"

)

// TestConcurrentReadingLinkageNoRace 并发提交环境采集时，设备联动状态表必须被锁保护，
// 不得出现 data race / concurrent map read and map write。
func TestConcurrentReadingLinkageNoRace(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-RACE")

	start := make(chan struct{})
	var wg sync.WaitGroup
	const workers = 8
	const rounds = 20
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(n int) {
			defer wg.Done()
			<-start
			for j := 0; j < rounds; j++ {
				_, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
					Temperature: 25 + float64(j%4),
					Humidity:    70 + float64(j%25),
					Timestamp:   time.Now().Add(time.Duration(n*rounds+j) * time.Second),
				})
				if err != nil {
					t.Errorf("worker %d round %d 提交读数失败: %v", n, j, err)
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
}

// TestDeviceStateReleasedOnTerminal 批次经取样判定走到终态后，设备联动状态条目必须释放，
// 否则长期运行内存持续增长。
func TestDeviceStateReleasedOnTerminal(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-LK")

	base := time.Now().UTC().Truncate(time.Second)
	// 温度低于下限，触发加热器联动，写入 deviceState 条目。
	if _, err := svc.Ferment.SubmitReading(ctx, b.ID, SubmitReadingInput{
		Temperature: 25, Humidity: 90, Timestamp: base,
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := svc.Ferment.deviceState[b.ID]; !ok {
		t.Fatalf("采集后应存在该批次的设备联动状态条目")
	}

	// 取样判定适中 -> 批次完成。
	if _, err := svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 3,
		Color:         "红褐明亮",
		Aroma:         "花果香",
		Sampler:       "tester",
		SampledAt:     base.Add(11 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	if _, ok := svc.Ferment.deviceState[b.ID]; ok {
		t.Errorf("批次完成后设备联动状态条目未释放，内存持续增长")
	}
}
