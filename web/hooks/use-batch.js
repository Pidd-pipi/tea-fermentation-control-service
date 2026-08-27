// useBatch(id)：批次详情轮询 hook。
// 以 intervalMs 间隔轮询 GET /api/batches/{id}（详情聚合），
// 返回可订阅的状态仓库；被批次详情页与车间总览共用。
import { Api } from '../api.js';

export function useBatch(id, intervalMs = 5000) {
  let state = { loading: true, data: null, error: null };
  const listeners = new Set();
  let timer = null;
  let stopped = false;

  function setState(patch) {
    state = { ...state, ...patch };
    listeners.forEach((fn) => fn(state));
  }

  async function refresh() {
    if (!id || stopped) return;
    try {
      const data = await Api.getBatchDetail(id);
      setState({ loading: false, data, error: null });
    } catch (err) {
      setState({ loading: false, error: err.message });
    }
  }

  function start() {
    if (timer || !id) return;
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
