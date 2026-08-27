// 偏离告警页：告警列表 + 状态过滤 + 处置。
import { Api } from '../api.js';
import { useAlerts } from '../hooks/use-alerts.js';
import { deviationHuman, alertStatusHuman, fmtTime } from '../enums.js';

export async function renderAlerts(container) {
  container.innerHTML = '<div class="loading">加载告警数据…</div>';
  const hook = useAlerts({}, 6000);
  hook.start();

  const render = (state) => {
    if (state.loading && !state.data.length) {
      container.innerHTML = '<div class="loading">加载告警数据…</div>';
      return;
    }
    const list = state.data || [];
    const filter = container.dataset.status || '';
    const filtered = filter ? list.filter((a) => a.status === filter) : list;

    container.innerHTML = `
      <div class="flex" style="margin-bottom:14px">
        <button class="btn sm ${filter === '' ? 'primary' : ''}" data-filter="">全部 (${list.length})</button>
        <button class="btn sm ${filter === 'open' ? 'primary' : ''}" data-filter="open">待处置 (${list.filter((a) => a.status === 'open').length})</button>
        <button class="btn sm ${filter === 'resolved' ? 'primary' : ''}" data-filter="resolved">已处置 (${list.filter((a) => a.status === 'resolved').length})</button>
      </div>
      <div class="panel">
        <table>
          <thead><tr><th>时间</th><th>批次</th><th>发酵间</th><th>类型</th><th>内容</th><th>状态</th><th>处置</th></tr></thead>
          <tbody>
            ${filtered.map((a) => `
              <tr>
                <td>${fmtTime(a.triggeredAt)}</td>
                <td>${escapeHtml(a.batchId)}</td>
                <td>${escapeHtml(a.roomId || '-')}</td>
                <td><span class="badge open">${deviationHuman(a.type)}</span></td>
                <td>${escapeHtml(a.message)}</td>
                <td><span class="badge ${a.status}">${alertStatusHuman(a.status)}</span></td>
                <td>${a.status === 'open'
                  ? `<button class="btn sm warn" data-action="resolve" data-alert-id="${a.id}">处置</button>`
                  : `<span class="muted">${escapeHtml(a.resolution || '')}</span>`}</td>
              </tr>`).join('') || '<tr><td colspan="7" class="empty">暂无告警</td></tr>'}
          </tbody>
        </table>
      </div>`;

    container.querySelectorAll('[data-filter]').forEach((el) => {
      el.addEventListener('click', () => {
        container.dataset.status = el.dataset.filter;
        render(state);
      });
    });
    container.querySelectorAll('[data-action="resolve"]').forEach((el) => {
      el.addEventListener('click', async () => {
        const resolution = prompt('处置说明', '已调整设备，温湿度恢复');
        if (!resolution) return;
        try {
          await Api.resolveAlert(el.dataset.alertId, resolution);
          toast('告警已处置', 'success');
          hook.refresh();
        } catch (err) {
          toast(err.message, 'error');
        }
      });
    });
  };

  const unsub = hook.subscribe(render);
  return () => { unsub(); hook.stop(); };
}

function toast(msg, type = 'info') {
  const el = document.createElement('div');
  el.className = `toast ${type}`;
  el.textContent = msg;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 3500);
}

function escapeHtml(s) {
  return String(s ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));
}
