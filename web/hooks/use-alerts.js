// useAlerts(filter)：偏离告警列表 hook。
// 轮询 GET /api/alerts，支持按批次/状态过滤；
// 被车间总览与偏离告警页共用。
import { Api } from '../api.js';

export function useAlerts(filter = {}, intervalMs = 8000) {
  let state = { loading: true, data: [], error: null };
  const listeners = new Set();
  let timer = null;
  let stopped = false;

  function setState(patch) {
    state = { ...state, ...patch };
    listeners.forEach((fn) => fn(state));
  }

  async function refresh() {
    if (stopped) return;
    try {
      const data = await Api.listAlerts(filter);
      setState({ loading: false, data: data || [], error: null });
    } catch (err) {
      setState({ loading: false, error: err.message });
    }
  }

  function start() {
    if (timer) return;
    stopped = false;
    refresh();
    timer = setInterval(refresh, intervalMs);
  }

  function stop() {
    stopped = true;
    if (timer) {
      clearInterval(timer);
      timer = null;
    }
  }

  function subscribe(fn) {
    listeners.add(fn);
    fn(state);
    return () => listeners.delete(fn);
  }

  function getState() { return state; }

  return { getState, subscribe, refresh, start, stop };
}
