// МайнИндекс — клиентская часть каталога серверов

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
};

const el = (id) => document.getElementById(id);
const nf = new Intl.NumberFormat('ru-RU');

const fallbackPalette = [
  '#15803d', '#0f766e', '#0369a1', '#b45309', '#be123c', '#334155',
];

const COPY_ICON = `<svg class="ip-copy-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>`;
const CHECK_ICON = `<svg class="ip-copy-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`;

function esc(s) {
  return String(s ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

function hashColor(name) {
  let h = 0;
  for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) | 0;
  return fallbackPalette[Math.abs(h) % fallbackPalette.length];
}

// Strip legacy color codes and promo spam stuffed into server version fields.
function cleanVer(raw) {
  let s = String(raw || '')
    .replace(/§x(§[0-9a-fA-F]){6}/g, '')
    .replace(/§[0-9a-fk-orA-FK-OR]/g, '')
    .replace(/&#[0-9a-fA-F]{6}/g, '')
    .trim();
  if (!s) return '';
  if (/[а-яА-ЯёЁ]|промо|донат|токен|онлайн|вайп|wipe|promo|free|sale|➪|\/[a-z]/i.test(s)) {
    return '';
  }
  const range = s.match(/(\d+\.\d+(?:\.\d+|\.x)?\s*(?:[-–—,/]\s*\d+\.\d+(?:\.\d+|\.x)?\+?|\+)?)/);
  if (range) {
    return range[1].replace(/\s*[-–—]\s*/g, '–').replace(/\s+/g, ' ').trim();
  }
  return s.length <= 18 ? s : '';
}

function relTime(iso) {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime()) || d.getFullYear() < 2000) return '—';
  const sec = Math.max(0, Math.round((Date.now() - d.getTime()) / 1000));
  if (sec < 15) return 'только что';
  if (sec < 60) return `${sec} сек. назад`;
  const min = Math.round(sec / 60);
  if (min < 60) return `${min} мин. назад`;
  return `${Math.round(min / 60)} ч. назад`;
}

let toastTimer;
function showToast(msg) {
  const t = el('toast');
  t.textContent = msg;
  t.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.hidden = true; }, 2000);
}

async function copyIP(ip, btn) {
  try {
    await navigator.clipboard.writeText(ip);
  } catch {
    const ta = document.createElement('textarea');
    ta.value = ip;
    document.body.appendChild(ta);
    ta.select();
    document.execCommand('copy');
    ta.remove();
  }
  showToast(`IP скопирован: ${ip}`);
  if (btn && btn.classList.contains('ip-copy')) {
    const orig = btn.innerHTML;
    btn.classList.add('copied');
    btn.innerHTML = `<span class="ip-copy-text">Скопировано</span>${CHECK_ICON}`;
    setTimeout(() => {
      btn.classList.remove('copied');
      btn.innerHTML = orig;
    }, 1300);
  }
}

async function api(url, opts = {}) {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...(opts.headers || {}) },
    ...opts,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || 'Не удалось выполнить запрос');
  return data;
}

function avatarHTML(srv) {
  if (srv.favicon && srv.favicon.startsWith('data:image/')) {
    return `<div class="srv-avatar"><img src="${esc(srv.favicon)}" alt="${esc(srv.name)}" loading="lazy" width="64" height="64"></div>`;
  }
  const letters = (srv.name || srv.primaryAddress || 'M').replace(/[^a-zA-Zа-яА-Я0-9]/g, '').slice(0, 2).toUpperCase() || 'MC';
  const bg = hashColor(srv.name || srv.primaryAddress || 'M');
  return `<div class="srv-avatar" aria-hidden="true"><div class="srv-avatar-fallback" style="background:linear-gradient(155deg, ${bg}, color-mix(in oklab, ${bg} 75%, #000))">${esc(letters)}</div></div>`;
}

