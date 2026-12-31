// МайнИндекс 2.0 — клиентская часть каталога, подборок, избранного и страниц серверов

const state = {
  view: 'catalog',
  q: '',
  tag: '',
  edition: '',
  region: '',
  sort: 'fair',
  onlyOnline: false,
  page: 1,
  pageSize: 25,
  currentSlug: null,
  currentRange: '24h',
  embedMode: 'html',
  favs: loadFavs(),
};

const el = (id) => document.getElementById(id);
const nf = new Intl.NumberFormat('ru-RU');
const fallbackPalette = ['#15803d', '#0f766e', '#0369a1', '#b45309', '#be123c', '#334155'];

const ICONS = {
  copy: `<svg class="ip-copy-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>`,
  check: `<svg class="ip-copy-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`,
  refresh: `<svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12a9 9 0 1 1-2.64-6.36"/><polyline points="21 3 21 9 15 9"/></svg>`,
  star: (filled) => `<svg viewBox="0 0 24 24" width="14" height="14" fill="${filled ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>`,
  globe: `<svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M3.6 9h16.8M3.6 15h16.8M12 3a14 14 0 0 0 0 18M12 3a14 14 0 0 1 0 18"/></svg>`,
  discord: `<svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor" aria-hidden="true"><path d="M20.317 4.37a19.79 19.79 0 0 0-4.885-1.515.074.074 0 0 0-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 0 0-5.487 0 12.64 12.64 0 0 0-.617-1.25.077.077 0 0 0-.079-.037A19.736 19.736 0 0 0 3.677 4.37a.07.07 0 0 0-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 0 0 .031.057 19.9 19.9 0 0 0 5.993 3.03.078.078 0 0 0 .084-.028c.462-.63.874-1.295 1.226-1.994a.076.076 0 0 0-.041-.106 13.107 13.107 0 0 1-1.872-.892.077.077 0 0 1-.008-.128 10.2 10.2 0 0 0 .372-.292.074.074 0 0 1 .077-.01c3.928 1.793 8.18 1.793 12.062 0a.074.074 0 0 1 .078.01c.12.098.246.198.373.292a.077.077 0 0 1-.006.127 12.299 12.299 0 0 1-1.873.892.077.077 0 0 0-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 0 0 .084.028 19.839 19.839 0 0 0 6.002-3.03.077.077 0 0 0 .032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 0 0-.031-.028z"/></svg>`,
  telegram: `<svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor" aria-hidden="true"><path d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z"/></svg>`,
  vk: `<svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor" aria-hidden="true"><path d="M12.785 16.241s.288-.032.436-.194c.136-.148.132-.427.132-.427s-.02-1.304.587-1.496c.596-.19 1.362 1.259 2.174 1.815.613.42 1.08.328 1.08.328l2.17-.03s1.136-.07.597-.964c-.044-.073-.314-.661-1.618-1.869-1.366-1.265-1.183-1.06.462-3.248.999-1.331 1.398-2.144 1.273-2.493-.12-.332-.855-.244-.855-.244l-2.444.015s-.181-.025-.316.056c-.131.079-.216.263-.216.263s-.387 1.028-.903 1.903c-1.088 1.849-1.524 1.947-1.703 1.832-.414-.268-.31-1.075-.31-1.648 0-1.793.272-2.54-.529-2.733-.266-.064-.461-.107-1.141-.114-.872-.009-1.609.003-2.027.207-.278.136-.492.439-.361.456.161.022.527.099.721.363.25.341.241 1.107.241 1.107s.144 2.111-.335 2.373c-.329.18-.779-.187-1.747-1.86-.496-.857-.87-1.805-.87-1.805s-.072-.177-.201-.272c-.156-.115-.375-.151-.375-.151l-2.323.015s-.349.01-.477.162c-.114.134-.009.413-.009.413s1.818 4.253 3.876 6.395c1.887 1.964 4.031 1.835 4.031 1.835h.971z"/></svg>`,
  youtube: `<svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor" aria-hidden="true"><path d="M23.498 6.186a3.016 3.016 0 0 0-2.122-2.136C19.505 3.545 12 3.545 12 3.545s-7.505 0-9.377.505A3.017 3.017 0 0 0 .502 6.186C0 8.07 0 12 0 12s0 3.93.502 5.814a3.016 3.016 0 0 0 2.122 2.136c1.871.505 9.376.505 9.376.505s7.505 0 9.377-.505a3.015 3.015 0 0 0 2.122-2.136C24 15.93 24 12 24 12s0-3.93-.502-5.814zM9.545 15.568V8.432L15.818 12l-6.273 3.568z"/></svg>`,
};

function loadFavs() {
  try {
    const raw = JSON.parse(localStorage.getItem('mcmon_favs') || '[]');
    return Array.isArray(raw) ? raw : [];
  } catch { return []; }
}
function saveFavs() {
  localStorage.setItem('mcmon_favs', JSON.stringify(state.favs));
  syncFavBadge();
}
function isFav(slug) { return state.favs.includes(slug); }
function toggleFav(slug) {
  if (isFav(slug)) {
    state.favs = state.favs.filter((s) => s !== slug);
    showToast('Убрано из избранного');
  } else {
    state.favs = [slug, ...state.favs].slice(0, 50);
    showToast('Добавлено в избранное');
  }
  saveFavs();
}
function syncFavBadge() {
  const b = el('favNavBadge');
  b.textContent = String(state.favs.length);
  b.hidden = state.favs.length === 0;
}

function esc(s) {
  return String(s ?? '').replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;').replaceAll("'", '&#39;');
}
function hashColor(name) {
  let h = 0; for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) | 0;
  return fallbackPalette[Math.abs(h) % fallbackPalette.length];
}
function cleanVer(raw) {
  let s = String(raw || '').replace(/§x(§[0-9a-fA-F]){6}/g, '').replace(/§[0-9a-fk-orA-FK-OR]/g, '').replace(/&#[0-9a-fA-F]{6}/g, '').trim();
  if (!s) return '';
  if (/[а-яА-ЯёЁ]|промо|донат|токен|онлайн|вайп|wipe|promo|free|sale|➪|\/[a-z]/i.test(s)) return '';
  const range = s.match(/(\d+\.\d+(?:\.\d+|\.x)?\s*(?:[-–—,/]\s*\d+\.\d+(?:\.\d+|\.x)?\+?|\+)?)/);
  if (range) return range[1].replace(/\s*[-–—]\s*/g, '–').replace(/\s+/g, ' ').trim();
  return s.length <= 18 ? s : '';
}
function relTime(iso) {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime()) || d.getFullYear() < 2000) return '—';
  const sec = Math.max(0, Math.round((Date.now() - d.getTime()) / 1000));
  if (sec < 12) return 'только что';
  if (sec < 60) return `${sec} сек. назад`;
  const min = Math.round(sec / 60);
  if (min < 60) return `${min} мин. назад`;
  return `${Math.round(min / 60)} ч. назад`;
}
function pluralAddr(n) {
  const m = n % 10, m100 = n % 100;
  if (m === 1 && m100 !== 11) return 'адрес';
  if (m >= 2 && m <= 4 && (m100 < 12 || m100 > 14)) return 'адреса';
  return 'адресов';
}
function pingClass(ms) { return !ms ? '' : ms < 65 ? 'good' : ms < 140 ? 'mid' : 'slow'; }

