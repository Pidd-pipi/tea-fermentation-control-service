package store

import (
	"context"
	"testing"

	"example.com/tea-fermentation-control-service/domain"
)

// TestReadingListScratchNoPollution 连续查询不同批次的读数列表，结果必须互不污染。
func TestReadingListScratchNoPollution(t *testing.T) {
	st := NewMemoryStore("", false)
	ctx := context.Background()
	for i, batch := range []string{"B-A", "B-B"} {
		for j := 0; j < 3; j++ {
			r := &domain.EnvReading{
				ID: st.NewID(), BatchID: batch, RoomID: "R1",
				Temperature: 30, Humidity: 90, Timestamp: st.Now(),
			}
			if err := st.CreateReading(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		_ = i
	}

	first, err := st.ListReadingsByBatch(ctx, "B-A")
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 3 {
		t.Fatalf("批次 B-A 应有 3 条读数，得到 %d", len(first))
	}
	// 查询另一个批次，不应覆盖上一个查询的结果。
	second, err := st.ListReadingsByBatch(ctx, "B-B")
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 3 {
		t.Fatalf("批次 B-B 应有 3 条读数，得到 %d", len(second))
	}
	for i, r := range first {
		if r.BatchID != "B-A" {
			t.Fatalf("第一个查询结果被污染：index=%d batch=%s", i, r.BatchID)
		}
	}
}

// TestSampleListScratchNoPollution 连续查询不同批次的取样列表，结果必须互不污染。
func TestSampleListScratchNoPollution(t *testing.T) {
	st := NewMemoryStore("", false)
	ctx := context.Background()
	for _, batch := range []string{"S-A", "S-B"} {
		for j := 0; j < 2; j++ {
			sm := &domain.SampleRecord{
				ID: st.NewID(), BatchID: batch, FermentDegree: 3,
				Color: "红褐", Aroma: "花果香", Sampler: "tester", SampledAt: st.Now(),
			}
			if err := st.CreateSample(ctx, sm); err != nil {
				t.Fatal(err)
			}
		}
	}

	first, err := st.ListSamplesByBatch(ctx, "S-A")
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 {
		t.Fatalf("批次 S-A 应有 2 条取样，得到 %d", len(first))
	}
	if _, err := st.ListSamplesByBatch(ctx, "S-B"); err != nil {
		t.Fatal(err)
	}
	for i, sm := range first {
		if sm.BatchID != "S-A" {
			t.Fatalf("第一个取样查询结果被污染：index=%d batch=%s", i, sm.BatchID)
		}
	}
}
