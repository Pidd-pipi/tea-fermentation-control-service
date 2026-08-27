// 批次管理页：批次列表 + 投料 + 开始发酵 + 完成/报废。
import { Api } from '../api.js';
import { renderBatchCard } from '../components/batch-card.js';

export async function renderBatches(container) {
  container.innerHTML = '<div class="loading">加载批次列表…</div>';

  const [batches, curves] = await Promise.all([
    Api.listBatches().catch((e) => { container.innerHTML = `<div class="alert-banner danger">${e.message}</div>`; return []; }),
    Api.listCurves().catch(() => []),
  ]);

  // 投料表单
  container.innerHTML = `
    <div class="section">
      <div class="panel">
        <h3>投料创建批次</h3>
        <div class="form-grid">
          <div class="field"><label>批次号</label><input id="nb-no" placeholder="如 B-20260825-01" /></div>
          <div class="field"><label>发酵间</label><input id="nb-room" placeholder="如 ROOM-A1" /></div>
          <div class="field"><label>茶叶等级</label><input id="nb-grade" placeholder="如 特级" /></div>
          <div class="field"><label>投料量(kg)</label><input id="nb-amount" type="number" min="1" step="0.1" value="100" /></div>
          <div class="field">
            <label>目标工艺曲线</label>
            <select id="nb-curve">
              ${curves.map((c) => `<option value="${c.id}">${c.name}（${c.teaType}）</option>`).join('') || '<option value="">暂无曲线</option>'}
            </select>
          </div>
          <div class="field"><label>备注</label><input id="nb-note" placeholder="可选" /></div>
          <div class="field" style="justify-content:flex-end">
            <button class="btn primary" id="nb-submit">投料</button>
          </div>
        </div>
      </div>
    </div>
    <div class="section">
      <h3 style="margin:0 0 10px">全部批次（${batches.length}）</h3>
      <div class="grid" id="batch-list">
        ${batches.map((b) => renderBatchCard(b, { actions: batchActions(b) })).join('') || '<div class="empty">暂无批次</div>'}
      </div>
    </div>`;

  container.querySelector('#nb-submit').addEventListener('click', async () => {
    const no = container.querySelector('#nb-no').value.trim();
    const room = container.querySelector('#nb-room').value.trim();
    const grade = container.querySelector('#nb-grade').value.trim();
    const amount = Number(container.querySelector('#nb-amount').value);
    const curveId = container.querySelector('#nb-curve').value;
    const note = container.querySelector('#nb-note').value.trim();
    if (!no || !room || !grade || !curveId) { alert('请完整填写投料信息（批次号/发酵间/茶叶等级/目标曲线）'); return; }
    try {
      const b = await Api.createBatch({ batchNo: no, roomId: room, teaGrade: grade, inputAmount: amount, targetCurveId: curveId, note });
      toast(`投料成功：${b.batchNo}`, 'success');
      location.reload();
    } catch (err) {
      toast(err.message, 'error');
    }
  });

  bindActions(container);
}

function batchActions(b) {
  const acts = [];
  if (b.status === 'input') acts.push({ label: '开始发酵', action: 'start', cls: 'primary' });
  if (b.status === 'fermenting' || b.status === 'sampling') {
    acts.push({ label: '完成', action: 'complete', cls: '' });
    acts.push({ label: '报废', action: 'dispose', cls: 'danger' });
  }
  acts.push({ label: '详情', action: 'view' });
  return acts;
}

function bindActions(container) {
  container.querySelectorAll('[data-action]').forEach((el) => {
    const action = el.dataset.action;
    const id = el.dataset.batchId;
    el.addEventListener('click', async () => {
      try {
        if (action === 'start') {
          await Api.startBatch(id);
          toast('已开始发酵', 'success');
          location.reload();
        } else if (action === 'complete') {
          const note = prompt('完成备注（可选）', '');
          if (note === null) return;
          await Api.completeBatch(id, note || '');
          toast('批次已完成', 'success');
          location.reload();
        } else if (action === 'dispose') {
          const reason = prompt('报废原因（必填）', '');
          if (!reason) return;
          await Api.disposeBatch(id, reason);
          toast('批次已报废', 'success');
          location.reload();
        } else if (action === 'view') {
          location.href = `/batches/${id}`;
        }
      } catch (err) {
        toast(err.message, 'error');
      }
    });
  });
}

function toast(msg, type = 'info') {
  const el = document.createElement('div');
  el.className = `toast ${type}`;
  el.textContent = msg;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 3500);
}