let toastTimer;
function showToast(msg) {
  const t = el('toast'); t.textContent = msg; t.hidden = false;
  clearTimeout(toastTimer); toastTimer = setTimeout(() => { t.hidden = true; }, 2100);
}
async function copyText(text, btn = null) {
  try { await navigator.clipboard.writeText(text); } catch {
    const ta = document.createElement('textarea'); ta.value = text;
    ta.style.cssText = 'position:fixed;inset-block-start:0;opacity:0';
    document.body.append(ta); ta.select();
    try { document.execCommand('copy'); } finally { ta.remove(); }
  }
  showToast(`Скопировано: ${text.length > 48 ? text.slice(0, 48) + '…' : text}`);
  if (btn && btn.classList.contains('ip-copy')) {
    const orig = btn.innerHTML;
    btn.classList.add('copied');
    btn.innerHTML = `<span class="ip-copy-text">Скопировано</span>${ICONS.check}`;
    setTimeout(() => { btn.classList.remove('copied'); btn.innerHTML = orig; }, 1300);
  }
}
async function api(url, opts = {}) {
  const res = await fetch(url, { headers: { 'Content-Type': 'application/json', ...(opts.headers || {}) }, ...opts });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || 'Не удалось выполнить запрос');
  return data;
}

function avatarHTML(srv, cls = '') {
  const size = cls.includes('xl') ? 96 : cls.includes('sm') ? 44 : 64;
  if (srv.favicon && srv.favicon.startsWith('data:image/')) {
    return `<div class="srv-avatar ${cls}"><img src="${esc(srv.favicon)}" alt="${esc(srv.name || '')}" loading="lazy" width="${size}" height="${size}"></div>`;
  }
  const letters = (srv.name || srv.primaryAddress || 'M').replace(/[^a-zA-Zа-яА-Я0-9]/g, '').slice(0, 2).toUpperCase() || 'MC';
  const bg = hashColor(srv.name || srv.primaryAddress || 'M');
  return `<div class="srv-avatar ${cls}" aria-hidden="true"><div class="srv-avatar-fallback" style="background:linear-gradient(155deg,${bg},color-mix(in oklab,${bg} 72%,#000))">${esc(letters)}</div></div>`;
}

function sparkSVG(points, online, idSeed) {
  const w = 112, h = 34, pad = 4;
  const col = online ? 'var(--emerald)' : 'var(--red)';
  if (!points || points.length < 2) {
    return `<svg class="spark-svg" viewBox="0 0 ${w} ${h}" aria-hidden="true"><line x1="4" y1="${online ? h/2 : h-7}" x2="${w-4}" y2="${online ? h/2 : h-7}" stroke="${col}" stroke-width="2" stroke-dasharray="3 3" opacity="0.45"/></svg>`;
  }
  const max = Math.max(1, ...points), min = Math.min(...points), flat = max === min, span = Math.max(1, max - min);
  const step = (w - pad * 2) / (points.length - 1);
  const coords = points.map((v, i) => ({ x: pad + i * step, y: flat ? h / 2 : h - pad - ((v - min) / span) * (h - pad * 2) }));
  const poly = coords.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ');
  const area = `M ${coords[0].x.toFixed(1)},${h - 2} L ${poly} L ${coords[coords.length - 1].x.toFixed(1)},${h - 2} Z`;
  const last = coords[coords.length - 1];
  const gid = `sp_${String(idSeed).replace(/[^a-zA-Z0-9_]/g, '')}`;
  return `<svg class="spark-svg" viewBox="0 0 ${w} ${h}" aria-hidden="true">
    <defs><linearGradient id="${gid}" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="${col}" stop-opacity="0.26"/><stop offset="100%" stop-color="${col}" stop-opacity="0"/></linearGradient></defs>
    <path d="${area}" fill="url(#${gid})"/>
    <polyline points="${poly}" fill="none" stroke="${col}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
    <circle cx="${last.x.toFixed(1)}" cy="${last.y.toFixed(1)}" r="2.6" fill="${col}"/>
  </svg>`;
}

function historyChartSVG(points) {
  if (!points || points.length < 2) {
    return `<div class="muted" style="padding:2.2rem 0;text-align:center;font-size:0.88rem">График появится, как только накопится больше замеров.</div>`;
  }
  const W = 680, H = 228, pL = 54, pR = 16, pT = 18, pB = 30;
  const vs = points.map((p) => p.players);
  const maxV = Math.max(...vs), minV = Math.min(...vs);
  const max = Math.max(5, maxV);
  const avgV = Math.round(vs.reduce((a, b) => a + b, 0) / vs.length);
  const span = points[points.length - 1].ts - points[0].ts;
  const fmt = (ts) => span > 86400
    ? new Date(ts * 1000).toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit' })
    : new Date(ts * 1000).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
  const cs = points.map((p, i) => ({
    x: pL + (i / (points.length - 1)) * (W - pL - pR),
    y: pT + (H - pT - pB) - (p.players / max) * (H - pT - pB),
    p,
  }));
  const peakY = pT + (H - pT - pB) - (maxV / max) * (H - pT - pB);
  const line = cs.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ');
  const area = `M ${cs[0].x.toFixed(1)},${H - pB} L ${line} L ${cs[cs.length - 1].x.toFixed(1)},${H - pB} Z`;
  const dotStep = Math.max(1, Math.floor(cs.length / 28));
  return `<svg class="chart-svg" viewBox="0 0 ${W} ${H}" role="img" aria-label="График онлайна">
    <defs><linearGradient id="spChartGrad" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="var(--emerald)" stop-opacity="0.3"/><stop offset="100%" stop-color="var(--emerald)" stop-opacity="0"/></linearGradient></defs>
    <line x1="${pL}" y1="${pT}" x2="${W - pR}" y2="${pT}" stroke="var(--border)" stroke-dasharray="3 3"/>
    <line x1="${pL}" y1="${(pT + H - pB) / 2}" x2="${W - pR}" y2="${(pT + H - pB) / 2}" stroke="var(--border)" stroke-dasharray="3 3"/>
    <line x1="${pL}" y1="${H - pB}" x2="${W - pR}" y2="${H - pB}" stroke="var(--border)"/>
    <line x1="${pL}" y1="${peakY.toFixed(1)}" x2="${W - pR}" y2="${peakY.toFixed(1)}" stroke="var(--gold)" stroke-dasharray="4 4" opacity="0.6"/>
    <text x="${pL - 8}" y="${pT + 4}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${nf.format(max)}</text>
    <text x="${pL - 8}" y="${(pT + H - pB) / 2 + 4}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${nf.format(Math.round(max / 2))}</text>
    <text x="${pL - 8}" y="${H - pB + 4}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">0</text>
    <text x="${pL}" y="${H - 7}" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${fmt(points[0].ts)}</text>
    <text x="${(W + pL - pR) / 2}" y="${H - 7}" text-anchor="middle" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${fmt(points[Math.floor(points.length / 2)].ts)}</text>
    <text x="${W - pR}" y="${H - 7}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${fmt(points[points.length - 1].ts)}</text>
    <path d="${area}" fill="url(#spChartGrad)"/>
    <polyline points="${line}" fill="none" stroke="var(--emerald)" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/>
    ${cs.filter((_, i) => i % dotStep === 0 || i === cs.length - 1).map((c) => `<circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="3.4" fill="var(--emerald)"><title>${fmt(c.p.ts)} — ${nf.format(c.p.players)} игроков</title></circle>`).join('')}
  </svg>
  <div class="chart-summary">
    <span>Минимум: <strong>${nf.format(minV)}</strong></span>
    <span>Среднее: <strong>${nf.format(avgV)}</strong></span>
    <span>Пик периода: <strong>${nf.format(maxV)}</strong></span>
    <span>Замеров: <strong>${points.length}</strong></span>
  </div>`;
}

