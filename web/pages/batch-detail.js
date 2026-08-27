// 批次详情页：工艺曲线对比图 + 进度 + 取样记录 + 设备日志 + 告警。
import { Api } from '../api.js';
import { mountCurveChart } from '../components/curve-chart.js';
import { mountSampleForm, resetSampleForm } from '../components/sample-form.js';
import { useBatch } from '../hooks/use-batch.js';
import {
  batchStatusHuman, verdictHuman, deviationHuman, deviceHuman, deviceActionHuman,
  fmtNum, fmtTime, BATCH_MODE_HUMAN,
} from '../enums.js';

export async function renderBatchDetail(container, id) {
  container.innerHTML = '<div class="loading">加载批次详情…</div>';

  const hook = useBatch(id, 5000);
  hook.start();

  const cleanup = () => { hook.stop(); };
  const render = (state) => {
    if (state.loading && !state.data) {
      container.innerHTML = '<div class="loading">加载批次详情…</div>';
      return;
    }
    if (state.error && !state.data) {
      container.innerHTML = `<div class="alert-banner danger">加载失败：${state.error} <a href="/batches">返回批次列表</a></div>`;
      return;
    }
    const d = state.data;
    const b = d.batch;
    const curve = d.curve;
    const progress = Math.min(100, Math.max(0, Number(b.progress) || 0));
    const keepWarm = b.mode === 'keep_warm';

    const metaRows = [
      ['批次号', b.batchNo],
      ['发酵间', b.roomId],
      ['茶叶等级', b.teaGrade],
      ['投料量', `${fmtNum(b.inputAmount, 1)} kg`],
      ['状态', batchStatusHuman(b.status)],
      ['模式', BATCH_MODE_HUMAN[b.mode] || b.mode],
      ['投料时间', fmtTime(b.inputTime)],
      ['开始时间', fmtTime(b.startedAt)],
      ['累计积分', `${fmtNum(b.accumulatedPoints, 1)} / ${fmtNum(b.targetPoints, 1)}`],
      ['进度', `${fmtNum(progress, 1)} %`],
    ];

    const pred = d.progress || {};
    let predRows = '';
    if (pred.estimatedRemainingMin != null) {
      predRows = `
        <div class="kv"><span class="k">当前速率</span><span>${fmtNum(pred.currentRatePerHour, 1)} 积分/小时</span></div>
        <div class="kv"><span class="k">预期剩余时间</span><span>${fmtNum(pred.estimatedRemainingMin, 0)} 分钟</span></div>
        <div class="kv"><span class="k">预计完成</span><span>${fmtTime(pred.predictedFinishTime)}</span></div>`;
    }

    const samplesHtml = (d.samples || []).map((s) => `
      <tr>
        <td>${fmtTime(s.sampledAt)}</td>
        <td>${s.fermentDegree} / 5</td>
        <td>${escapeHtml(s.color)}</td>
        <td>${escapeHtml(s.aroma)}</td>
        <td><span class="badge ${s.verdict}">${verdictHuman(s.verdict)}</span></td>
        <td>${escapeHtml(s.sampler || '-')}</td>
      </tr>`).join('') || '<tr><td colspan="6" class="empty">暂无取样记录</td></tr>';

    const deviceHtml = (d.devices || []).map((l) => `
      <tr>
        <td>${fmtTime(l.createdAt)}</td>
        <td>${deviceHuman(l.device)}</td>
        <td><span class="badge ${l.action}">${deviceActionHuman(l.action) || l.action}</span></td>
        <td>${escapeHtml(l.reason)}</td>
      </tr>`).join('') || '<tr><td colspan="4" class="empty">暂无设备日志</td></tr>';

    const alertsHtml = (d.alerts || []).map((a) => `
      <tr>
        <td>${fmtTime(a.triggeredAt)}</td>
        <td><span class="badge open">${deviationHuman(a.type)}</span></td>
        <td>${escapeHtml(a.message)}</td>
        <td><span class="badge ${a.status}">${a.status === 'open' ? '待处置' : '已处置'}</span></td>
      </tr>`).join('') || '<tr><td colspan="4" class="empty">暂无告警</td></tr>';

    container.innerHTML = `
      <div class="section">
        <div class="panel">
          <h3>${b.batchNo} ${keepWarm ? '<span class="badge keep_warm">保温维持</span>' : ''} <span class="badge ${b.status}">${batchStatusHuman(b.status)}</span></h3>
          <div class="form-grid" style="grid-template-columns:repeat(auto-fill,minmax(180px,1fr))">
            ${metaRows.map(([k, v]) => `<div class="kv"><span class="k">${k}</span><span>${v}</span></div>`).join('')}
          </div>
          <div class="progress-wrap" style="margin-top:12px">
            <div class="progress-bar"><div class="progress-fill ${progress >= 80 && b.status === 'fermenting' ? 'hot' : ''}" style="width:${progress}%"></div></div>
            <span class="progress-text">${fmtNum(progress, 1)}%</span>
          </div>
          ${b.samplingSuggested ? '<div class="alert-banner warn" style="margin-top:10px">💡 进度已达取样阈值，建议进行取样判定。</div>' : ''}
          ${predRows}
          <div class="bc-actions" style="margin-top:12px">
            ${b.status === 'input' ? '<button class="btn primary sm" data-action="start">开始发酵</button>' : ''}
            ${b.status === 'fermenting' || b.status === 'sampling' ? '<button class="btn sm" data-action="complete">完成批次</button>' : ''}
            ${!['completed', 'disposed'].includes(b.status) ? '<button class="btn danger sm" data-action="dispose">报废批次</button>' : ''}
            ${b.mode !== 'keep_warm' && !['completed', 'disposed'].includes(b.status) ? '<button class="btn warn sm" data-action="fault">上报设备故障</button>' : ''}
            ${b.mode === 'keep_warm' ? '<button class="btn sm" data-action="recover">设备恢复</button>' : ''}
            <button class="btn sm" data-action="reading">上报温湿度</button>
          </div>
        </div>
      </div>
      <div class="section">
        <div class="panel">
          <h3>工艺曲线对比图（目标：${curve ? `${curve.name}，温度 ${curve.targetTempMin}~${curve.targetTempMax}℃，湿度 ${curve.targetHumidityMin}~${curve.targetHumidityMax}%RH` : '-'}）</h3>
          <div id="curve-chart"></div>
        </div>
      </div>
      <div class="section grid" style="grid-template-columns:1fr 1fr">
        <div class="panel">
          <h3>取样判定</h3>
          <div id="sample-form"></div>
        </div>
        <div class="panel">
          <h3>取样记录</h3>
          <table><thead><tr><th>时间</th><th>发酵度</th><th>色泽</th><th>香气</th><th>判定</th><th>取样人</th></tr></thead>
          <tbody>${samplesHtml}</tbody></table>
        </div>
      </div>
      <div class="section grid" style="grid-template-columns:1fr 1fr">
        <div class="panel">
          <h3>设备日志</h3>
          <table><thead><tr><th>时间</th><th>设备</th><th>动作</th><th>原因</th></tr></thead>
          <tbody>${deviceHtml}</tbody></table>
        </div>
        <div class="panel">
          <h3>偏离告警</h3>
          <table><thead><tr><th>时间</th><th>类型</th><th>内容</th><th>状态</th></tr></thead>
          <tbody>${alertsHtml}</tbody></table>
        </div>
      </div>`;

    mountCurveChart(container.querySelector('#curve-chart'), { readings: d.readings || [], curve });
    mountSampleForm(container.querySelector('#sample-form'), {
      batch: b,
      onSubmit: async (data) => {
        try {
          const res = await Api.createSample(b.id, data);
          toast(res.message, 'success');
          resetSampleForm(container.querySelector('#sample-form'));
          hook.refresh();
        } catch (err) {
          toast(err.message, 'error');
          throw err;
        }
      },
    });
    bindActions(container, b, hook);
  };

  const unsub = hook.subscribe(render);
  return () => { unsub(); cleanup(); };
}

