// 工艺曲线库页：曲线维护（列表 + 创建/编辑 + 对比图预览）。
import { Api } from '../api.js';
import { mountCurveChart } from '../components/curve-chart.js';
import { fmtNum } from '../enums.js';

export async function renderCurves(container) {
  container.innerHTML = '<div class="loading">加载工艺曲线库…</div>';
  const curves = await Api.listCurves().catch((e) => {
    container.innerHTML = `<div class="alert-banner danger">${e.message}</div>`;
    return [];
  });

  container.innerHTML = `
    <div class="section">
      <div class="panel">
        <h3 id="curve-form-title">新建工艺曲线</h3>
        <div class="form-grid">
          <div class="field"><label>曲线名称</label><input id="cv-name" placeholder="如 红茶标准曲线" /></div>
          <div class="field"><label>适用茶类</label><input id="cv-teatype" placeholder="如 红茶" /></div>
          <div class="field"><label>目标温度下限 ℃</label><input id="cv-tmin" type="number" value="28" /></div>
          <div class="field"><label>目标温度上限 ℃</label><input id="cv-tmax" type="number" value="32" /></div>
          <div class="field"><label>目标湿度下限 %RH</label><input id="cv-hmin" type="number" value="85" /></div>
          <div class="field"><label>目标湿度上限 %RH</label><input id="cv-hmax" type="number" value="95" /></div>
          <div class="field"><label>目标时长下限(分)</label><input id="cv-dmin" type="number" value="180" /></div>
          <div class="field"><label>目标时长上限(分)</label><input id="cv-dmax" type="number" value="300" /></div>
          <div class="field"><label>温度权重</label><input id="cv-tw" type="number" step="0.1" value="1.0" /></div>
          <div class="field"><label>湿度权重</label><input id="cv-hw" type="number" step="0.1" value="1.0" /></div>
          <div class="field full"><label>描述</label><input id="cv-desc" placeholder="可选" /></div>
          <div class="field full flex">
            <button class="btn primary" id="cv-submit">保存曲线</button>
            <button class="btn" id="cv-cancel" style="display:none">取消编辑</button>
          </div>
        </div>
      </div>
    </div>
    <div class="section grid" style="grid-template-columns:repeat(auto-fill,minmax(320px,1fr))">
      ${curves.map((c) => curveCard(c)).join('') || '<div class="empty">暂无工艺曲线</div>'}
    </div>`;

  container.querySelector('#cv-submit').addEventListener('click', async () => {
    const payload = readForm(container);
    try {
      if (window.__editingCurveId) {
        await Api.updateCurve(window.__editingCurveId, payload);
        toast('曲线已更新', 'success');
      } else {
        await Api.createCurve(payload);
        toast('曲线已创建', 'success');
      }
      location.reload();
    } catch (err) {
      toast(err.message, 'error');
    }
  });

  container.querySelector('#cv-cancel').addEventListener('click', () => location.reload());

  container.querySelectorAll('[data-action]').forEach((el) => {
    el.addEventListener('click', async () => {
      const action = el.dataset.action;
      const id = el.dataset.curveId;
      if (action === 'edit') {
        const c = curves.find((x) => x.id === id);
        if (!c) return;
        window.__editingCurveId = id;
        container.querySelector('#curve-form-title').textContent = `编辑曲线：${c.name}`;
        fillForm(container, c);
        container.querySelector('#cv-cancel').style.display = '';
      } else if (action === 'delete') {
        if (!confirm(`确认删除曲线「${el.dataset.name}」？`)) return;
        try {
          await Api.deleteCurve(id);
          toast('曲线已删除', 'success');
          location.reload();
        } catch (err) {
          toast(err.message, 'error');
        }
      } else if (action === 'preview') {
        const c = curves.find((x) => x.id === id);
        if (!c) return;
        const panel = document.getElementById(`preview-${id}`);
        panel.style.display = panel.style.display === 'none' ? '' : 'none';
        mountCurveChart(panel, { readings: [], curve: c });
      }
    });
  });
}

function readForm(container) {
  const num = (id) => Number(container.querySelector(id).value);
  return {
    name: container.querySelector('#cv-name').value.trim(),
    teaType: container.querySelector('#cv-teatype').value.trim(),
    targetTempMin: num('#cv-tmin'),
    targetTempMax: num('#cv-tmax'),
    targetHumidityMin: num('#cv-hmin'),
    targetHumidityMax: num('#cv-hmax'),
    targetDurationMin: num('#cv-dmin'),
    targetDurationMax: num('#cv-dmax'),
    tempWeight: num('#cv-tw'),
    humidityWeight: num('#cv-hw'),
    description: container.querySelector('#cv-desc').value.trim(),
  };
}

function fillForm(container, c) {
  const set = (id, v) => { container.querySelector(id).value = v; };
  set('#cv-name', c.name);
  set('#cv-teatype', c.teaType);
  set('#cv-tmin', c.targetTempMin);
  set('#cv-tmax', c.targetTempMax);
  set('#cv-hmin', c.targetHumidityMin);
  set('#cv-hmax', c.targetHumidityMax);
  set('#cv-dmin', c.targetDurationMin);
  set('#cv-dmax', c.targetDurationMax);
  set('#cv-tw', c.tempWeight);
  set('#cv-hw', c.humidityWeight);
  set('#cv-desc', c.description || '');
}

function curveCard(c) {
  return `
  <div class="panel">
    <div class="flex" style="justify-content:space-between">
      <h3 style="margin:0">${escapeHtml(c.name)}</h3>
      <span class="badge">${escapeHtml(c.teaType)}</span>
    </div>
    <div class="kv"><span class="k">温度区间</span><span>${fmtNum(c.targetTempMin, 1)} ~ ${fmtNum(c.targetTempMax, 1)} ℃</span></div>
    <div class="kv"><span class="k">湿度区间</span><span>${fmtNum(c.targetHumidityMin, 1)} ~ ${fmtNum(c.targetHumidityMax, 1)} %RH</span></div>
    <div class="kv"><span class="k">目标时长</span><span>${c.targetDurationMin} ~ ${c.targetDurationMax} 分钟</span></div>
    <div class="kv"><span class="k">目标积分</span><span>${fmtNum(c.targetPoints, 1)}</span></div>
    <div class="kv"><span class="k">权重</span><span>温度 ${fmtNum(c.tempWeight, 2)} / 湿度 ${fmtNum(c.humidityWeight, 2)}</span></div>
    <div class="muted">${escapeHtml(c.description || '')}</div>
    <div class="bc-actions">
      <button class="btn sm" data-action="preview" data-curve-id="${c.id}">对比图预览</button>
      <button class="btn sm" data-action="edit" data-curve-id="${c.id}">编辑</button>
      <button class="btn sm danger" data-action="delete" data-curve-id="${c.id}" data-name="${escapeHtml(c.name)}">删除</button>
    </div>
    <div id="preview-${c.id}" style="display:none;margin-top:10px"></div>
  </div>`;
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