// ---------- Тема ----------
function initTheme() {
  const saved = localStorage.getItem('mcmon_theme');
  if (saved === 'light' || saved === 'dark') document.documentElement.setAttribute('data-theme', saved);
  syncThemeIcons();
  el('btnTheme').addEventListener('click', () => {
    const cur = document.documentElement.getAttribute('data-theme');
    const sysDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    const next = (cur ? cur === 'dark' : sysDark) ? 'light' : 'dark';
    document.documentElement.setAttribute('data-theme', next);
    localStorage.setItem('mcmon_theme', next);
    syncThemeIcons();
  });
}
function syncThemeIcons() {
  const cur = document.documentElement.getAttribute('data-theme');
  const sysDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
  const dark = cur ? cur === 'dark' : sysDark;
  el('themeIconSun').hidden = dark;
  el('themeIconMoon').hidden = !dark;
}

// ---------- Навигация ----------
function switchView(view, pushPath = null) {
  state.view = view;
  ['catalog', 'server', 'collections', 'favorites', 'check', 'add'].forEach((v) => {
    const node = el(`view${v[0].toUpperCase()}${v.slice(1)}`);
    if (node) node.hidden = v !== view;
  });
  document.querySelectorAll('.nav-link').forEach((b) => {
    b.classList.toggle('active', b.dataset.nav === view || (view === 'server' && b.dataset.nav === 'catalog'));
  });
  if (pushPath !== null && location.pathname + location.search !== pushPath) {
    history.pushState({}, '', pushPath);
  }
  if (view === 'collections') loadCollections();
  if (view === 'favorites') loadFavorites();
}

function handleRoute() {
  const p = location.pathname;
  if (p === '/check') switchView('check');
  else if (p === '/add') switchView('add');
  else if (p === '/collections') switchView('collections');
  else if (p === '/favorites') switchView('favorites');
  else if (p.startsWith('/tag/')) {
    state.tag = decodeURIComponent(p.slice(5).replace(/\/$/, ''));
    switchView('catalog');
    loadTags(); loadServers();
  } else if (p.startsWith('/server/')) {
    const slug = decodeURIComponent(p.slice(8).replace(/\/$/, ''));
    if (slug) openServerPage(slug, false);
    else switchView('catalog');
  } else {
    const q = new URLSearchParams(location.search);
    if (q.has('q')) { state.q = q.get('q') || ''; el('searchInput').value = state.q; }
    if (q.has('region')) state.region = q.get('region') || '';
    if (q.has('edition')) state.edition = q.get('edition') || '';
    if (q.has('tag')) state.tag = q.get('tag') || '';
    if (q.has('sort')) { state.sort = q.get('sort') || 'fair'; el('sortSelect').value = state.sort; }
    if (q.get('online') === '1') { state.onlyOnline = true; el('chkOnlyOnline').checked = true; }
    syncFilterButtons();
    switchView('catalog');
  }
}

function syncFilterButtons() {
  document.querySelectorAll('[data-region]').forEach((b) => b.classList.toggle('active', b.dataset.region === state.region));
  document.querySelectorAll('[data-edition]').forEach((b) => b.classList.toggle('active', b.dataset.edition === state.edition));
}

// ---------- Данные каталога ----------
async function loadStats() {
  try {
    const { stats } = await api('/api/stats');
    el('heroSummary').innerHTML = `Каталог серверов Java и Bedrock с живым онлайном, подробными страницами, соцсетями и бесплатным голосованием.`;
    el('heroKpis').innerHTML = `
      <span class="kpi-chip"><span class="kpi-dot" aria-hidden="true"></span>Серверов: <strong>${nf.format(stats.totalServers)}</strong></span>
      <span class="kpi-chip"><span class="kpi-dot" aria-hidden="true"></span>Онлайн: <strong>${nf.format(stats.totalPlayers)}</strong></span>
      <span class="kpi-chip"><span class="kpi-dot gold" aria-hidden="true"></span>Зеркал склеено: <strong>${nf.format(stats.mirrorsMerged)}</strong></span>
      ${stats.avgLatencyMs ? `<span class="kpi-chip"><span class="kpi-dot sky" aria-hidden="true"></span>Пинг: <strong>${stats.avgLatencyMs} мс</strong></span>` : ''}
    `;
    el('lastPollInfo').textContent = stats.lastCheckedAt ? `Обновлено ${relTime(stats.lastCheckedAt)}` : '';
  } catch {}
}

async function loadTags() {
  try {
    const { tags } = await api('/api/tags');
    const shown = tags.filter((t) => t.slug !== 'java' && t.slug !== 'bedrock').slice(0, 14);
    el('tagsRow').innerHTML = `<button type="button" class="mode-pill ${state.tag === '' ? 'active' : ''}" data-tag="">Все режимы</button>` +
      shown.map((t) => `<button type="button" class="mode-pill ${state.tag === t.slug ? 'active' : ''}" data-tag="${esc(t.slug)}">${esc(t.name)} <span class="cnt">${t.count}</span></button>`).join('');
  } catch {}
}

async function loadServers() {
  const qs = new URLSearchParams({ page: String(state.page), pageSize: String(state.pageSize), sort: state.sort });
  if (state.q) qs.set('q', state.q);
  if (state.tag) qs.set('tag', state.tag);
  if (state.edition) qs.set('edition', state.edition);
  if (state.region) qs.set('region', state.region);
  if (state.onlyOnline) qs.set('online', '1');

  const list = el('serverList');
  try {
    const data = await api(`/api/servers?${qs}`);
    el('resultsCount').textContent = `Найдено: ${nf.format(data.total)}`;
    if (!data.items || !data.items.length) {
      list.innerHTML = `<div class="empty-state"><strong>Ничего не нашлось</strong>Попробуйте сбросить фильтры или изменить запрос.</div>`;
      el('pagination').innerHTML = '';
      return;
    }
    const base = (data.page - 1) * data.pageSize;
    list.innerHTML = data.items.map((srv, i) => renderCard(srv, base + i + 1, i)).join('');
    renderPagination(data.page, data.totalPages);
  } catch (e) {
    list.innerHTML = `<div class="empty-state">${esc(e.message)}</div>`;
  }
}

