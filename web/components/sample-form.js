// SampleForm 取样判定表单组件。
// 发酵度滑块 1~5，实时推导判定结论（不足/适中/过度）；
// 被取样判定页与批次详情页共用。
import { deriveVerdict, verdictHuman, VERDICT } from '../enums.js';

// mountSampleForm 将表单挂载到 container，提交时回调 onSubmit(data)。
// data: { fermentDegree, color, aroma, sampler, note, sampledAt }
export function mountSampleForm(container, opts = {}) {
  const batch = opts.batch || null;
  const onSubmit = opts.onSubmit || (() => {});
  const degree = opts.initialDegree || 3;

  container.innerHTML = `
    <div class="panel">
      <h3>取样判定${batch ? `：${batch.batchNo}` : ''}</h3>
      <div class="form-grid">
        <div class="field full">
          <label>发酵度 <span class="degree-display" id="sf-degree-value">${degree}</span> / 5</label>
          <input type="range" id="sf-degree" min="1" max="5" step="1" value="${degree}" />
          <div class="muted">判定结论：<span id="sf-verdict" class="badge proper">${verdictHuman(deriveVerdict(degree))}</span></div>
        </div>
        <div class="field">
          <label>色泽</label>
          <input id="sf-color" placeholder="如：红褐明亮" value="" />
        </div>
        <div class="field">
          <label>香气</label>
          <input id="sf-aroma" placeholder="如：花果香浓郁" value="" />
        </div>
        <div class="field">
          <label>取样人</label>
          <input id="sf-sampler" value="" placeholder="取样人" />
        </div>
        <div class="field full">
          <label>备注</label>
          <input id="sf-note" placeholder="可选" />
        </div>
        <div class="field full">
          <button class="btn primary" id="sf-submit" type="button">提交取样判定</button>
        </div>
      </div>
    </div>`;

  const degreeInput = container.querySelector('#sf-degree');
  const degreeValue = container.querySelector('#sf-degree-value');
  const verdictEl = container.querySelector('#sf-verdict');

  function updateVerdict() {
    const d = Number(degreeInput.value);
    degreeValue.textContent = d;
    const v = deriveVerdict(d);
    verdictEl.textContent = verdictHuman(v);
    verdictEl.className = `badge ${v}`;
    if (v === VERDICT.OVER_FERMENTED) {
      verdictEl.parentElement.innerHTML += ' <span class="badge over_fermented">过度只能报废</span>';
    } else {
      const extra = verdictEl.parentElement.querySelector('.badge.over_fermented');
      if (extra) extra.remove();
    }
  }
  degreeInput.addEventListener('input', updateVerdict);
  updateVerdict();

  container.querySelector('#sf-submit').addEventListener('click', async () => {
    const data = {
      fermentDegree: Number(degreeInput.value),
      color: container.querySelector('#sf-color').value.trim(),
      aroma: container.querySelector('#sf-aroma').value.trim(),
      sampler: container.querySelector('#sf-sampler').value.trim(),
      note: container.querySelector('#sf-note').value.trim(),
      sampledAt: new Date().toISOString(),
    };
    if (!data.color) { alert('请填写色泽'); return; }
    if (!data.aroma) { alert('请填写香气'); return; }
    const btn = container.querySelector('#sf-submit');
    btn.disabled = true;
    try {
      await onSubmit(data);
    } finally {
      btn.disabled = false;
    }
  });
}

// resetSampleForm 重置表单字段（提交成功后调用）。
export function resetSampleForm(container) {
  const color = container.querySelector('#sf-color');
  const aroma = container.querySelector('#sf-aroma');
  const sampler = container.querySelector('#sf-sampler');
  const note = container.querySelector('#sf-note');
  if (color) color.value = '';
  if (aroma) aroma.value = '';
  if (sampler) sampler.value = '';
  if (note) note.value = '';
  const degree = container.querySelector('#sf-degree');
  if (degree) { degree.value = 3; degree.dispatchEvent(new Event('input')); }
}
