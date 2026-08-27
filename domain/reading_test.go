package domain

import (
	"testing"
	"time"
)

func TestReadingValidate(t *testing.T) {
	r := &EnvReading{
		BatchID: "b1", Temperature: 30, Humidity: 88, Timestamp: time.Now(),
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("合法读数应通过：%v", err)
	}
	r.Temperature = 70
	if err := r.Validate(); err == nil {
		t.Error("温度越界应校验失败")
	}
	r = &EnvReading{BatchID: "b1", Temperature: 30, Humidity: 101, Timestamp: time.Now()}
	if err := r.Validate(); err == nil {
		t.Error("湿度越界应校验失败")
	}
	r = &EnvReading{BatchID: "", Temperature: 30, Humidity: 88, Timestamp: time.Now()}
	if err := r.Validate(); err == nil {
		t.Error("缺批次应校验失败")
	}
}

func TestReadingMarkDeviation(t *testing.T) {
	c := testCurve()
	r := &EnvReading{Temperature: 30, Humidity: 88}
	r.MarkDeviation(c, 2, 5)
	if r.Deviated {
		t.Error("区间内不应偏离")
	}
	r2 := &EnvReading{Temperature: 20, Humidity: 88}
	r2.MarkDeviation(c, 2, 5)
	if !r2.TempDeviation || !r2.Deviated {
		t.Error("低温应标记温度偏离")
	}
	r3 := &EnvReading{Temperature: 30, Humidity: 60}
	r3.MarkDeviation(c, 2, 5)
	if !r3.HumidityDeviation || !r3.Deviated {
		t.Error("低湿应标记湿度偏离")
	}
	types := r3.DeviationTypes()
	if len(types) != 1 || types[0] != DeviationHumidity {
		t.Errorf("偏离类型列表错误：%v", types)
	}
}