function renderCard(srv, rank, idx) {
  const rankCls = rank === 1 ? 'r1' : rank === 2 ? 'r2' : rank === 3 ? 'r3' : '';
  const ver = cleanVer(srv.version);
  const isBedrock = srv.edition === 'bedrock';
  const fav = isFav(srv.slug);
  const voteBadge = srv.votesMonth > 0 ? `<span class="pill pill-vote" title="Голосов за месяц">▲ ${nf.format(srv.votesMonth)}</span>` : '';
  const altBadge = srv.mirrorCount > 1 ? `<span class="pill pill-alt">${srv.mirrorCount} ${pluralAddr(srv.mirrorCount)}</span>` : '';
  const warnBadge = srv.fakeFlag ? `<span class="pill pill-warn" title="${esc(srv.fakeFlag)}">Уточняется</span>` : '';
  const shownOnline = srv.fakeFlag ? srv.fairPlayers : srv.playersOnline;
  const origOnline = srv.fakeFlag && srv.playersOnline > srv.fairPlayers ? `<span class="players-strike">${nf.format(srv.playersOnline)}</span>` : '';
  const modes = (srv.tags || []).filter((t) => t.slug !== 'java' && t.slug !== 'bedrock').slice(0, 4)
    .map((t) => `<button type="button" class="mode-tag" data-quick-tag="${esc(t.slug)}">${esc(t.name)}</button>`).join('');

  return `
    <article class="server-card ${srv.online ? '' : 'is-offline'}" id="card_${esc(srv.slug)}" style="--i:${Math.min(idx, 12)}">
      <div class="rank-num ${rankCls}">${rank}</div>
      ${avatarHTML(srv)}
      <div class="srv-info">
        <div class="srv-top">
          <a href="/server/${esc(srv.slug)}" class="srv-title" data-open-slug="${esc(srv.slug)}">${esc(srv.name)}</a>
          <span class="pill ${isBedrock ? 'pill-bedrock' : ''}">${isBedrock ? 'Bedrock' : 'Java'}</span>
          ${ver ? `<span class="pill pill-ver">${esc(ver)}</span>` : ''}
          ${altBadge}
          ${voteBadge}
          ${warnBadge}
        </div>
        <p class="srv-motd">${srv.motdHtml || esc(srv.motd || srv.description || 'Описание не указано')}</p>
        <div class="srv-modes">${modes}</div>
      </div>
      <div class="srv-trend">
        ${sparkSVG(srv.sparkline, srv.online, `${srv.slug}_${rank}`)}
        <span class="ping-label" data-card-ping="${esc(srv.slug)}">
          ${srv.online ? `<span class="ping-pip ${pingClass(srv.latencyMs)}" aria-hidden="true"></span>${srv.latencyMs || '—'} мс` : 'не в сети'}
        </span>
      </div>
      <div class="srv-action">
        <div class="online-row">
          <button type="button" class="icon-act" data-refresh-slug="${esc(srv.slug)}" title="Обновить онлайн сейчас" aria-label="Обновить онлайн ${esc(srv.name)}">${ICONS.refresh}</button>
          <button type="button" class="icon-act ${fav ? 'is-fav' : ''}" data-fav-slug="${esc(srv.slug)}" title="${fav ? 'Убрать из избранного' : 'В избранное'}" aria-label="Избранное">${ICONS.star(fav)}</button>
          <div class="players-line" data-card-online="${esc(srv.slug)}">
            <span class="status-dot ${srv.online ? 'on' : 'off'}" aria-hidden="true"></span>
            <span class="players-count">${srv.online ? nf.format(shownOnline) : 'off'}</span>
            ${srv.online && srv.playersMax ? `<span class="players-cap">/ ${nf.format(srv.playersMax)}</span>` : ''}
            ${origOnline}
          </div>
        </div>
        <button type="button" class="ip-copy" data-copy-ip="${esc(srv.primaryAddress)}" title="Скопировать IP">
          <span class="ip-copy-text">${esc(srv.primaryAddress)}</span>
          ${ICONS.copy}
        </button>
      </div>
    </article>
  `;
}

function renderPagination(page, totalPages) {
  const nav = el('pagination');
  if (totalPages <= 1) { nav.innerHTML = ''; return; }
  const out = [`<button type="button" class="page-btn" data-page="${page - 1}" ${page <= 1 ? 'disabled' : ''} aria-label="Предыдущая">←</button>`];
  for (let i = 1; i <= totalPages; i++) {
    if (i === 1 || i === totalPages || Math.abs(i - page) <= 2) {
      out.push(`<button type="button" class="page-btn ${i === page ? 'active' : ''}" data-page="${i}" ${i === page ? 'aria-current="page"' : ''}>${i}</button>`);
    } else if (Math.abs(i - page) === 3) {
      out.push(`<span class="muted" style="align-self:center;padding:0 4px">…</span>`);
    }
  }
  out.push(`<button type="button" class="page-btn" data-page="${page + 1}" ${page >= totalPages ? 'disabled' : ''} aria-label="Следующая">→</button>`);
  nav.innerHTML = out.join('');
}

// ---------- Живое обновление онлайна на карточке ----------
async function refreshCardInline(slug, btn) {
  btn.classList.add('spinning');
  btn.disabled = true;
  try {
    const { server: upd } = await api(`/api/servers/${encodeURIComponent(slug)}/refresh`, { method: 'POST' });
    const onBox = document.querySelector(`[data-card-online="${CSS.escape(slug)}"]`);
    if (onBox) {
      const shown = upd.fakeFlag ? upd.fairPlayers : upd.playersOnline;
      onBox.innerHTML = `
        <span class="status-dot ${upd.online ? 'on' : 'off'}" aria-hidden="true"></span>
        <span class="players-count">${upd.online ? nf.format(shown) : 'off'}</span>
        ${upd.online && upd.playersMax ? `<span class="players-cap">/ ${nf.format(upd.playersMax)}</span>` : ''}
      `;
    }
    const pingBox = document.querySelector(`[data-card-ping="${CSS.escape(slug)}"]`);
    if (pingBox) {
      pingBox.innerHTML = upd.online ? `<span class="ping-pip ${pingClass(upd.latencyMs)}" aria-hidden="true"></span>${upd.latencyMs || '—'} мс` : 'не в сети';
    }
    showToast(`${upd.name}: ${upd.online ? `${nf.format(upd.playersOnline)} игроков, ${upd.latencyMs} мс` : 'не в сети'}`);
  } catch (e) {
    showToast(e.message);
  } finally {
    btn.classList.remove('spinning');
    btn.disabled = false;
  }
}

// ---------- Отдельная страница сервера (/server/{slug}) ----------
async function openServerPage(slug, pushURL = true) {
  state.currentSlug = slug;
  state.currentRange = '24h';
  switchView('server', pushURL ? `/server/${slug}` : null);
  el('serverPageRoot').innerHTML = `<div class="skeleton-card" style="block-size:180px;margin-bottom:14px"></div><div class="skeleton-card" style="block-size:280px"></div>`;
  window.scrollTo({ top: 0, behavior: 'instant' });
  await loadServerPageData(slug, state.currentRange);
}

async function loadServerPageData(slug, rangeKey, keepExisting = false) {
  try {
    const data = await api(`/api/servers/${encodeURIComponent(slug)}?range=${rangeKey}`);
    renderServerPage(data.server, data.history, data.similar || [], rangeKey);
  } catch (e) {
    if (keepExisting) {
      toast(e.message || 'Не удалось загрузить период графика');
      return;
    }
    el('serverPageRoot').innerHTML = `<div class="empty-state"><strong>Сервер не найден</strong><p>${esc(e.message)}</p><button type="button" class="btn-primary" data-nav="catalog">Вернуться в каталог</button></div>`;
  }
}

