// 前端 API 层：封装后端 REST 接口调用与统一响应解包。
// 所有请求均携带 X-Request-Id（trace id）与 X-Operator（操作人）。
// 注意：HTTP 头只能包含 ISO-8859-1 字符，操作人中文名会做 ASCII 化后再发送。

let operator = localStorage.getItem('tc.operator') || 'operator';

export function setOperator(name) {
  operator = name || '现场操作员';
  localStorage.setItem('tc.operator', operator);
}

export function getOperator() {
  return operator;
}

function requestId() {
  const buf = new Uint8Array(16);
  crypto.getRandomValues(buf);
  return Array.from(buf, (b) => b.toString(16).padStart(2, '0')).join('');
}

// headerSafe 将操作人名称转为 HTTP 头可用的 ASCII 形式（非 latin1 字符替换为 _）。
function headerSafe(v) {
  return String(v || '').replace(/[^\x20-\x7E\x80-\xFF]/g, '_') || 'anonymous';
}

// request 执行一次 fetch 并解包统一响应格式 {code, message, data, requestId}。
async function request(path, options = {}) {
  const headers = {
    'Content-Type': 'application/json',
    'X-Request-Id': requestId(),
    'X-Operator': headerSafe(operator),
    ...(options.headers || {}),
  };
  const res = await fetch(path, { ...options, headers });
  let body = null;
  try {
    body = await res.json();
  } catch (e) {
    body = null;
  }
  if (!res.ok) {
    const msg = (body && (body.message || body.detail)) || `请求失败 (${res.status})`;
    const err = new Error(msg);
    err.code = body && body.code;
    err.status = res.status;
    err.requestId = body && body.requestId;
    throw err;
  }
  return body && body.data !== undefined ? body.data : body;
}

function get(path) { return request(path); }

function post(path, data) {
  return request(path, { method: 'POST', body: JSON.stringify(data || {}) });
}

function put(path, data) {
  return request(path, { method: 'PUT', body: JSON.stringify(data || {}) });
}

function del(path) {
  return request(path, { method: 'DELETE' });
}

// Api 聚合全部后端接口，与 httpapi/router.go 注册的路由一一对应。
export const Api = {
  // 健康检查
  healthz: () => get('/api/healthz'),
  // 总览
  dashboard: () => get('/api/dashboard'),
  // 批次
  createBatch: (data) => post('/api/batches', data),
  listBatches: () => get('/api/batches'),
  getBatchDetail: (id) => get(`/api/batches/${id}`),
  startBatch: (id) => post(`/api/batches/${id}/start`),
  completeBatch: (id, note) => post(`/api/batches/${id}/complete`, { note }),
  disposeBatch: (id, reason) => post(`/api/batches/${id}/dispose`, { reason }),
  progress: (id) => get(`/api/batches/${id}/progress`),
  // 环境采集
  submitReading: (id, data) => post(`/api/batches/${id}/readings`, data),
  listReadings: (id) => get(`/api/batches/${id}/readings`),
  deviceLog: (id, data) => post(`/api/batches/${id}/device-log`, data),
  listDeviceLogs: (id) => get(`/api/batches/${id}/device-logs`),
  deviceFault: (id, data) => post(`/api/batches/${id}/device-fault`, data),
  deviceRecover: (id, data) => post(`/api/batches/${id}/device-recover`, data),
  // 取样
  createSample: (id, data) => post(`/api/batches/${id}/samples`, data),
  listSamples: (id) => get(`/api/batches/${id}/samples`),
  listAllSamples: () => get('/api/samples'),
  // 告警
  listAlerts: (params = {}) => {
    const qs = new URLSearchParams();
    if (params.batchId) qs.set('batchId', params.batchId);
    if (params.status) qs.set('status', params.status);
    const q = qs.toString();
    return get(`/api/alerts${q ? `?${q}` : ''}`);
  },
  resolveAlert: (id, resolution) => post(`/api/alerts/${id}/resolve`, { resolution }),
  // 曲线
  listCurves: () => get('/api/curves'),
  getCurve: (id) => get(`/api/curves/${id}`),
  createCurve: (data) => post('/api/curves', data),
  updateCurve: (id, data) => put(`/api/curves/${id}`, data),
  deleteCurve: (id) => del(`/api/curves/${id}`),
  // 审计
  listAuditLogs: (limit = 100, offset = 0) => get(`/api/audit-logs?limit=${limit}&offset=${offset}`),
};

// call 便捷包装：自动处理 loading 状态与错误弹层。
export async function call(fn, { loading, onError } = {}) {
  try {
    if (loading) loading(true);
    const data = await fn();
    return data;
  } catch (err) {
    if (onError) onError(err);
    else alert(err.message || '操作失败');
    throw err;
  } finally {
    if (loading) loading(false);
  }
}
