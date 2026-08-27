// 发酵车间总览页：进行中批次卡片 + 温湿度实时值 + 偏离告警。
import { Api } from '../api.js';
import { renderBatchCard } from '../components/batch-card.js';
import { useAlerts } from '../hooks/use-alerts.js';
import { useBatch } from '../hooks/use-batch.js';
import { deviationHuman, fmtNum, fmtTime } from '../enums.js';

export async function renderOverview(container) {
  container.innerHTML = '<div class="loading">加载总览数据…</div>';

  const stopFns = [];
  const cleanup = () => stopFns.forEach((fn) => fn());

  const refresh = async () => {
    try {
      const snap = await Api.dashboard();
      const active = snap.activeBatches || [];
      const rooms = snap.rooms || [];
      const openAlerts = snap.openAlerts || [];

      // 进行中批次卡片
      let batchesHtml = '';
      if (active.length === 0) {
        batchesHtml = '<div class="empty">当前没有进行中的批次，请到「批次管理」投料。</div>';
      } else {
        batchesHtml = active.map((b) => renderBatchCard(b, {
          actions: [
            b.status === 'input' ? { label: '开始发酵', action: 'start', cls: 'primary' } : null,
            b.status !== 'input' ? { label: '详情', action: 'view' } : null,
          ].filter(Boolean),
        })).join('');
      }

      // 各发酵间实时值
      let roomsHtml = '<div class="empty">暂无进行中批次的实时数据</div>';
      if (rooms.length) {
        roomsHtml = rooms.map((r) => `
          <div class="panel">
            <h3>🏭 ${r.roomId}</h3>
            <div class="kv"><span class="k">批次</span><span>${r.batchNo || '-'}</span></div>
            <div class="kv"><span class="k">温度</span><span style="color:${r.tempDeviation ? 'var(--danger)' : 'var(--accent-2)'}">${fmtNum(r.temperature, 1)} ℃ ${r.tempDeviation ? '⚠偏离' : ''}</span></div>
            <div class="kv"><span class="k">湿度</span><span style="color:${r.humidityDeviation ? 'var(--danger)' : 'var(--accent)'}">${fmtNum(r.humidity, 1)} %RH ${r.humidityDeviation ? '⚠偏离' : ''}</span></div>
            <div class="kv"><span class="k">采集时间</span><span>${fmtTime(r.timestamp)}</span></div>
            ${r.inKeepWarmMode ? '<div class="alert-banner warn" style="margin-top:8px">🛡 保温维持模式</div>' : ''}
          </div>`).join('');
      }

      // 待处置告警
      let alertsHtml = '<div class="empty">暂无待处置告警 🎉</div>';
      if (openAlerts.length) {
        alertsHtml = openAlerts.map((a) => `
          <div class="alert-banner danger">
            <span>⚠</span>
            <span><b>[${deviationHuman(a.type)}]</b> ${a.message}</span>
            <span class="muted">${fmtTime(a.triggeredAt)}</span>
          </div>`).join('');
      }

      container.innerHTML = `
        <div class="section">
          <h3 style="margin:0 0 10px">进行中批次</h3>
          <div class="grid">${batchesHtml}</div>
        </div>
        <div class="section">
          <h3 style="margin:0 0 10px">发酵间温湿度实时值</h3>
          <div class="grid">${roomsHtml}</div>
        </div>
        <div class="section">
          <h3 style="margin:0 0 10px">偏离告警</h3>
          ${alertsHtml}
        </div>`;

      bindBatchActions(container, cleanup);
    } catch (err) {
      container.innerHTML = `<div class="alert-banner danger">加载总览失败：${err.message}</div>`;
    }
  };

  // 用 useAlerts 轮询告警；进行中批次用 useBatch 轮询详情刷新进度。
  const alertsHook = useAlerts({ status: 'open' }, 8000);
  stopFns.push(alertsHook.stop);
  alertsHook.start();

  const snap = await Api.dashboard().catch(() => ({ activeBatches: [] }));
  (snap.activeBatches || []).forEach((b) => {
    if (b.status === 'input' || b.status === 'fermenting' || b.status === 'sampling') {
      const hook = useBatch(b.id, 8000);
      stopFns.push(hook.stop);
      hook.start();
    }
  });

  // 每 8 秒整体刷新一次
  const timer = setInterval(refresh, 8000);
  stopFns.push(() => clearInterval(timer));

  await refresh();
  return cleanup;
}

function bindBatchActions(container, cleanup) {
  container.querySelectorAll('[data-action]').forEach((el) => {
    const action = el.dataset.action;
    const id = el.dataset.batchId;
    el.addEventListener('click', async () => {
      try {
        if (action === 'start') {
          await Api.startBatch(id);
          location.reload();
        } else if (action === 'view') {
          location.href = `/batches/${id}`;
        }
      } catch (err) {
        alert(err.message);
      }
    });
  });
}