function buildEmbedCode(srv, mode) {
  const origin = location.origin;
  const pageUrl = `${origin}/server/${srv.slug}`;
  const imgUrl = `${origin}/banner/${srv.slug}.svg`;
  if (mode === 'md') return `[![${srv.name}](${imgUrl})](${pageUrl})`;
  if (mode === 'bb') return `[url=${pageUrl}][img]${imgUrl}[/img][/url]`;
  return `<a href="${pageUrl}" target="_blank" rel="noopener"><img src="${imgUrl}" alt="${srv.name}" width="468" height="64"></a>`;
}

function renderSocialButtons(srv) {
  const items = [];
  if (srv.website) items.push(`<a class="social-btn" href="${esc(srv.website)}" target="_blank" rel="noopener noreferrer">${ICONS.globe}<span>Сайт</span></a>`);
  if (srv.discord) items.push(`<a class="social-btn discord" href="${esc(srv.discord)}" target="_blank" rel="noopener noreferrer">${ICONS.discord}<span>Discord</span></a>`);
  if (srv.telegram) items.push(`<a class="social-btn telegram" href="${esc(srv.telegram)}" target="_blank" rel="noopener noreferrer">${ICONS.telegram}<span>Telegram</span></a>`);
  if (srv.vk) items.push(`<a class="social-btn vk" href="${esc(srv.vk)}" target="_blank" rel="noopener noreferrer">${ICONS.vk}<span>VK</span></a>`);
  if (srv.youtube) items.push(`<a class="social-btn youtube" href="${esc(srv.youtube)}" target="_blank" rel="noopener noreferrer">${ICONS.youtube}<span>YouTube</span></a>`);
  if (!items.length) {
    return `<span class="muted" style="font-size:0.82rem">Соцсети пока не указаны — вы можете добавить их в форме справа.</span>`;
  }
  return items.join('');
}

