package domain

import (
	"testing"
	"time"
)

func TestDeriveVerdict(t *testing.T) {
	cases := map[int]Verdict{
		1: VerdictInsufficient,
		2: VerdictInsufficient,
		3: VerdictProper,
		4: VerdictOverFermented,
		5: VerdictOverFermented,
	}
	for degree, want := range cases {
		if got := DeriveVerdict(degree); got != want {
			t.Errorf("DeriveVerdict(%d) = %s, want %s", degree, got, want)
		}
	}
}

func TestSampleValidate(t *testing.T) {
	s := &SampleRecord{
		BatchID: "b1", FermentDegree: 3,
		Color: "红褐", Aroma: "花果香", SampledAt: nowTime(),
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("合法取样应通过：%v", err)
	}
	s.FermentDegree = 0
	if err := s.Validate(); err == nil {
		t.Error("发酵度 0 应校验失败")
	}
	s.FermentDegree = 6
	if err := s.Validate(); err == nil {
		t.Error("发酵度 6 应校验失败")
	}
	s = &SampleRecord{BatchID: "b1", FermentDegree: 3, Color: "", Aroma: "x", SampledAt: nowTime()}
	if err := s.Validate(); err == nil {
		t.Error("色泽为空应校验失败")
	}
}

func TestSampleNextBatchStatus(t *testing.T) {
	insufficient := &SampleRecord{FermentDegree: 2}
	insufficient.DeriveAndSetVerdict()
	if insufficient.NextBatchStatus() != BatchStatusFermenting {
		t.Errorf("不足应回发酵，得到 %s", insufficient.NextBatchStatus())
	}
	proper := &SampleRecord{FermentDegree: 3}
	proper.DeriveAndSetVerdict()
	if proper.NextBatchStatus() != BatchStatusCompleted {
		t.Errorf("适中应完成，得到 %s", proper.NextBatchStatus())
	}
	over := &SampleRecord{FermentDegree: 5}
	over.DeriveAndSetVerdict()
	if over.NextBatchStatus() != BatchStatusDisposed {
		t.Errorf("过度应报废，得到 %s", over.NextBatchStatus())
	}
}

func nowTime() time.Time {
	return time.Now()
}
