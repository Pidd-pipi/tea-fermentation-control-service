// 应用入口：前端路由 + 页面挂载 + 全局状态。
import { Api, setOperator, getOperator } from './api.js';
import { renderOverview } from './pages/overview.js';
import { renderBatches } from './pages/batches.js';
import { renderBatchDetail } from './pages/batch-detail.js';
import { renderCurves } from './pages/curves.js';
import { renderSampling } from './pages/sampling.js';
import { renderAlerts } from './pages/alerts.js';

const TITLES = {
  '/': '发酵车间总览',
  '/batches': '批次管理',
  '/curves': '工艺曲线库',
  '/sampling': '取样判定',
  '/alerts': '偏离告警',
};

// 路由表：正则 -> {render, title}
const ROUTES = [
  { re: /^\/$/, title: '发酵车间总览', render: renderOverview },
  { re: /^\/batches$/, title: '批次管理', render: renderBatches },
  { re: /^\/batches\/([^/]+)$/, title: '批次详情', render: renderBatchDetail },
  { re: /^\/curves$/, title: '工艺曲线库', render: renderCurves },
  { re: /^\/sampling$/, title: '取样判定', render: renderSampling },
  { re: /^\/alerts$/, title: '偏离告警', render: renderAlerts },
];

let cleanupCurrent = null;

async function route() {
  const path = location.pathname;
  const app = document.getElementById('app');
  const titleEl = document.getElementById('page-title');

  if (cleanupCurrent) {
    try { cleanupCurrent(); } catch (e) { /* ignore */ }
    cleanupCurrent = null;
  }

  for (const routeDef of ROUTES) {
    const m = path.match(routeDef.re);
    if (m) {
      titleEl.textContent = routeDef.title;
      document.title = `${routeDef.title} - 茶叶发酵工艺曲线控制服务`;
      updateNav(path);
      if (routeDef.render === renderBatchDetail) {
        cleanupCurrent = await routeDef.render(app, decodeURIComponent(m[1]));
      } else {
        cleanupCurrent = await routeDef.render(app);
      }
      return;
    }
  }

  // 未知路由
  titleEl.textContent = '页面不存在';
  app.innerHTML = `<div class="alert-banner danger">页面不存在：${escapeHtml(path)} <a href="/">返回总览</a></div>`;
}

function updateNav(path) {
  document.querySelectorAll('#nav .nav-item').forEach((el) => {
    const nav = el.dataset.nav;
    const active = path === nav || (nav !== '/' && path.startsWith(nav));
    el.classList.toggle('active', active);
  });
}

async function initHealth() {
  const pill = document.getElementById('health-pill');
  const check = async () => {
    try {
      const h = await Api.healthz();
      pill.textContent = `● 服务正常 (${h.service})`;
      pill.className = 'health ok';
    } catch (e) {
      pill.textContent = '○ 服务不可用';
      pill.className = 'health';
    }
  };
  check();
  setInterval(check, 10000);
}

function initOperator() {
  const input = document.getElementById('operator-input');
  input.value = getOperator();
  input.addEventListener('change', () => setOperator(input.value.trim()));
}

function escapeHtml(s) {
  return String(s ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));
}

window.addEventListener('DOMContentLoaded', () => {
  initOperator();
  initHealth();
  route();
});

// 浏览器前进/后退时重新路由。
window.addEventListener('popstate', route);
// 页面内导航统一走 history API。
document.addEventListener('click', (e) => {
  const a = e.target.closest('a[href^="/"]');
  if (!a || a.target === '_blank') return;
  const href = a.getAttribute('href');
  if (href.startsWith('/api/') || href.startsWith('/assets/')) return;
  e.preventDefault();
  if (location.pathname !== href) {
    history.pushState(null, '', href);
    route();
  }
});
