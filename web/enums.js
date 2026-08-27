// 共享枚举/常量：与后端 domain/enums.go、domain/audit.go 保持一致，
// 详见 README「枚举/常量对照表」。

// 批次状态 BatchStatus（后端：domain/enums.go）
export const BATCH_STATUS = Object.freeze({
  INPUT: 'input',
  FERMENTING: 'fermenting',
  SAMPLING: 'sampling',
  COMPLETED: 'completed',
  DISPOSED: 'disposed',
});

export const BATCH_STATUS_HUMAN = Object.freeze({
  input: '已投料',
  fermenting: '发酵中',
  sampling: '取样中',
  completed: '已完成',
  disposed: '已报废',
});

export const ACTIVE_STATUSES = [BATCH_STATUS.INPUT, BATCH_STATUS.FERMENTING, BATCH_STATUS.SAMPLING];

// 判定结论 Verdict（后端：domain/enums.go）
export const VERDICT = Object.freeze({
  INSUFFICIENT: 'insufficient',
  PROPER: 'proper',
  OVER_FERMENTED: 'over_fermented',
});

export const VERDICT_HUMAN = Object.freeze({
  insufficient: '发酵不足',
  proper: '发酵适中',
  over_fermented: '发酵过度',
});

// 发酵度(1~5) -> 判定结论（后端：domain/enums.go DeriveVerdict）
export function deriveVerdict(degree) {
  if (degree <= 2) return VERDICT.INSUFFICIENT;
  if (degree === 3) return VERDICT.PROPER;
  return VERDICT.OVER_FERMENTED;
}

// 偏离类型 DeviationType（后端：domain/enums.go）
export const DEVIATION_TYPE = Object.freeze({
  TEMPERATURE: 'temperature',
  HUMIDITY: 'humidity',
});

export const DEVIATION_TYPE_HUMAN = Object.freeze({
  temperature: '温度',
  humidity: '湿度',
});

// 设备类型 DeviceType（后端：domain/enums.go）
export const DEVICE_TYPE = Object.freeze({
  HEATER: 'heater',
  HUMIDIFIER: 'humidifier',
  VENTILATOR: 'ventilator',
});

export const DEVICE_TYPE_HUMAN = Object.freeze({
  heater: '加热器',
  humidifier: '加湿器',
  ventilator: '通风机',
});

export const DEVICE_ACTION_HUMAN = Object.freeze({
  on: '开启',
  off: '关闭',
  fault: '故障',
  recover: '恢复',
});

// 告警状态 AlertStatus（后端：domain/enums.go）
export const ALERT_STATUS = Object.freeze({
  OPEN: 'open',
  RESOLVED: 'resolved',
});

export const ALERT_STATUS_HUMAN = Object.freeze({
  open: '待处置',
  resolved: '已处置',
});

// 批次运行模式 BatchMode（后端：domain/enums.go）
export const BATCH_MODE_HUMAN = Object.freeze({
  normal: '正常发酵',
  keep_warm: '保温维持',
});

// 审计动作（后端：domain/audit.go）
export const AUDIT_ACTION_HUMAN = Object.freeze({
  'batch.input': '投料',
  'batch.start': '开始发酵',
  'batch.complete': '完成批次',
  'batch.dispose': '报废批次',
  'sample.record': '取样判定',
  'device.linkage': '设备联动',
  'device.fault': '设备故障',
  'device.recover': '设备恢复',
  'alert.generate': '生成告警',
  'alert.resolve': '处置告警',
  'curve.create': '创建曲线',
  'curve.update': '更新曲线',
  'curve.delete': '删除曲线',
  'http.request': 'HTTP 请求',
  'batch.sampling_suggest': '提示取样',
  'reading.submit': '环境采集',
});

export function batchStatusHuman(s) { return BATCH_STATUS_HUMAN[s] || s; }
export function verdictHuman(v) { return VERDICT_HUMAN[v] || v; }
export function deviationHuman(t) { return DEVIATION_TYPE_HUMAN[t] || t; }
export function deviceHuman(d) { return DEVICE_TYPE_HUMAN[d] || d; }
export function deviceActionHuman(a) { return DEVICE_ACTION_HUMAN[a] || a; }
export function alertStatusHuman(s) { return ALERT_STATUS_HUMAN[s] || s; }

// 时间格式化工具
export function fmtTime(iso) {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
}

export function fmtNum(n, digits = 1) {
  if (n === null || n === undefined || Number.isNaN(Number(n))) return '-';
  return Number(n).toFixed(digits);
}