function sparkSVG(points, online, idSeed) {
  const w = 112, h = 34, pad = 4;
  const col = online ? 'var(--emerald)' : 'var(--red)';
  if (!points || points.length < 2) {
    return `<svg class="spark-svg" viewBox="0 0 ${w} ${h}" aria-hidden="true">
      <line x1="4" y1="${online ? h / 2 : h - 7}" x2="${w - 4}" y2="${online ? h / 2 : h - 7}" stroke="${col}" stroke-width="2" stroke-dasharray="3 3" opacity="0.45"/>
    </svg>`;
  }
  const max = Math.max(1, ...points);
  const min = Math.min(...points);
  const flat = max === min;
  const span = Math.max(1, max - min);
  const step = (w - pad * 2) / (points.length - 1);
  const coords = points.map((v, i) => ({
    x: pad + i * step,
    y: flat ? h / 2 : h - pad - ((v - min) / span) * (h - pad * 2),
  }));
  const poly = coords.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ');
  const area = `M ${coords[0].x.toFixed(1)},${h - 2} L ${poly} L ${coords[coords.length - 1].x.toFixed(1)},${h - 2} Z`;
  const last = coords[coords.length - 1];
  const gid = `sp_${idSeed}`;
  return `<svg class="spark-svg" viewBox="0 0 ${w} ${h}" aria-hidden="true">
    <defs>
      <linearGradient id="${gid}" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="${col}" stop-opacity="0.26"/>
        <stop offset="100%" stop-color="${col}" stop-opacity="0"/>
      </linearGradient>
    </defs>
    <path d="${area}" fill="url(#${gid})"/>
    <polyline points="${poly}" fill="none" stroke="${col}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
    <circle cx="${last.x.toFixed(1)}" cy="${last.y.toFixed(1)}" r="2.6" fill="${col}"/>
  </svg>`;
}

function pingClass(ms) {
  if (!ms) return '';
  if (ms < 65) return 'good';
  if (ms < 140) return 'mid';
  return 'slow';
}

function pluralAddr(n) {
  const m = n % 10, m100 = n % 100;
  if (m === 1 && m100 !== 11) return 'адрес';
  if (m >= 2 && m <= 4 && (m100 < 12 || m100 > 14)) return 'адреса';
  return 'адресов';
}

// ---------- Тема ----------
function initTheme() {
  const saved = localStorage.getItem('mcmon_theme');
  if (saved === 'light' || saved === 'dark') {
    document.documentElement.setAttribute('data-theme', saved);
  }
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
  ['catalog', 'check', 'add', 'promote'].forEach((v) => {
    el(`view${v[0].toUpperCase()}${v.slice(1)}`).hidden = v !== view;
  });
  document.querySelectorAll('.nav-link').forEach((b) => {
    b.classList.toggle('active', b.dataset.nav === view);
  });
  if (pushPath !== null && location.pathname !== pushPath) {
    history.pushState({}, '', pushPath);
  }
}

function handleRoute() {
  const p = location.pathname;
  if (p === '/check') switchView('check');
  else if (p === '/add') switchView('add');
  else if (p === '/promote') switchView('promote');
  else if (p.startsWith('/tag/')) {
    state.tag = decodeURIComponent(p.slice(5).replace(/\/$/, ''));
    switchView('catalog');
  } else if (p.startsWith('/server/')) {
    switchView('catalog');
    const slug = decodeURIComponent(p.slice(8).replace(/\/$/, ''));
    if (slug) openServer(slug, false);
  } else {
    switchView('catalog');
  }
}

