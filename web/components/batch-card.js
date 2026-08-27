// BatchCard 批次卡片组件（含进度条）。
// 被车间总览与批次管理页共用。
import { batchStatusHuman, fmtNum, fmtTime, BATCH_MODE_HUMAN } from '../enums.js';

export function renderBatchCard(batch, opts = {}) {
  const status = batch.status || 'input';
  const progress = Math.min(100, Math.max(0, Number(batch.progress) || 0));
  const hot = progress >= 80 && status === 'fermenting';
  const keepWarm = batch.mode === 'keep_warm';
  const actions = opts.actions || [];
  const actionBtns = actions.map((a) =>
    `<button class="btn sm ${a.cls || ''}" data-action="${a.action}" data-batch-id="${batch.id}">${a.label}</button>`
  ).join('');

  return `
  <div class="batch-card" id="batch-card-${batch.id}">
    <div class="bc-head">
      <div>
        <span class="bc-no">${escapeHtml(batch.batchNo)}</span>
        ${keepWarm ? '<span class="badge keep_warm">保温维持</span>' : ''}
      </div>
      <span class="badge ${status}">${batchStatusHuman(status)}</span>
    </div>
    <div class="bc-meta">
      <span>🏭 ${escapeHtml(batch.roomId || '-')}</span>
      <span>🍃 ${escapeHtml(batch.teaGrade || '-')}</span>
      <span>⚖️ ${fmtNum(batch.inputAmount, 1)}kg</span>
      <span>🕒 ${fmtTime(batch.inputTime)}</span>
      ${batch.mode ? `<span>🛡 ${BATCH_MODE_HUMAN[batch.mode] || batch.mode}</span>` : ''}
    </div>
    <div class="progress-wrap">
      <div class="progress-bar"><div class="progress-fill ${hot ? 'hot' : ''}" style="width:${progress}%"></div></div>
      <span class="progress-text">${fmtNum(progress, 1)}%</span>
    </div>
    <div class="muted" style="margin-top:6px">
      积分 ${fmtNum(batch.accumulatedPoints, 1)} / ${fmtNum(batch.targetPoints, 1)}
    </div>
    ${actionBtns ? `<div class="bc-actions">${actionBtns}</div>` : ''}
    ${opts.footer || ''}
  </div>`;
}

function escapeHtml(s) {
  return String(s ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));
}
