package service

import (
	"context"
	"testing"
	"time"

	"example.com/tea-fermentation-control-service/domain"
)

func TestSampleInsufficientContinues(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-S1")

	res, err := svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 2,
		Color:         "浅黄绿",
		Aroma:         "青草气",
		Sampler:       "张三",
		SampledAt:     time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != domain.VerdictInsufficient {
		t.Errorf("发酵度 2 应判定不足：%s", res.Verdict)
	}
	if res.Batch.Status != domain.BatchStatusFermenting {
		t.Errorf("不足应回发酵中：%s", res.Batch.Status)
	}
	if res.Batch.SamplingAt != nil {
		t.Error("回发酵后应清空取样时间")
	}
}

func TestSampleProperCompletes(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-S2")

	res, err := svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 3,
		Color:         "红褐明亮",
		Aroma:         "花果香浓郁",
		Sampler:       "李四",
		SampledAt:     time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != domain.VerdictProper {
		t.Errorf("发酵度 3 应判定适中：%s", res.Verdict)
	}
	if res.Batch.Status != domain.BatchStatusCompleted {
		t.Errorf("适中应完成批次：%s", res.Batch.Status)
	}
}

func TestSampleOverFermentedForcesDispose(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-S3")

	res, err := svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 5,
		Color:         "暗褐",
		Aroma:         "酸馊味",
		Sampler:       "王五",
		SampledAt:     time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != domain.VerdictOverFermented {
		t.Errorf("发酵度 5 应判定过度：%s", res.Verdict)
	}
	if res.Batch.Status != domain.BatchStatusDisposed {
		t.Errorf("过度只能报废：%s", res.Batch.Status)
	}
	// 报废后不可再取样
	if _, err := svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 1, Color: "x", Aroma: "y", SampledAt: time.Now(),
	}); err == nil {
		t.Error("终态批次取样应失败")
	}
}

func TestSampleValidation(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-S4")

	_, err := svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 9, Color: "x", Aroma: "y", SampledAt: time.Now(),
	})
	if err == nil {
		t.Error("发酵度越界应失败")
	}
	_, err = svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 3, Color: "", Aroma: "y", SampledAt: time.Now(),
	})
	if err == nil {
		t.Error("缺色泽应失败")
	}
}

func TestSampleFlowFromFermentingToSampling(t *testing.T) {
	svc := newTestServices(t)
	ctx := context.Background()
	b := createTestBatch(t, svc, "R-S5")

	// 从 fermenting 直接取样：应先进入 sampling 再判定
	res, err := svc.Samples.RecordSample(ctx, b.ID, RecordSampleInput{
		FermentDegree: 3, Color: "红褐", Aroma: "香", SampledAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Sample.ID == "" {
		t.Error("取样记录应有 ID")
	}
	if res.Batch.Status != domain.BatchStatusCompleted {
		t.Errorf("判定适中后应完成：%s", res.Batch.Status)
	}
}