function renderServerPage(srv, hist, similar, rangeKey) {
  document.title = `${srv.name} (${srv.primaryAddress}) — онлайн, график и соцсети | МайнИндекс`;
  const ver = cleanVer(srv.version);
  const isBedrock = srv.edition === 'bedrock';
  const fav = isFav(srv.slug);
  const mirrors = srv.mirrors && srv.mirrors.length ? srv.mirrors : [{ address: srv.primaryAddress, isPrimary: true }];
  const regLabel = srv.region === 'ru' ? 'Россия и СНГ' : 'Зарубежный';
  const embedStr = buildEmbedCode(srv, state.embedMode);

  el('serverPageRoot').innerHTML = `
    <nav class="breadcrumbs" aria-label="Путь">
      <a href="/" data-nav="catalog">← Все сервера</a>
      <span>/</span>
      <button type="button" data-filter-region="${esc(srv.region)}">${regLabel}</button>
      <span>/</span>
      <span style="color:var(--text);font-weight:700">${esc(srv.name)}</span>
    </nav>

    <section class="sp-hero">
      <div class="sp-hero-top">
        <div class="sp-identity">
          ${avatarHTML(srv, 'xl')}
          <div class="sp-titles">
            <h1>${esc(srv.name)}</h1>
            <div class="sp-badges">
              <span class="pill" style="display:inline-flex;align-items:center;gap:0.35rem">
                <span class="status-dot ${srv.online ? 'on' : 'off'}" aria-hidden="true"></span>
                ${srv.online ? 'В сети' : 'Не в сети'}
              </span>
              <span class="pill ${isBedrock ? 'pill-bedrock' : ''}">${isBedrock ? 'Bedrock' : 'Java'}</span>
              ${ver ? `<span class="pill pill-ver">${esc(ver)}</span>` : ''}
              <span class="pill">${regLabel}</span>
              ${srv.mirrorCount > 1 ? `<span class="pill pill-alt">${srv.mirrorCount} ${pluralAddr(srv.mirrorCount)}</span>` : ''}
              <span class="muted" style="font-size:0.78rem">Проверено ${relTime(srv.lastCheckedAt)}</span>
            </div>
          </div>
        </div>

        <div class="sp-actions">
          <button type="button" class="sp-ip-btn" data-copy-ip="${esc(srv.primaryAddress)}">${esc(srv.primaryAddress)} ${ICONS.copy}</button>
          <button type="button" class="btn-secondary" id="btnSpRefresh">${ICONS.refresh}<span>Обновить</span></button>
          <button type="button" class="btn-secondary ${fav ? 'is-fav' : ''}" id="btnSpFav" data-fav-slug="${esc(srv.slug)}">${ICONS.star(fav)}<span>${fav ? 'В избранном' : 'В избранное'}</span></button>
          <button type="button" class="btn-secondary" id="btnSpShare">Поделиться</button>
        </div>
      </div>

      <div class="socials-bar">
        ${renderSocialButtons(srv)}
      </div>
    </section>

    ${srv.fakeFlag ? `<div class="notice err show" style="margin-bottom:1rem">${esc(srv.fakeFlag)}. В рейтинге учитывается честная оценка <strong>${nf.format(srv.fairPlayers)}</strong> вместо ${nf.format(srv.playersOnline)}.</div>` : ''}

    <div class="sp-metrics">
      <div class="sp-stat"><span>Сейчас играют</span><strong>${srv.online ? nf.format(srv.playersOnline) : '0'}</strong><small>из ${nf.format(srv.playersMax || 0)}</small></div>
      <div class="sp-stat"><span>Рекорд онлайна</span><strong>${nf.format(srv.peakPlayers)}</strong><small>за всё время</small></div>
      <div class="sp-stat"><span>Средний за 24 ч.</span><strong>${nf.format(srv.avgPlayers24h)}</strong><small>игроков</small></div>
      <div class="sp-stat"><span>Пинг</span><strong>${srv.online ? `${srv.latencyMs} мс` : '—'}</strong><small>${srv.online && srv.latencyMs < 65 ? 'отличный' : srv.online ? 'стабильный' : 'нет ответа'}</small></div>
      <div class="sp-stat"><span>Стабильность</span><strong>${Math.round(srv.uptimePct)}%</strong><small>${srv.checksTotal} проверок</small></div>
      <div class="sp-stat"><span>Голосов</span><strong id="spVotesTop">${nf.format(srv.votesMonth || 0)}</strong><small>за месяц</small></div>
    </div>

    <div class="sp-layout">
      <div class="sp-main">
        <div class="panel">
          <div class="panel-head">
            <h2>График онлайна</h2>
            <div class="segmented" role="group" aria-label="Период графика">
              ${[['24h', 'День'], ['7d', 'Неделя'], ['30d', 'Месяц'], ['all', 'Всё время']].map(([k, lbl]) =>
                `<button type="button" class="seg-btn ${rangeKey === k ? 'active' : ''}" data-range="${k}">${lbl}</button>`
              ).join('')}
            </div>
          </div>
          ${historyChartSVG(hist)}
        </div>

        <div class="panel">
          <h2>Как отображается в игре</h2>
          <div class="motd-panel">${srv.motdHtml || esc(srv.motd || '—')}</div>
        </div>

        <div class="panel">
          <h2>О сервере и режимах</h2>
          <p style="margin:0;color:var(--muted);font-size:0.94rem;line-height:1.58">${esc(srv.description || 'Подробное описание пока не добавлено. Посмотрите режимы ниже или дополните карточку в блоке справа.')}</p>
          <div class="srv-modes">
            ${(srv.tags || []).map((t) => `<button type="button" class="mode-tag" data-quick-tag="${esc(t.slug)}">${esc(t.name)}</button>`).join('')}
          </div>
        </div>

        <div class="panel">
          <div class="panel-head">
            <h2>Баннер для сайта и форума</h2>
            <div class="segmented" role="group" aria-label="Формат кода">
              <button type="button" class="seg-btn ${state.embedMode === 'html' ? 'active' : ''}" data-embed="html">HTML</button>
              <button type="button" class="seg-btn ${state.embedMode === 'md' ? 'active' : ''}" data-embed="md">Markdown</button>
              <button type="button" class="seg-btn ${state.embedMode === 'bb' ? 'active' : ''}" data-embed="bb">BBCode</button>
            </div>
          </div>
          <img class="banner-preview" src="/banner/${esc(srv.slug)}.svg" alt="Живой баннер ${esc(srv.name)}" width="468" height="64">
          <div class="embed-code">
            <code id="embedSnippet">${esc(embedStr)}</code>
            <button type="button" class="btn-secondary btn-sm" id="btnCopyEmbed">Копировать</button>
          </div>
        </div>
      </div>

      <aside class="sp-side">
        <div class="panel vote-card">
          <div style="display:flex;justify-content:space-between;align-items:flex-end;gap:1rem">
            <div>
              <h2 style="margin-bottom:0.2rem">Голосование</h2>
              <span class="muted" style="font-size:0.82rem">Можно раз в 12 часов</span>
            </div>
            <div class="vote-count-big" id="spVotesSide">${nf.format(srv.votesMonth || 0)}</div>
          </div>
          <form class="vote-form" id="spVoteForm">
            <input type="text" id="spVoteNick" placeholder="Ник в игре (необязательно)" maxlength="24" autocomplete="off">
            <button type="submit" class="btn-primary" id="btnSpVote">▲ Проголосовать за сервер</button>
          </form>
        </div>

        <div class="panel">
          <h2>Адреса для входа</h2>
          <div class="addr-list">
            ${mirrors.map((m) => `<button type="button" class="addr-item" data-copy-ip="${esc(m.address)}"><span>${esc(m.address)}</span><span class="muted" style="font-size:0.72rem">${m.isPrimary ? 'основной ★' : 'доп. адрес'}</span></button>`).join('')}
          </div>
        </div>

        <div class="panel">
          <details>
            <summary style="cursor:pointer;font-weight:800;font-size:0.96rem">Указать соцсети или обновить описание</summary>
            <form id="suggestForm" class="bulk-inner" style="margin-top:0.85rem">
              <label class="field"><span>Discord</span><input type="text" id="sgDiscord" placeholder="https://discord.gg/..." value="${esc(srv.discord || '')}"></label>
              <label class="field"><span>Telegram</span><input type="text" id="sgTelegram" placeholder="https://t.me/..." value="${esc(srv.telegram || '')}"></label>
              <label class="field"><span>VK</span><input type="text" id="sgVK" placeholder="https://vk.com/..." value="${esc(srv.vk || '')}"></label>
              <label class="field"><span>YouTube</span><input type="text" id="sgYouTube" placeholder="https://youtube.com/@..." value="${esc(srv.youtube || '')}"></label>
              <label class="field"><span>Сайт</span><input type="text" id="sgWebsite" placeholder="https://..." value="${esc(srv.website || '')}"></label>
              <label class="field"><span>Описание</span><textarea id="sgDesc" rows="2" placeholder="Коротко о сервере...">${esc(srv.description || '')}</textarea></label>
              <label class="field"><span>Контакт для связи</span><input type="text" id="sgContact" placeholder="@telegram или почта"></label>
              <button type="submit" class="btn-secondary" id="btnSgSend">Отправить</button>
              <div id="sgFeedback" class="notice" role="status"></div>
            </form>
          </details>
        </div>
      </aside>
    </div>

    ${similar.length ? `
      <section class="similar-section">
        <h2>Похожие сервера</h2>
        <div class="similar-grid">
          ${similar.map((x) => `
            <a href="/server/${esc(x.slug)}" class="mini-card" data-open-slug="${esc(x.slug)}">
              ${avatarHTML(x, 'sm')}
              <div class="mini-card-body">
                <div class="mini-card-name">${esc(x.name)}</div>
                <div class="mini-card-meta">${nf.format(x.playersOnline)} онлайн · ${x.latencyMs || '—'} мс</div>
              </div>
            </a>
          `).join('')}
        </div>
      </section>
    ` : ''}
  `;

  el('btnSpRefresh')?.addEventListener('click', async (ev) => {
    const b = ev.currentTarget;
    b.disabled = true; b.innerHTML = `${ICONS.refresh}<span>Проверяем...</span>`; b.classList.add('spinning');
    try {
      const r = await api(`/api/servers/${encodeURIComponent(srv.slug)}/refresh`, { method: 'POST' });
      showToast(`Обновлено: ${r.server.online ? `${nf.format(r.server.playersOnline)} игроков, ${r.server.latencyMs} мс` : 'не в сети'}`);
      renderServerPage(r.server, r.history, similar, '24h');
    } catch (err) {
      showToast(err.message);
      b.disabled = false; b.classList.remove('spinning'); b.innerHTML = `${ICONS.refresh}<span>Обновить</span>`;
    }
  });

  el('btnSpShare')?.addEventListener('click', () => copyText(`${location.origin}/server/${srv.slug}`));
  el('btnCopyEmbed')?.addEventListener('click', () => copyText(buildEmbedCode(srv, state.embedMode)));

  el('spVoteForm')?.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const b = el('btnSpVote'); b.disabled = true; b.textContent = 'Отправляем...';
    try {
      const r = await api(`/api/servers/${encodeURIComponent(srv.slug)}/vote`, { method: 'POST', body: JSON.stringify({ nickname: el('spVoteNick').value.trim() }) });
      el('spVotesTop').textContent = nf.format(r.votesMonth);
      el('spVotesSide').textContent = nf.format(r.votesMonth);
      b.textContent = 'Голос учтён!';
      showToast('Спасибо! Ваш голос учтён');
    } catch (err) {
      showToast(err.message);
      b.disabled = false; b.textContent = '▲ Проголосовать за сервер';
    }
  });

  el('suggestForm')?.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const fb = el('sgFeedback'), b = el('btnSgSend');
    fb.className = 'notice'; b.disabled = true; b.textContent = 'Отправляем...';
    try {
      const r = await api(`/api/servers/${encodeURIComponent(srv.slug)}/suggest`, {
        method: 'POST',
        body: JSON.stringify({
          website: el('sgWebsite').value.trim(),
          discord: el('sgDiscord').value.trim(),
          telegram: el('sgTelegram').value.trim(),
          vk: el('sgVK').value.trim(),
          youtube: el('sgYouTube').value.trim(),
          description: el('sgDesc').value.trim(),
          contact: el('sgContact').value.trim(),
        }),
      });
      fb.className = 'notice ok show'; fb.textContent = r.message;
    } catch (err) {
      fb.className = 'notice err show'; fb.textContent = err.message;
    } finally { b.disabled = false; b.textContent = 'Отправить'; }
  });

  document.querySelectorAll('[data-embed]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.embedMode = btn.dataset.embed;
      document.querySelectorAll('[data-embed]').forEach((x) => x.classList.toggle('active', x.dataset.embed === state.embedMode));
      el('embedSnippet').textContent = buildEmbedCode(srv, state.embedMode);
    });
  });
}

