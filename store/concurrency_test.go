package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"example.com/tea-fermentation-control-service/domain"
)

func TestReadCopiesAreIndependent(t *testing.T) {
	st := NewMemoryStore("", false)
	ctx := context.Background()

	b := &domain.FermentBatch{
		ID: "b1", BatchNo: "B1", RoomID: "R1", TeaGrade: "特级",
		InputAmount: 100, Status: domain.BatchStatusInput,
	}
	if err := st.CreateBatch(ctx, b); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetBatch(ctx, "b1")
	if err != nil {
		t.Fatal(err)
	}
	got.BatchNo = "MUTATED"
	got.Status = domain.BatchStatusCompleted
	again, err := st.GetBatch(ctx, "b1")
	if err != nil {
		t.Fatal(err)
	}
	if again.BatchNo != "B1" || again.Status != domain.BatchStatusInput {
		t.Fatalf("读接口返回内部可变指针：%+v", again)
	}

	alert := domain.NewDeviationAlert("b1", "R1", domain.DeviationTemperature, "temp", st.Now())
	alert.ID = "a1"
	if err := st.CreateAlert(ctx, alert); err != nil {
		t.Fatal(err)
	}
	gotAlert, err := st.GetAlert(ctx, "a1")
	if err != nil {
		t.Fatal(err)
	}
	gotAlert.Status = domain.AlertStatusResolved
	againAlert, err := st.GetAlert(ctx, "a1")
	if err != nil {
		t.Fatal(err)
	}
	if againAlert.Status != domain.AlertStatusOpen {
		t.Fatalf("告警读接口返回内部可变指针：%+v", againAlert)
	}
}

func TestConcurrentPersistAndRead(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "concurrent.json")
	st := NewMemoryStore(file, true)
	ctx := context.Background()

	if _, err := st.SeedDefaultCurves(ctx, 100); err != nil {
		t.Fatal(err)
	}

	const writers = 16
	var wg sync.WaitGroup
	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				r := &domain.EnvReading{
					ID:          st.NewID(),
					BatchID:     fmt.Sprintf("batch-%d", n),
					RoomID:      "R1",
					Temperature: 30,
					Humidity:    90,
					Timestamp:   st.Now(),
				}
				if err := st.CreateReading(ctx, r); err != nil {
					t.Errorf("CreateReading: %v", err)
					return
				}
				_ = st.Persist(ctx)
			}
		}(i)
	}
	wg.Wait()

	if err := st.Close(ctx); err != nil {
		t.Fatal(err)
	}
	st2 := NewMemoryStore(file, false)
	if err := st2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	readings, err := st2.ListReadingsByBatch(ctx, "batch-0")
	if err != nil {
		t.Fatal(err)
	}
	if len(readings) != 10 {
		t.Fatalf("并发持久化回读数量错误：%d", len(readings))
	}
	_ = st2.Close(ctx)
}

func TestCorruptedLoadBacksUpAndStartsEmpty(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(file, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := NewMemoryStore(file, false)
	if err := st.Load(context.Background()); err != nil {
		t.Fatalf("损坏文件应降级为空库而非阻断启动：%v", err)
	}
	if _, err := os.Stat(file + ".bak"); err != nil {
		t.Fatalf("损坏文件应备份为 .bak：%v", err)
	}
	curves, err := st.ListCurves(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(curves) != 0 {
		t.Fatalf("降级启动后应为空库，曲线数=%d", len(curves))
	}
}