function bindActions(container, b, hook) {
  container.querySelectorAll('[data-action]').forEach((el) => {
    el.addEventListener('click', async () => {
      const action = el.dataset.action;
      try {
        if (action === 'start') { await Api.startBatch(b.id); toast('已开始发酵', 'success'); }
        else if (action === 'complete') {
          const note = prompt('完成备注（可选）', '');
          if (note === null) return;
          await Api.completeBatch(b.id, note || '');
          toast('批次已完成', 'success');
        } else if (action === 'dispose') {
          const reason = prompt('报废原因（必填）', '');
          if (!reason) return;
          await Api.disposeBatch(b.id, reason);
          toast('批次已报废', 'success');
        } else if (action === 'fault') {
          const device = prompt('故障设备（heater/humidifier/ventilator）', 'heater');
          const reason = prompt('故障原因', '');
          if (!device || !reason) return;
          await Api.deviceFault(b.id, { device, reason });
          toast('已上报设备故障，批次进入保温维持', 'success');
        } else if (action === 'recover') {
          const device = prompt('恢复设备（heater/humidifier/ventilator）', 'heater');
          if (!device) return;
          await Api.deviceRecover(b.id, { device, reason: '设备已恢复' });
          toast('设备已恢复', 'success');
        } else if (action === 'reading') {
          const temp = prompt('温度（℃）', '30');
          const hum = prompt('湿度（%RH）', '88');
          if (temp == null || hum == null) return;
          await Api.submitReading(b.id, { temperature: Number(temp), humidity: Number(hum), timestamp: new Date().toISOString() });
          toast('温湿度已上报', 'success');
        }
        hook.refresh();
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

function escapeHtml(s) {
  return String(s ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));
}
