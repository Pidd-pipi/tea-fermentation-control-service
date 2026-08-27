// 取样判定页：选择进行中批次 -> 取样录入 + 判定 + 记录列表。
import { Api } from '../api.js';
import { mountSampleForm } from '../components/sample-form.js';
import { verdictHuman, batchStatusHuman, fmtTime, fmtNum } from '../enums.js';

export async function renderSampling(container) {
  container.innerHTML = '<div class="loading">加载取样数据…</div>';
  const [batches, samples] = await Promise.all([
    Api.listBatches().catch(() => []),
    Api.listAllSamples().catch(() => []),
  ]);
  const active = (batches || []).filter((b) => b.status === 'fermenting' || b.status === 'sampling');

  container.innerHTML = `
    <div class="section">
      <div class="panel">
        <h3>选择批次</h3>
        <div class="flex">
          <select id="sp-batch" class="op-input" style="max-width:360px">
            ${active.length ? active.map((b) => `<option value="${b.id}">${b.batchNo}（${b.roomId}，${batchStatusHuman(b.status)}，进度 ${fmtNum(b.progress, 1)}%）</option>`).join('') : '<option value="">暂无可取样批次</option>'}
          </select>
          <button class="btn" id="sp-refresh">刷新</button>
        </div>
        <div id="sp-form" style="margin-top:14px"></div>
      </div>
    </div>
    <div class="section">
      <div class="panel">
        <h3>最近取样记录</h3>
        <table>
          <thead><tr><th>时间</th><th>批次</th><th>发酵度</th><th>色泽</th><th>香气</th><th>判定</th><th>取样人</th></tr></thead>
          <tbody>
            ${(samples || []).map((s) => `
              <tr>
                <td>${fmtTime(s.sampledAt)}</td>
                <td>${escapeHtml(s.batchId)}</td>
                <td>${s.fermentDegree} / 5</td>
                <td>${escapeHtml(s.color)}</td>
                <td>${escapeHtml(s.aroma)}</td>
                <td><span class="badge ${s.verdict}">${verdictHuman(s.verdict)}</span></td>
                <td>${escapeHtml(s.sampler || '-')}</td>
              </tr>`).join('') || '<tr><td colspan="7" class="empty">暂无取样记录</td></tr>'}
          </tbody>
        </table>
      </div>
    </div>`;

  const select = container.querySelector('#sp-batch');
  const formBox = container.querySelector('#sp-form');
  let currentBatch = null;

  async function loadForm() {
    const id = select.value;
    if (!id) { formBox.innerHTML = '<div class="empty">请先选择批次</div>'; return; }
    currentBatch = (active || []).find((b) => b.id === id);
    mountSampleForm(formBox, {
      batch: currentBatch,
      onSubmit: async (data) => {
        try {
          const res = await Api.createSample(id, data);
          toast(res.message, 'success');
          location.reload();
        } catch (err) {
          toast(err.message, 'error');
          throw err;
        }
      },
    });
  }

  select.addEventListener('change', loadForm);
  container.querySelector('#sp-refresh').addEventListener('click', () => location.reload());
  await loadForm();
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
