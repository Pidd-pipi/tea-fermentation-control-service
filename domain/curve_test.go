package domain

import (
	"testing"
)

func testCurve() *Curve {
	return &Curve{
		Name:              "红茶标准曲线",
		TeaType:           "红茶",
		TargetTempMin:     28,
		TargetTempMax:     32,
		TargetHumidityMin: 85,
		TargetHumidityMax: 95,
		TargetDurationMin: 180,
		TargetDurationMax: 300,
		TempWeight:        1.0,
		HumidityWeight:    1.0,
	}
}

func TestCurveValidate(t *testing.T) {
	c := testCurve()
	if err := c.Validate(); err != nil {
		t.Fatalf("合法曲线应通过：%v", err)
	}
	c.TargetTempMin = 40
	c.TargetTempMax = 30
	if err := c.Validate(); err == nil {
		t.Error("温度下限>=上限应校验失败")
	}
	c = testCurve()
	c.TargetHumidityMin = -5
	if err := c.Validate(); err == nil {
		t.Error("湿度越界应校验失败")
	}
	c = testCurve()
	c.TempWeight = 0
	if err := c.Validate(); err == nil {
		t.Error("权重为 0 应校验失败")
	}
}

func TestCurveMids(t *testing.T) {
	c := testCurve()
	if c.TempMid() != 30 || c.HumidityMid() != 90 {
		t.Errorf("区间中点计算错误：temp=%.1f hum=%.1f", c.TempMid(), c.HumidityMid())
	}
	if c.DurationMid() != 240 {
		t.Errorf("时长中点错误：%d", c.DurationMid())
	}
}

func TestComputeTargetPoints(t *testing.T) {
	c := testCurve()
	// 30 * 90 * 1 * 1 * 240 / 100 = 6480
	got := c.ComputeTargetPoints(100)
	if got != 6480 {
		t.Errorf("目标积分应为 6480，得到 %.1f", got)
	}
	// scale 非法时回退 100
	if got := c.ComputeTargetPoints(0); got != 6480 {
		t.Errorf("scale=0 应回退默认：%.1f", got)
	}
}

func TestCurveDeviation(t *testing.T) {
	c := testCurve()
	// 温度阈值 2℃：低于 26 或高于 34 视为偏离
	if c.TempDeviated(30, 2) {
		t.Error("30℃ 不应偏离")
	}
	if !c.TempDeviated(25.9, 2) {
		t.Error("25.9℃ 应偏离（低于 26）")
	}
	if !c.TempDeviated(34.1, 2) {
		t.Error("34.1℃ 应偏离（高于 34）")
	}
	// 湿度阈值 5%RH：低于 80 或高于 100 视为偏离
	if c.HumidityDeviated(88, 5) {
		t.Error("88%RH 不应偏离")
	}
	if !c.HumidityDeviated(79.9, 5) {
		t.Error("79.9%RH 应偏离")
	}
	if !c.InTargetRange(30, 90) {
		t.Error("区间内不应判定偏离")
	}
	if c.InTargetRange(26, 90) {
		t.Error("超出区间应判定不在目标范围")
	}
}
