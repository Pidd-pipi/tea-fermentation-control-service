package domain

import "testing"

func TestEnumValidity(t *testing.T) {
	if !ValidBatchStatus("fermenting") || ValidBatchStatus("bogus") {
		t.Error("批次状态校验错误")
	}
	if !ValidVerdict("over_fermented") || ValidVerdict("bad") {
		t.Error("判定结论校验错误")
	}
	if !ValidDeviationType("temperature") || ValidDeviationType("x") {
		t.Error("偏离类型校验错误")
	}
	if !ValidDeviceType("heater") || ValidDeviceType("oven") {
		t.Error("设备类型校验错误")
	}
	if !ValidDeviceAction("on") || !ValidDeviceAction("fault") || ValidDeviceAction("x") {
		t.Error("设备动作校验错误")
	}
	if !ValidAlertStatus("open") || ValidAlertStatus("closed") {
		t.Error("告警状态校验错误")
	}
	if !ValidBatchMode("keep_warm") || ValidBatchMode("x") {
		t.Error("批次模式校验错误")
	}
}

func TestStatusHumanNames(t *testing.T) {
	if BatchStatusInput.HumanName() != "已投料" {
		t.Errorf("状态中文名错误：%s", BatchStatusInput.HumanName())
	}
	if VerdictOverFermented.HumanName() != "发酵过度" {
		t.Errorf("判定中文名错误：%s", VerdictOverFermented.HumanName())
	}
	if DeviceHumidifier.HumanName() != "加湿器" {
		t.Errorf("设备中文名错误：%s", DeviceHumidifier.HumanName())
	}
}

func TestParseBatchStatus(t *testing.T) {
	if _, err := ParseBatchStatus("input"); err != nil {
		t.Errorf("解析 input 应成功：%v", err)
	}
	if _, err := ParseBatchStatus("nope"); err == nil {
		t.Error("解析非法状态应失败")
	}
}