// ---------- Загрузка данных ----------
async function loadStats() {
  try {
    const { stats } = await api('/api/stats');
    el('heroSummary').innerHTML = `В рейтинге <strong>${nf.format(stats.totalServers)}</strong> серверов Java и Bedrock с живым онлайном и историей.`;
    el('heroMetrics').innerHTML = `
      <span class="metric-inline"><span class="metric-dot" aria-hidden="true"></span>Сейчас играют <strong>${nf.format(stats.totalPlayers)}</strong></span>
      <span class="metric-inline"><span class="metric-dot gold" aria-hidden="true"></span>Объединено зеркал: <strong>${nf.format(stats.mirrorsMerged)}</strong></span>
      ${stats.avgLatencyMs ? `<span class="metric-inline">Средний пинг: <strong>${stats.avgLatencyMs} мс</strong></span>` : ''}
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
  const qs = new URLSearchParams({
    page: String(state.page),
    pageSize: String(state.pageSize),
    sort: state.sort,
  });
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
      list.innerHTML = `<div class="empty-state"><strong>Ничего не нашлось</strong><p>Попробуйте сбросить фильтры или изменить запрос.</p></div>`;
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
  const boosted = srv.boostScore > 0;
  const boostBadge = boosted ? `<span class="pill pill-boost">Рекомендовано</span>` : '';
  const voteBadge = srv.votesMonth > 0 ? `<span class="pill pill-vote" title="Голосов за месяц">▲ ${nf.format(srv.votesMonth)}</span>` : '';
  const altBadge = srv.mirrorCount > 1 ? `<span class="pill pill-alt">${srv.mirrorCount} ${pluralAddr(srv.mirrorCount)}</span>` : '';
  const warnBadge = srv.fakeFlag ? `<span class="pill pill-warn" title="${esc(srv.fakeFlag)}">Уточняется</span>` : '';
  const shownOnline = srv.fakeFlag ? srv.fairPlayers : srv.playersOnline;
  const origOnline = srv.fakeFlag && srv.playersOnline > srv.fairPlayers
    ? `<span class="players-strike">${nf.format(srv.playersOnline)}</span>` : '';
  const modes = (srv.tags || []).filter((t) => t.slug !== 'java' && t.slug !== 'bedrock').slice(0, 4)
    .map((t) => `<button type="button" class="mode-tag" data-quick-tag="${esc(t.slug)}">${esc(t.name)}</button>`).join('');

  return `
    <article class="server-card ${srv.online ? '' : 'is-offline'} ${boosted ? 'is-boosted' : ''}" style="--i:${Math.min(idx, 12)}">
      <div class="rank-num ${rankCls}">${rank}</div>
      ${avatarHTML(srv)}
      <div class="srv-info">
        <div class="srv-top">
          <button type="button" class="srv-title" data-open-slug="${esc(srv.slug)}">${esc(srv.name)}</button>
          ${boostBadge}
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
        ${sparkSVG(srv.sparkline, srv.online, rank)}
        <span class="ping-label">
          ${srv.online ? `<span class="ping-pip ${pingClass(srv.latencyMs)}" aria-hidden="true"></span>${srv.latencyMs || '—'} мс` : 'не в сети'}
        </span>
      </div>
      <div class="srv-action">
        <div class="players-line">
          <span class="status-dot ${srv.online ? 'on' : 'off'}" aria-hidden="true"></span>
          <span class="players-count">${srv.online ? nf.format(shownOnline) : 'off'}</span>
          ${srv.online && srv.playersMax ? `<span class="players-cap">/ ${nf.format(srv.playersMax)}</span>` : ''}
          ${origOnline}
        </div>
        <button type="button" class="ip-copy" data-copy-ip="${esc(srv.primaryAddress)}" title="Скопировать IP">
          <span class="ip-copy-text">${esc(srv.primaryAddress)}</span>
          ${COPY_ICON}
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

// ---------- Карточка сервера (MWG: top-layer exit fallback for Firefox/Safari) ----------
const dialog = el('serverDialog');
let supportsDisplayTransition;
function canTransitionDisplay() {
  if (supportsDisplayTransition !== undefined) return supportsDisplayTransition;
  if (!window.CSS?.supports?.('transition-behavior', 'allow-discrete') || !document.body) return false;
  const probe = document.createElement('div');
  probe.style.cssText = 'transition: display 1s allow-discrete !important; display: block;';
  document.body.appendChild(probe);
  getComputedStyle(probe).display;
  probe.style.display = 'none';
  supportsDisplayTransition = getComputedStyle(probe).display === 'block';
  probe.remove();
  return supportsDisplayTransition;
}
function supportsTopLayerExit() {
  return window.CSS?.supports?.('overlay', 'auto') && canTransitionDisplay();
}
async function closeDialog() {
  if (!dialog.open) return;
  if (!supportsTopLayerExit()) {
    dialog.setAttribute('data-closing', '');
    const anims = dialog.getAnimations({ subtree: true });
    if (anims.length > 0) {
      await Promise.race([
        Promise.allSettled(anims.map((a) => a.finished)),
        new Promise((r) => setTimeout(r, 320)),
      ]);
    }
    if (!dialog.hasAttribute('data-closing')) return;
    dialog.removeAttribute('data-closing');
  }
  dialog.close();
}

dialog.addEventListener('cancel', (event) => {
  event.preventDefault();
  closeDialog();
});

if (!('closedBy' in HTMLDialogElement.prototype)) {
  let downOut = false;
  const outside = (e) => {
    const r = dialog.getBoundingClientRect();
    return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
  };
  dialog.addEventListener('pointerdown', (e) => { downOut = outside(e); });
  dialog.addEventListener('pointerup', (e) => { if (downOut && outside(e)) closeDialog(); });
}

dialog.addEventListener('close', () => {
  dialog.removeAttribute('data-closing');
  dialog.returnValue = '';
  state.currentSlug = null;
  if (location.pathname.startsWith('/server/')) {
    history.pushState({}, '', state.tag ? `/tag/${state.tag}` : '/');
  }
});

async function openServer(slug, pushURL = true) {
  state.currentSlug = slug;
  state.currentRange = '24h';
  if (pushURL) history.pushState({}, '', `/server/${slug}`);
  el('dlgTitle').textContent = 'Загрузка...';
  el('dlgSub').textContent = '';
  el('dlgIcon').innerHTML = '';
  el('dlgBody').innerHTML = '<div class="muted">Обновляем данные о сервере...</div>';
  if (!dialog.open) dialog.showModal();
  await fetchDialog(slug, state.currentRange);
}

async function fetchDialog(slug, rangeKey) {
  try {
    const { server, history: hist } = await api(`/api/servers/${encodeURIComponent(slug)}?range=${rangeKey}`);
    renderDialog(server, hist, rangeKey);
  } catch (e) {
    el('dlgBody').innerHTML = `<div class="notice err show">${esc(e.message)}</div>`;
  }
}

function renderDialog(srv, hist, rangeKey) {
  el('dlgIcon').outerHTML = avatarHTML(srv).replace('class="srv-avatar"', 'id="dlgIcon" class="srv-avatar"');
  el('dlgTitle').textContent = srv.name;
  const ver = cleanVer(srv.version);
  const isBedrock = srv.edition === 'bedrock';
  el('dlgSub').innerHTML = `
    <span class="pill" style="display:inline-flex;align-items:center;gap:0.35rem"><span class="status-dot ${srv.online ? 'on' : 'off'}" aria-hidden="true"></span>${srv.online ? 'В сети' : 'Не в сети'}</span>
    <span class="pill ${isBedrock ? 'pill-bedrock' : ''}">${isBedrock ? 'Bedrock' : 'Java'}</span>
    ${ver ? `<span class="pill pill-ver">${esc(ver)}</span>` : ''}
  `;

  const mirrors = srv.mirrors && srv.mirrors.length ? srv.mirrors : [{ address: srv.primaryAddress, isPrimary: true }];

  el('dlgBody').innerHTML = `
    <div class="dlg-stats">
      <div class="stat-tile"><span>Сейчас играют</span><strong>${srv.online ? `${nf.format(srv.playersOnline)} / ${nf.format(srv.playersMax)}` : '0'}</strong></div>
      <div class="stat-tile"><span>Рекорд / сред.</span><strong>${nf.format(srv.peakPlayers)} / ${nf.format(srv.avgPlayers24h)}</strong></div>
      <div class="stat-tile"><span>Пинг</span><strong>${srv.online ? `${srv.latencyMs} мс` : '—'}</strong></div>
      <div class="stat-tile"><span>Стабильность</span><strong>${Math.round(srv.uptimePct)}%</strong></div>
    </div>

    ${srv.fakeFlag ? `<div class="notice err show">${esc(srv.fakeFlag)}. В рейтинге учитывается оценка <strong>${nf.format(srv.fairPlayers)}</strong>.</div>` : ''}

    <div class="chart-card">
      <div class="chart-head">
        <strong>Онлайн по времени</strong>
        <div class="segmented" role="group" aria-label="Период">
          <button type="button" class="seg-btn ${rangeKey === '24h' ? 'active' : ''}" data-range="24h">День</button>
          <button type="button" class="seg-btn ${rangeKey === '7d' ? 'active' : ''}" data-range="7d">Неделя</button>
          <button type="button" class="seg-btn ${rangeKey === '30d' ? 'active' : ''}" data-range="30d">Месяц</button>
        </div>
      </div>
      ${historyChartSVG(hist)}
    </div>

    <div>
      <div class="muted" style="font-size:0.82rem;font-weight:700;margin-bottom:0.42rem">Адреса для входа</div>
      <div class="addr-list">
        ${mirrors.map((m) => `<button type="button" class="addr-chip" data-copy-ip="${esc(m.address)}">${esc(m.address)}${m.isPrimary ? ' ★' : ''}</button>`).join('')}
      </div>
    </div>

    <div>
      <div class="muted" style="font-size:0.82rem;font-weight:700;margin-bottom:0.38rem">Как отображается в игре</div>
      <div class="motd-panel">${srv.motdHtml || esc(srv.motd || '—')}</div>
    </div>

    ${srv.description ? `<p style="margin:0;color:var(--muted);font-size:0.92rem">${esc(srv.description)}</p>` : ''}

    <div class="srv-modes">
      ${(srv.tags || []).map((t) => `<button type="button" class="mode-tag" data-quick-tag="${esc(t.slug)}">${esc(t.name)}</button>`).join('')}
    </div>

    <form class="vote-bar" id="dlgVoteForm">
      <input type="text" id="voteNick" placeholder="Ник в игре (необязательно)" maxlength="24" autocomplete="off">
      <button type="submit" class="btn-primary" id="btnDlgVote" style="padding:0.5rem 0.95rem;font-size:0.84rem">▲ Голосовать</button>
      <span class="vote-meta">Голосов: <strong id="dlgVotesCount">${nf.format(srv.votesMonth || 0)}</strong></span>
    </form>

    <div class="dlg-actions">
      <button type="button" class="btn-primary" data-copy-ip="${esc(srv.primaryAddress)}">Скопировать IP</button>
      <button type="button" class="btn-secondary" id="btnDlgRefresh">Обновить онлайн</button>
      <button type="button" class="btn-secondary" id="btnDlgShare">Поделиться</button>
      ${srv.website ? `<a class="btn-secondary" href="${esc(srv.website)}" target="_blank" rel="noopener noreferrer">Сайт сервера ↗</a>` : ''}
    </div>
  `;

  el('dlgVoteForm')?.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const b = el('btnDlgVote');
    b.disabled = true; b.textContent = 'Отправляем...';
    try {
      const r = await api(`/api/servers/${encodeURIComponent(srv.slug)}/vote`, {
        method: 'POST',
        body: JSON.stringify({ nickname: el('voteNick').value.trim() }),
      });
      el('dlgVotesCount').textContent = nf.format(r.votesMonth);
      b.textContent = 'Голос учтён';
      showToast('Спасибо! Ваш голос учтён');
      loadServers();
    } catch (e) {
      showToast(e.message);
      b.disabled = false; b.textContent = '▲ Голосовать';
    }
  });

  el('btnDlgShare')?.addEventListener('click', () => {
    copyIP(`${location.origin}/server/${srv.slug}`);
  });

  el('btnDlgRefresh')?.addEventListener('click', async (ev) => {
    const b = ev.currentTarget;
    b.disabled = true; b.textContent = 'Проверяем...';
    try {
      const { server: upd, history: nh } = await api(`/api/servers/${encodeURIComponent(srv.slug)}/refresh`, { method: 'POST' });
      renderDialog(upd, nh, '24h');
      showToast('Онлайн обновлён');
      loadServers();
      loadStats();
    } catch (e) {
      showToast(e.message);
      b.disabled = false; b.textContent = 'Обновить онлайн';
    }
  });
}