// ---------- Подборки (/collections) ----------
async function loadCollections() {
  const grid = el('collectionsGrid');
  grid.innerHTML = `<div class="skeleton-card" style="block-size:160px"></div><div class="skeleton-card" style="block-size:160px"></div>`;
  try {
    const { items } = await api('/api/collections');
    grid.innerHTML = (items || []).map((c) => `
      <button type="button" class="col-card" data-collection-q="${esc(c.filterQuery)}">
        <div class="col-top">
          <h2>${esc(c.title)}</h2>
          <div class="avatar-stack">
            ${(c.previewNames || []).map((nm, i) => avatarHTML({ name: nm, favicon: (c.previewIcons || [])[i] || '' }, 'sm')).join('')}
          </div>
        </div>
        <p>${esc(c.subtitle)}</p>
        <div class="col-stats">
          <span>Серверов: <strong>${nf.format(c.serverCount)}</strong></span>
          <span>Онлайн: <strong>${nf.format(c.playersTotal)}</strong></span>
        </div>
      </button>
    `).join('');
  } catch (e) {
    grid.innerHTML = `<div class="empty-state">${esc(e.message)}</div>`;
  }
}

// ---------- Избранное (/favorites) ----------
async function loadFavorites() {
  const box = el('favoritesList');
  const btn = el('btnRefreshAllFavs');
  if (!state.favs.length) {
    btn.hidden = true;
    box.innerHTML = `<div class="empty-state"><strong>Пока пусто</strong>Нажмите звёздочку на любом сервере, чтобы следить за его онлайном здесь.</div>`;
    return;
  }
  btn.hidden = false;
  try {
    const data = await api(`/api/servers?slugs=${encodeURIComponent(state.favs.join(','))}&pageSize=50`);
    if (!data.items || !data.items.length) {
      box.innerHTML = `<div class="empty-state"><strong>Сохранённые сервера не найдены</strong></div>`;
      return;
    }
    box.innerHTML = data.items.map((srv, i) => renderCard(srv, i + 1, i)).join('');
  } catch (e) {
    box.innerHTML = `<div class="empty-state">${esc(e.message)}</div>`;
  }
}

// ---------- Проверка IP ----------
async function runCheck(addr, edition) {
  const out = el('checkResult'), btn = el('btnRunCheck');
  btn.disabled = true; btn.textContent = 'Проверяем...';
  out.innerHTML = `<div class="muted">Проверяем ${esc(addr)}...</div>`;
  try {
    const { result, suggestedTags, socials } = await api('/api/servers/ping', { method: 'POST', body: JSON.stringify({ address: addr, edition }) });
    if (!result.online) {
      out.innerHTML = `<div class="check-card"><strong style="color:var(--red)">Сервер сейчас недоступен</strong><p class="muted" style="margin:0">Проверьте адрес и повторите попытку позже.</p></div>`;
      return;
    }
    const ver = cleanVer(result.version);
    out.innerHTML = `
      <div class="check-card">
        <div class="sp-identity" style="flex:none">
          ${avatarHTML({ name: result.host, primaryAddress: result.address, favicon: result.favicon })}
          <div>
            <h2 style="margin:0;font-size:1.28rem">${esc(result.address)}</h2>
            <div class="sp-badges" style="margin-top:0.25rem">
              <span class="pill" style="display:inline-flex;align-items:center;gap:0.3rem"><span class="status-dot on"></span>В сети</span>
              <span class="pill ${result.edition === 'bedrock' ? 'pill-bedrock' : ''}">${result.edition === 'bedrock' ? 'Bedrock' : 'Java'}</span>
              ${ver ? `<span class="pill pill-ver">${esc(ver)}</span>` : ''}
            </div>
          </div>
        </div>
        <div class="sp-metrics" style="grid-template-columns:repeat(4,minmax(0,1fr));margin:0">
          <div class="sp-stat"><span>Онлайн</span><strong>${nf.format(result.playersOnline)}</strong><small>из ${nf.format(result.playersMax)}</small></div>
          <div class="sp-stat"><span>Задержка</span><strong>${result.latencyMs} мс</strong></div>
          <div class="sp-stat"><span>Версия</span><strong>${esc(ver || '—')}</strong></div>
          <div class="sp-stat"><span>Платформа</span><strong>${result.edition === 'bedrock' ? 'Bedrock' : 'Java'}</strong></div>
        </div>
        <div class="motd-panel">${result.motdHtml || esc(result.motd || '—')}</div>
        ${socials ? `<div class="socials-bar" style="border:0;padding:0">${renderSocialButtons(socials)}</div>` : ''}
        <div class="srv-modes">${(suggestedTags || []).filter((t) => t.slug !== 'java' && t.slug !== 'bedrock').map((t) => `<span class="mode-tag">${esc(t.name)}</span>`).join('')}</div>
        <div class="sp-actions">
          <button type="button" class="btn-primary" id="btnAddChecked">Добавить в каталог</button>
          <button type="button" class="btn-secondary" data-copy-ip="${esc(result.address)}">Скопировать IP</button>
        </div>
      </div>
    `;
    el('btnAddChecked')?.addEventListener('click', async (ev) => {
      const b = ev.currentTarget; b.disabled = true; b.textContent = 'Добавляем...';
      try {
        const res = await api('/api/servers', { method: 'POST', body: JSON.stringify({ address: result.address, edition: result.edition, region: 'ru' }) });
        showToast(res.mergedMirror ? 'Адрес добавлен к существующему серверу' : 'Сервер добавлен!');
        loadStats(); loadTags(); loadServers();
        openServerPage(res.server.slug);
      } catch (err) { showToast(err.message); b.disabled = false; b.textContent = 'Добавить в каталог'; }
    });
  } catch (e) {
    out.innerHTML = `<div class="notice err show">${esc(e.message)}</div>`;
  } finally { btn.disabled = false; btn.textContent = 'Проверить'; }
}

