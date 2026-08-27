// CurveChart 工艺曲线对比图组件（SVG）。
// 绘制温度/湿度实时曲线与目标区间带，被批次详情与曲线库页共用。
import { fmtTime } from '../enums.js';

// mountCurveChart 将 SVG 图表挂载到 container。
// data.readings: EnvReading 数组（时间正序）；data.curve: Curve。
export function mountCurveChart(container, data = {}) {
  const readings = data.readings || [];
  const curve = data.curve || null;
  container.innerHTML = renderChartSvg(readings, curve);
}

function renderChartSvg(readings, curve) {
  const W = 720;
  const H = 260;
  const padL = 44;
  const padR = 16;
  const padT = 18;
  const padB = 34;

  if (!readings.length) {
    return `<div class="chart-wrap">
      <div class="empty">暂无环境采集数据，等待首条温湿度上报…</div>
    </div>`;
  }

  // 纵轴范围
  let tempMin = Infinity, tempMax = -Infinity, humMin = Infinity, humMax = -Infinity;
  readings.forEach((r) => {
    tempMin = Math.min(tempMin, r.temperature);
    tempMax = Math.max(tempMax, r.temperature);
    humMin = Math.min(humMin, r.humidity);
    humMax = Math.max(humMax, r.humidity);
  });
  if (curve) {
    tempMin = Math.min(tempMin, curve.targetTempMin - 2);
    tempMax = Math.max(tempMax, curve.targetTempMax + 2);
    humMin = Math.min(humMin, curve.targetHumidityMin - 5);
    humMax = Math.max(humMax, curve.targetHumidityMax + 5);
  }
  tempMin = Math.max(0, Math.floor(tempMin - 1));
  tempMax = Math.ceil(tempMax + 1);
  humMin = Math.max(0, Math.floor(humMin - 2));
  humMax = Math.min(100, Math.ceil(humMax + 2));

  const x = (i) => padL + (i / Math.max(1, readings.length - 1)) * (W - padL - padR);
  const y = (v, min, max) => padT + (1 - (v - min) / Math.max(1, max - min)) * (H - padT - padB);

  let parts = [];
  // 网格与纵轴刻度
  for (let g = 0; g <= 4; g++) {
    const gy = padT + (g / 4) * (H - padT - padB);
    const tv = tempMax - (g / 4) * (tempMax - tempMin);
    const hv = humMax - (g / 4) * (humMax - humMin);
    parts.push(`<line x1="${padL}" y1="${gy}" x2="${W - padR}" y2="${gy}" stroke="#243747" stroke-width="1"/>`);
    parts.push(`<text x="${padL - 8}" y="${gy + 4}" fill="#8ba0b3" font-size="10" text-anchor="end">${tv.toFixed(0)}</text>`);
    parts.push(`<text x="${W - padR + 8}" y="${gy + 4}" fill="#8ba0b3" font-size="10">${hv.toFixed(0)}</text>`);
  }

  // 目标区间带
  if (curve) {
    const tTop = y(curve.targetTempMax, tempMin, tempMax);
    const tBot = y(curve.targetTempMin, tempMin, tempMax);
    const hTop = y(curve.targetHumidityMax, humMin, humMax);
    const hBot = y(curve.targetHumidityMin, humMin, humMax);
    parts.push(`<rect x="${padL}" y="${Math.min(tTop, tBot)}" width="${W - padL - padR}" height="${Math.abs(tBot - tTop)}" fill="rgba(58,160,255,0.08)" stroke="rgba(58,160,255,0.35)" stroke-dasharray="4 3"/>`);
    parts.push(`<rect x="${padL}" y="${Math.min(hTop, hBot)}" width="${W - padL - padR}" height="${Math.abs(hBot - hTop)}" fill="rgba(52,201,143,0.08)" stroke="rgba(52,201,143,0.35)" stroke-dasharray="4 3"/>`);
  }

  // 实时曲线
  const tempLine = readings.map((r, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(r.temperature, tempMin, tempMax).toFixed(1)}`).join(' ');
  const humLine = readings.map((r, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(r.humidity, humMin, humMax).toFixed(1)}`).join(' ');

  parts.push(`<path d="${tempLine}" fill="none" stroke="#3aa0ff" stroke-width="2"/>`);
  parts.push(`<path d="${humLine}" fill="none" stroke="#34c98f" stroke-width="2"/>`);

  // 数据点
  readings.forEach((r, i) => {
    const dev = r.deviated;
    parts.push(`<circle cx="${x(i).toFixed(1)}" cy="${y(r.temperature, tempMin, tempMax).toFixed(1)}" r="3" fill="${dev ? '#ef5350' : '#3aa0ff'}"/>`);
    parts.push(`<circle cx="${x(i).toFixed(1)}" cy="${y(r.humidity, humMin, humMax).toFixed(1)}" r="3" fill="${dev ? '#ef5350' : '#34c98f'}"/>`);
  });

  // 横轴时间标签
  const step = Math.max(1, Math.floor(readings.length / 6));
  for (let i = 0; i < readings.length; i += step) {
    const t = fmtTime(readings[i].timestamp).slice(11, 19);
    parts.push(`<text x="${x(i)}" y="${H - 10}" fill="#8ba0b3" font-size="10" text-anchor="middle">${t}</text>`);
  }

  return `<div class="chart-wrap">
    <svg class="chart" viewBox="0 0 ${W} ${H}" xmlns="http://www.w3.org/2000/svg">
      ${parts.join('\n')}
    </svg>
    <div class="chart-legend">
      <span><span class="legend-dot" style="background:#3aa0ff"></span>温度 ℃</span>
      <span><span class="legend-dot" style="background:#34c98f"></span>湿度 %RH</span>
      ${curve ? `<span><span class="legend-dot" style="background:transparent;border:1px dashed #3aa0ff"></span>目标温度区间 ${curve.targetTempMin}~${curve.targetTempMax}℃</span>` : ''}
      ${curve ? `<span><span class="legend-dot" style="background:transparent;border:1px dashed #34c98f"></span>目标湿度区间 ${curve.targetHumidityMin}~${curve.targetHumidityMax}%RH</span>` : ''}
      <span class="muted">红色点表示偏离</span>
    </div>
  </div>`;
}