function historyChartSVG(points) {
  if (!points || points.length < 2) {
    return `<div class="muted" style="padding:1.8rem 0;text-align:center;font-size:0.86rem">График появится, как только накопится больше замеров.</div>`;
  }
  const W = 620, H = 190, pL = 52, pR = 14, pT = 16, pB = 28;
  const vs = points.map((p) => p.players);
  const max = Math.max(5, ...vs);
  const fmt = (ts) => new Date(ts * 1000).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
  const cs = points.map((p, i) => ({
    x: pL + (i / (points.length - 1)) * (W - pL - pR),
    y: pT + (H - pT - pB) - (p.players / max) * (H - pT - pB),
    p,
  }));
  const line = cs.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ');
  const area = `M ${cs[0].x.toFixed(1)},${H - pB} L ${line} L ${cs[cs.length - 1].x.toFixed(1)},${H - pB} Z`;
  return `<svg class="chart-svg" viewBox="0 0 ${W} ${H}" role="img" aria-label="График онлайна">
    <defs>
      <linearGradient id="dlgChartGrad" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="var(--emerald)" stop-opacity="0.28"/>
        <stop offset="100%" stop-color="var(--emerald)" stop-opacity="0"/>
      </linearGradient>
    </defs>
    <line x1="${pL}" y1="${pT}" x2="${W - pR}" y2="${pT}" stroke="var(--border)" stroke-dasharray="3 3"/>
    <line x1="${pL}" y1="${(pT + H - pB) / 2}" x2="${W - pR}" y2="${(pT + H - pB) / 2}" stroke="var(--border)" stroke-dasharray="3 3"/>
    <line x1="${pL}" y1="${H - pB}" x2="${W - pR}" y2="${H - pB}" stroke="var(--border)"/>
    <text x="${pL - 8}" y="${pT + 4}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${nf.format(max)}</text>
    <text x="${pL - 8}" y="${(pT + H - pB) / 2 + 4}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${nf.format(Math.round(max / 2))}</text>
    <text x="${pL - 8}" y="${H - pB + 4}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">0</text>
    <text x="${pL}" y="${H - 6}" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${fmt(points[0].ts)}</text>
    <text x="${W - pR}" y="${H - 6}" text-anchor="end" font-size="12" fill="var(--muted)" font-family="var(--font-mono)">${fmt(points[points.length - 1].ts)}</text>
    <path d="${area}" fill="url(#dlgChartGrad)"/>
    <polyline points="${line}" fill="none" stroke="var(--emerald)" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>
    ${cs.map((c) => `<circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="3.4" fill="var(--emerald)"><title>${fmt(c.p.ts)} — ${nf.format(c.p.players)} игроков</title></circle>`).join('')}
  </svg>`;
}