// ---------- События ----------
function bindEvents() {
  document.addEventListener('keydown', (e) => {
    if (e.key === '/' && state.view === 'catalog' && !['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName)) {
      e.preventDefault(); el('searchInput').focus();
    }
  });

  let timer;
  el('searchInput').addEventListener('input', (e) => {
    const val = e.target.value;
    el('btnClearSearch').hidden = !val; el('searchKbd').hidden = Boolean(val);
    clearTimeout(timer);
    timer = setTimeout(() => { state.q = val.trim(); state.page = 1; loadServers(); }, 180);
  });
  el('btnClearSearch').addEventListener('click', () => {
    el('searchInput').value = ''; el('btnClearSearch').hidden = true; el('searchKbd').hidden = false;
    state.q = ''; state.page = 1; loadServers(); el('searchInput').focus();
  });

  el('sortSelect').addEventListener('change', (e) => { state.sort = e.target.value; state.page = 1; loadServers(); });
  el('chkOnlyOnline').addEventListener('change', (e) => { state.onlyOnline = e.target.checked; state.page = 1; loadServers(); });

  el('btnRefreshAllFavs').addEventListener('click', async () => {
    const btns = Array.from(el('favoritesList').querySelectorAll('[data-refresh-slug]'));
    for (const b of btns.slice(0, 12)) await refreshCardInline(b.dataset.refreshSlug, b);
  });

  document.addEventListener('click', (e) => {
    const nav = e.target.closest('[data-nav]');
    if (nav) {
      e.preventDefault();
      const target = nav.dataset.nav;
      if (target === 'catalog') {
        state.tag = '';
        switchView('catalog', '/');
        loadTags(); loadServers();
      } else {
        switchView(target, `/${target}`);
      }
      window.scrollTo({ top: 0, behavior: 'smooth' });
      return;
    }
    const ed = e.target.closest('[data-edition]');
    if (ed) { state.edition = ed.dataset.edition; state.page = 1; syncFilterButtons(); loadServers(); return; }
    const rg = e.target.closest('[data-region]');
    if (rg) { state.region = rg.dataset.region; state.page = 1; syncFilterButtons(); loadServers(); return; }
    const fr = e.target.closest('[data-filter-region]');
    if (fr) { state.region = fr.dataset.filterRegion; state.tag = ''; state.page = 1; syncFilterButtons(); switchView('catalog', `/?region=${state.region}`); loadTags(); loadServers(); return; }
    const tagBtn = e.target.closest('[data-tag]');
    if (tagBtn) { state.tag = tagBtn.dataset.tag; state.page = 1; history.pushState({}, '', state.tag ? `/tag/${state.tag}` : '/'); loadTags(); loadServers(); return; }
    const qt = e.target.closest('[data-quick-tag]');
    if (qt) { e.preventDefault(); state.tag = qt.dataset.quickTag; state.page = 1; switchView('catalog', `/tag/${state.tag}`); loadTags(); loadServers(); window.scrollTo({ top: 0, behavior: 'smooth' }); return; }
    const col = e.target.closest('[data-collection-q]');
    if (col) {
      const p = new URLSearchParams(col.dataset.collectionQ);
      state.q = ''; state.tag = p.get('tag') || ''; state.region = p.get('region') || '';
      state.edition = p.get('edition') || ''; state.sort = p.get('sort') || 'fair';
      state.onlyOnline = p.get('online') === '1'; state.page = 1;
      el('searchInput').value = ''; el('sortSelect').value = state.sort; el('chkOnlyOnline').checked = state.onlyOnline;
      syncFilterButtons(); switchView('catalog', `/?${p}`); loadTags(); loadServers(); window.scrollTo({ top: 0, behavior: 'smooth' }); return;
    }
    const refBtn = e.target.closest('[data-refresh-slug]');
    if (refBtn) { e.preventDefault(); e.stopPropagation(); refreshCardInline(refBtn.dataset.refreshSlug, refBtn); return; }
    const favBtn = e.target.closest('[data-fav-slug]');
    if (favBtn) {
      e.preventDefault(); e.stopPropagation();
      const slug = favBtn.dataset.favSlug;
      toggleFav(slug);
      const nowFav = isFav(slug);
      favBtn.classList.toggle('is-fav', nowFav);
      if (favBtn.classList.contains('icon-act')) favBtn.innerHTML = ICONS.star(nowFav);
      else favBtn.innerHTML = `${ICONS.star(nowFav)}<span>${nowFav ? 'В избранном' : 'В избранное'}</span>`;
      if (state.view === 'favorites') loadFavorites();
      return;
    }
    const cp = e.target.closest('[data-copy-ip]');
    if (cp) { e.preventDefault(); copyText(cp.dataset.copyIp, cp); return; }
    const op = e.target.closest('[data-open-slug]');
    if (op) { e.preventDefault(); openServerPage(op.dataset.openSlug); return; }
    const pg = e.target.closest('[data-page]');
    if (pg && !pg.disabled) { state.page = Number(pg.dataset.page); loadServers(); window.scrollTo({ top: 0, behavior: 'smooth' }); return; }
    const rbtn = e.target.closest('[data-range]');
    if (rbtn && state.currentSlug) { state.currentRange = rbtn.dataset.range; loadServerPageData(state.currentSlug, state.currentRange, true); return; }
    const qip = e.target.closest('[data-quick-ip]');
    if (qip) { el('checkAddress').value = qip.dataset.quickIp; runCheck(qip.dataset.quickIp, el('checkEdition').value); }
  });

  el('checkForm').addEventListener('submit', (e) => { e.preventDefault(); runCheck(el('checkAddress').value.trim(), el('checkEdition').value); });

  el('addServerForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const fb = el('addFeedback'), btn = el('btnAddServer');
    fb.className = 'notice'; btn.disabled = true; btn.textContent = 'Проверяем...';
    try {
      const r = await api('/api/servers', {
        method: 'POST',
        body: JSON.stringify({
          address: el('addAddress').value.trim(),
          name: el('addName').value.trim(),
          edition: el('addEdition').value,
          region: el('addRegion').value,
          description: el('addDesc').value.trim(),
          website: el('addWebsite').value.trim(),
          discord: el('addDiscord').value.trim(),
          telegram: el('addTelegram').value.trim(),
          vk: el('addVK').value.trim(),
          youtube: el('addYouTube').value.trim(),
        }),
      });
      fb.className = 'notice ok show';
      fb.textContent = r.mergedMirror
        ? `Этот сервер уже есть в каталоге — адрес прикреплён к «${r.server.name}».`
        : `Сервер «${r.server.name}» добавлен! Сейчас онлайн: ${nf.format(r.server.playersOnline)}.`;
      e.target.reset(); loadStats(); loadTags(); loadServers();
    } catch (err) { fb.className = 'notice err show'; fb.textContent = err.message; }
    finally { btn.disabled = false; btn.textContent = 'Добавить в каталог'; }
  });

  el('bulkForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const fb = el('bulkFeedback'), btn = el('btnBulkImport');
    fb.className = 'notice'; btn.disabled = true; btn.textContent = 'Проверяем адреса...';
    try {
      const r = await api('/api/indexer/bulk', {
        method: 'POST',
        body: JSON.stringify({ list: el('bulkList').value, edition: el('bulkEdition').value, region: el('bulkRegion').value }),
      });
      fb.className = 'notice ok show';
      fb.textContent = `Готово: добавлено ${r.created}, обновлено ${r.updated}, объединено ${r.merged}, недоступно ${r.skipped}.`;
      loadStats(); loadTags(); loadServers();
    } catch (err) { fb.className = 'notice err show'; fb.textContent = err.message; }
    finally { btn.disabled = false; btn.textContent = 'Проверить и добавить'; }
  });

  window.addEventListener('popstate', handleRoute);
}

initTheme();
syncFavBadge();
bindEvents();
handleRoute();
loadStats();
if (state.view === 'catalog') { loadTags(); loadServers(); }