// ---------- Проверка IP ----------
async function runCheck(addr, edition) {
  const out = el('checkResult');
  const btn = el('btnRunCheck');
  btn.disabled = true; btn.textContent = 'Проверяем...';
  out.innerHTML = `<div class="muted">Проверяем ${esc(addr)}...</div>`;
  try {
    const { result, suggestedTags } = await api('/api/servers/ping', {
      method: 'POST',
      body: JSON.stringify({ address: addr, edition }),
    });
    if (!result.online) {
      out.innerHTML = `<div class="check-card"><strong style="color:var(--red)">Сервер сейчас недоступен</strong><p class="muted" style="margin:0">Проверьте правильность адреса и повторите попытку чуть позже.</p></div>`;
      return;
    }
    const ver = cleanVer(result.version);
    out.innerHTML = `
      <div class="check-card">
        <div class="dlg-identity">
          ${avatarHTML({ name: result.host, primaryAddress: result.address, favicon: result.favicon })}
          <div>
            <h2 style="margin:0;font-size:1.25rem;letter-spacing:-0.02em">${esc(result.address)}</h2>
            <div class="dlg-sub">
              <span class="pill" style="display:inline-flex;align-items:center;gap:0.35rem"><span class="status-dot on" aria-hidden="true"></span>В сети</span>
              <span class="pill ${result.edition === 'bedrock' ? 'pill-bedrock' : ''}">${result.edition === 'bedrock' ? 'Bedrock' : 'Java'}</span>
            </div>
          </div>
        </div>
        <div class="dlg-stats">
          <div class="stat-tile"><span>Онлайн</span><strong>${nf.format(result.playersOnline)} / ${nf.format(result.playersMax)}</strong></div>
          <div class="stat-tile"><span>Задержка</span><strong>${result.latencyMs} мс</strong></div>
          <div class="stat-tile"><span>Версия</span><strong>${esc(ver || '—')}</strong></div>
          <div class="stat-tile"><span>Платформа</span><strong>${result.edition === 'bedrock' ? 'Телефон / ПК' : 'ПК (Java)'}</strong></div>
        </div>
        <div class="motd-panel">${result.motdHtml || esc(result.motd || '—')}</div>
        <div class="srv-modes">${(suggestedTags || []).filter((t) => t.slug !== 'java' && t.slug !== 'bedrock').map((t) => `<span class="mode-tag">${esc(t.name)}</span>`).join('')}</div>
        <div class="dlg-actions">
          <button type="button" class="btn-primary" id="btnAddChecked">Добавить в рейтинг</button>
          <button type="button" class="btn-secondary" data-copy-ip="${esc(result.address)}">Скопировать IP</button>
        </div>
      </div>
    `;
    el('btnAddChecked')?.addEventListener('click', async (ev) => {
      const b = ev.currentTarget;
      b.disabled = true; b.textContent = 'Добавляем...';
      try {
        const res = await api('/api/servers', {
          method: 'POST',
          body: JSON.stringify({ address: result.address, edition: result.edition, region: 'ru' }),
        });
        showToast(res.mergedMirror ? 'Адрес добавлен к уже существующему серверу' : 'Сервер добавлен!');
        loadStats(); loadTags(); loadServers();
        openServer(res.server.slug);
      } catch (err) {
        showToast(err.message);
        b.disabled = false; b.textContent = 'Добавить в рейтинг';
      }
    });
  } catch (e) {
    out.innerHTML = `<div class="notice err show">${esc(e.message)}</div>`;
  } finally {
    btn.disabled = false; btn.textContent = 'Проверить';
  }
}

// ---------- События ----------
function bindEvents() {
  document.querySelectorAll('[data-nav]').forEach((b) => {
    b.addEventListener('click', (e) => {
      e.preventDefault();
      switchView(b.dataset.nav, b.dataset.nav === 'catalog' ? '/' : `/${b.dataset.nav}`);
    });
  });

  // Quick "/" search focus shortcut
  document.addEventListener('keydown', (e) => {
    if (e.key === '/' && state.view === 'catalog' && !dialog.open &&
        !['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName)) {
      e.preventDefault();
      el('searchInput').focus();
    }
  });

  let timer;
  el('searchInput').addEventListener('input', (e) => {
    const val = e.target.value;
    el('btnClearSearch').hidden = !val;
    el('searchKbd').hidden = Boolean(val);
    clearTimeout(timer);
    timer = setTimeout(() => { state.q = val.trim(); state.page = 1; loadServers(); }, 180);
  });
  el('btnClearSearch').addEventListener('click', () => {
    el('searchInput').value = '';
    el('btnClearSearch').hidden = true;
    el('searchKbd').hidden = false;
    state.q = ''; state.page = 1; loadServers();
    el('searchInput').focus();
  });

  document.querySelectorAll('[data-edition]').forEach((b) => {
    b.addEventListener('click', () => {
      document.querySelectorAll('[data-edition]').forEach((x) => x.classList.remove('active'));
      b.classList.add('active'); state.edition = b.dataset.edition; state.page = 1; loadServers();
    });
  });
  document.querySelectorAll('[data-region]').forEach((b) => {
    b.addEventListener('click', () => {
      document.querySelectorAll('[data-region]').forEach((x) => x.classList.remove('active'));
      b.classList.add('active'); state.region = b.dataset.region; state.page = 1; loadServers();
    });
  });
  el('sortSelect').addEventListener('change', (e) => { state.sort = e.target.value; state.page = 1; loadServers(); });
  el('chkOnlyOnline').addEventListener('change', (e) => { state.onlyOnline = e.target.checked; state.page = 1; loadServers(); });

  document.addEventListener('click', (e) => {
    const tagBtn = e.target.closest('[data-tag]');
    if (tagBtn) {
      state.tag = tagBtn.dataset.tag; state.page = 1;
      history.pushState({}, '', state.tag ? `/tag/${state.tag}` : '/');
      loadTags(); loadServers(); return;
    }
    const qt = e.target.closest('[data-quick-tag]');
    if (qt) {
      e.preventDefault();
      if (dialog.open) closeDialog();
      state.tag = qt.dataset.quickTag; state.page = 1;
      switchView('catalog', `/tag/${state.tag}`);
      loadTags(); loadServers();
      window.scrollTo({ top: 0, behavior: 'smooth' }); return;
    }
    const pickPlan = e.target.closest('[data-pick-plan]');
    if (pickPlan) {
      const plan = pickPlan.dataset.pickPlan;
      el('boostPlan').value = plan;
      el('boostAddress').focus();
      el('boostForm').scrollIntoView({ behavior: 'smooth', block: 'center' });
      return;
    }
    const cp = e.target.closest('[data-copy-ip]');
    if (cp) { copyIP(cp.dataset.copyIp, cp); return; }
    const op = e.target.closest('[data-open-slug]');
    if (op) { openServer(op.dataset.openSlug); return; }
    const pg = e.target.closest('[data-page]');
    if (pg && !pg.disabled) {
      state.page = Number(pg.dataset.page); loadServers();
      window.scrollTo({ top: 0, behavior: 'smooth' }); return;
    }
    const rg = e.target.closest('[data-range]');
    if (rg && state.currentSlug) {
      state.currentRange = rg.dataset.range; fetchDialog(state.currentSlug, state.currentRange); return;
    }
    const qip = e.target.closest('[data-quick-ip]');
    if (qip) {
      el('checkAddress').value = qip.dataset.quickIp;
      runCheck(qip.dataset.quickIp, el('checkEdition').value);
    }
  });

  el('btnCloseDialog').addEventListener('click', () => closeDialog());
  el('checkForm').addEventListener('submit', (e) => {
    e.preventDefault();
    runCheck(el('checkAddress').value.trim(), el('checkEdition').value);
  });

  el('boostForm')?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const fb = el('boostFeedback'), btn = el('btnBoostSubmit');
    fb.className = 'notice'; btn.disabled = true; btn.textContent = 'Отправляем...';
    try {
      const r = await api('/api/boost-requests', {
        method: 'POST',
        body: JSON.stringify({
          serverAddress: el('boostAddress').value.trim(),
          plan: el('boostPlan').value,
          contact: el('boostContact').value.trim(),
          comment: el('boostComment').value.trim(),
        }),
      });
      fb.className = 'notice ok show';
      fb.textContent = r.message || 'Заявка принята!';
      e.target.reset();
    } catch (err) {
      fb.className = 'notice err show'; fb.textContent = err.message;
    } finally { btn.disabled = false; btn.textContent = 'Отправить заявку'; }
  });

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
        }),
      });
      fb.className = 'notice ok show';
      fb.textContent = r.mergedMirror
        ? `Этот сервер уже есть в списке — адрес прикреплён к «${r.server.name}».`
        : `Сервер «${r.server.name}» добавлен! Сейчас онлайн: ${nf.format(r.server.playersOnline)}.`;
      e.target.reset(); loadStats(); loadTags(); loadServers();
    } catch (err) {
      fb.className = 'notice err show'; fb.textContent = err.message;
    } finally { btn.disabled = false; btn.textContent = 'Добавить в список'; }
  });

  el('bulkForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const fb = el('bulkFeedback'), btn = el('btnBulkImport');
    fb.className = 'notice'; btn.disabled = true; btn.textContent = 'Проверяем адреса...';
    try {
      const r = await api('/api/indexer/bulk', {
        method: 'POST',
        body: JSON.stringify({
          list: el('bulkList').value,
          edition: el('bulkEdition').value,
          region: el('bulkRegion').value,
        }),
      });
      fb.className = 'notice ok show';
      fb.textContent = `Готово: добавлено ${r.created}, обновлено ${r.updated}, объединено ${r.merged}, недоступно ${r.skipped}.`;
      loadStats(); loadTags(); loadServers();
    } catch (err) {
      fb.className = 'notice err show'; fb.textContent = err.message;
    } finally { btn.disabled = false; btn.textContent = 'Проверить и добавить'; }
  });

  window.addEventListener('popstate', handleRoute);
}

initTheme();
bindEvents();
handleRoute();
loadStats();
loadTags();
loadServers();
