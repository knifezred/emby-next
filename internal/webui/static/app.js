/* EmbyNext self-hosted Web UI (vanilla JS, no build step). */
(function () {
  'use strict';

  const state = {
    token: localStorage.getItem('embynext_token') || '',
    user: null,
    server: null,
    ws: null,
    wsTimer: null,
  };
  try { state.user = JSON.parse(localStorage.getItem('embynext_user') || 'null'); } catch (e) { state.user = null; }

  let renderSeq = 0;
  let gridObserver = null;
  let gridRequest = null;

  const $ = (sel, root) => (root || document).querySelector(sel);
  const viewEl = () => document.getElementById('view');

  const ICONS = {
    home: '<path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V21h14V9.5"/><path d="M9.5 21v-6h5v6"/>',
    heart: '<path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8l1.1 1.1L12 21.2l7.8-7.7 1.1-1.1a5.5 5.5 0 0 0-.1-7.8Z"/>',
    check: '<path d="m5 12.5 4.5 4.5L19 7.5"/>',
    checkCircle: '<circle cx="12" cy="12" r="9"/><path d="m8.5 12.5 2.5 2.5 4.5-5"/>',
    layers: '<path d="m12 3 9 5-9 5-9-5 9-5Z"/><path d="m3 13 9 5 9-5"/><path d="m3 17.5 9 5 9-5" opacity=".45"/>',
    sliders: '<path d="M5 7h14M5 12h14M5 17h14"/><circle cx="9" cy="7" r="2.1"/><circle cx="15" cy="12" r="2.1"/><circle cx="8" cy="17" r="2.1"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.4-3.4"/>',
    menu: '<path d="M4 7h16M4 12h16M4 17h16"/>',
    chevronDown: '<path d="m6 9 6 6 6-6"/>',
    grid: '<rect x="3.5" y="3.5" width="7" height="7" rx="1.6"/><rect x="13.5" y="3.5" width="7" height="7" rx="1.6"/><rect x="3.5" y="13.5" width="7" height="7" rx="1.6"/><rect x="13.5" y="13.5" width="7" height="7" rx="1.6"/>',
    list: '<path d="M8 6h13M8 12h13M8 18h13"/><path d="M3.5 6h.01M3.5 12h.01M3.5 18h.01" stroke-width="2.6"/>',
    play: '<path d="m8 5 11 7-11 7V5Z"/>',
    film: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M7 4v16M17 4v16M3 9h4M3 15h4M17 9h4M17 15h4"/>',
    folder: '<path d="M3.5 7.5a2 2 0 0 1 2-2h4l2 2.2h7a2 2 0 0 1 2 2v7.8a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2V7.5Z"/>',
    refresh: '<path d="M20 11a8 8 0 0 0-14.3-4.6L4 8"/><path d="M4 4v4h4"/><path d="M4 13a8 8 0 0 0 14.3 4.6L20 16"/><path d="M20 20v-4h-4"/>',
    trash: '<path d="M4 7h16M9.5 7V4.5h5V7M6.5 7l.8 12.5a1.5 1.5 0 0 0 1.5 1.4h6.4a1.5 1.5 0 0 0 1.5-1.4L18 7"/><path d="M10 11v6M14 11v6"/>',
    edit: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L8 18l-4 1 1-4L16.5 3.5Z"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    x: '<path d="m6 6 12 12M18 6 6 18"/>',
    arrowLeft: '<path d="M19 12H5M11 6l-6 6 6 6"/>',
    shield: '<path d="M12 3 4.5 6v5.5c0 4.5 3.2 7.8 7.5 9.5 4.3-1.7 7.5-5 7.5-9.5V6L12 3Z"/><path d="m9 12 2.2 2.2L15.5 10"/>',
    users: '<circle cx="9" cy="8" r="3.2"/><path d="M3 20a6 6 0 0 1 12 0"/><path d="M16 5.2a3.2 3.2 0 0 1 0 5.7M17 14.2a5.8 5.8 0 0 1 4 5.8"/>',
    activity: '<path d="M3 12h4l2.5-7 5 14 2.5-7H21"/>',
    image: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="m21 15-4.5-4L7 20"/>',
    hardDrive: '<rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="M3 13h18"/><circle cx="7" cy="16.5" r=".8" fill="currentColor"/><circle cx="10" cy="16.5" r=".8" fill="currentColor"/>',
    alert: '<path d="M12 4 2.8 20h18.4L12 4Z"/><path d="M12 10v4M12 17.2h.01"/>',
    star: '<path d="m12 3.5 2.6 5.4 5.9.8-4.3 4.1 1 5.9-5.2-2.8-5.2 2.8 1-5.9L3.5 9.7l5.9-.8L12 3.5Z"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.2 2"/>',
    logout: '<path d="M10 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h4"/><path d="M15 8l5 4-5 4M20 12H9"/>',
    settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.9-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.9.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.9 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.9.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.9-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.9V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1Z"/>',
    filter: '<path d="M4 5h16l-6.2 7.4V19l-3.6-1.8v-4.8L4 5Z"/>',
    more: '<circle cx="5" cy="12" r="1.5" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.5" fill="currentColor" stroke="none"/><circle cx="19" cy="12" r="1.5" fill="currentColor" stroke="none"/>',
    arrowRight: '<path d="M5 12h14M13 6l6 6-6 6"/>',
  };
  function icon(name, cls) {
    const body = ICONS[name] || '';
    return `<svg class="ic ${cls || ''}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`;
  }
  function qa(root, sel) {
    try { return root && typeof root.querySelectorAll === 'function' ? Array.from(root.querySelectorAll(sel)) : []; } catch (e) { return []; }
  }
  function setBodyClass(name, on) {
    const body = document.body;
    if (body && body.classList) body.classList.toggle(name, !!on);
  }
  function closeMobileSidebar() { setBodyClass('sidebar-open', false); }
  function closeUserMenu() {
    const menu = document.getElementById('user-menu');
    if (menu && menu.classList) menu.classList.remove('open');
  }
  function animateView() {
    const v = viewEl();
    if (!v || !v.classList) return;
    v.classList.remove('page-enter');
    if (typeof v.offsetWidth === 'number') void v.offsetWidth;
    v.classList.add('page-enter');
  }
  function routeMeta(hash) {
    let h = (hash || location.hash || '#/').slice(1);
    const qi = h.indexOf('?');
    let path = qi >= 0 ? h.slice(0, qi) : h;
    const params = new URLSearchParams(qi >= 0 ? h.slice(qi + 1) : '');
    if (!path.startsWith('/')) path = '/' + path;
    if (path === '/' || path === '/index.html') return { group: '媒体库', title: '首页' };
    if (path.startsWith('/library/')) return { group: '媒体库', title: params.get('name') || '媒体库' };
    if (path === '/search') return { group: '搜索', title: params.get('q') ? `“${params.get('q')}”` : '全局搜索' };
    if (path === '/favorites') return { group: '个人', title: '收藏' };
    if (path === '/watched') return { group: '个人', title: '已看' };
    if (path === '/collections') return { group: '媒体库', title: '合集' };
    if (path.startsWith('/collection/')) return { group: '合集', title: '合集详情' };
    if (path.startsWith('/item/')) return { group: '影片', title: '影片详情' };
    if (path === '/admin') return { group: '系统', title: '管理控制台' };
    return { group: 'EmbyNext', title: '页面' };
  }

  /* ---------------- overlays: drawer & dialog ---------------- */
  let modalResolve = null;
  function closeDrawer() {
    const root = document.getElementById('drawer-root');
    if (root) root.innerHTML = '';
  }
  function openDrawer(opts) {
    const root = document.getElementById('drawer-root');
    if (!root) return;
    root.innerHTML = `
      <div class="drawer-layer" role="dialog" aria-modal="true" aria-label="${esc(opts.title || '')}">
        <div class="drawer-scrim" data-close></div>
        <section class="drawer-panel">
          <div class="drawer-head">
            <div>
              <h2 class="drawer-title">${esc(opts.title || '')}</h2>
              ${opts.sub ? `<p class="drawer-sub">${esc(opts.sub)}</p>` : ''}
            </div>
            <button type="button" class="modal-close" data-close aria-label="关闭">${icon('x')}</button>
          </div>
          <div class="drawer-body">${opts.body || ''}</div>
          ${opts.foot ? `<div class="drawer-foot">${opts.foot}</div>` : ''}
        </section>
      </div>`;
    qa(root, '[data-close]').forEach((el) => el.addEventListener('click', closeDrawer));
    if (typeof opts.onMount === 'function') opts.onMount(root);
  }
  function closeModal(value) {
    const root = document.getElementById('modal-root');
    if (root) root.innerHTML = '';
    const resolve = modalResolve;
    modalResolve = null;
    if (resolve) resolve(value === undefined ? null : value);
  }
  function openModal(opts) {
    return new Promise((resolve) => {
      const root = document.getElementById('modal-root');
      if (!root) { resolve(null); return; }
      modalResolve = resolve;
      const inputHtml = opts.input
        ? `<div class="modal-field"><div class="field"><label for="modal-input">${esc(opts.input.label || '')}</label><input type="${opts.input.type || 'text'}" id="modal-input" value="${esc(opts.input.value || '')}" placeholder="${esc(opts.input.placeholder || '')}" autocomplete="off"></div></div>`
        : '';
      root.innerHTML = `
        <div class="modal-layer" role="dialog" aria-modal="true" aria-label="${esc(opts.title || '')}">
          <div class="modal-scrim" data-modal-cancel></div>
          <div class="modal-card">
            <div class="modal-head">
              <h3 class="modal-title">${esc(opts.title || '')}</h3>
              <button type="button" class="modal-close" data-modal-cancel aria-label="关闭">${icon('x', 'sm')}</button>
            </div>
            ${opts.desc ? `<p class="modal-desc">${esc(opts.desc)}</p>` : ''}
            ${opts.html || ''}
            ${inputHtml}
            <div class="modal-actions">
              <button type="button" class="btn ghost" data-modal-cancel>取消</button>
              <button type="button" class="btn ${opts.danger ? 'danger' : 'primary'}" id="modal-confirm">${esc(opts.confirmText || '确认')}</button>
            </div>
          </div>
        </div>`;
      qa(root, '[data-modal-cancel]').forEach((b) => b.addEventListener('click', () => closeModal(null)));
      const input = document.getElementById('modal-input');
      const confirm = document.getElementById('modal-confirm');
      const submit = () => {
        if (opts.input) {
          const v = input ? String(input.value || '').trim() : '';
          if (!v) { toast(opts.input.requiredMessage || '请输入内容', true); if (input?.focus) input.focus(); return; }
          closeModal(v);
        } else {
          closeModal(true);
        }
      };
      if (confirm) confirm.addEventListener('click', submit);
      if (input) {
        input.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); submit(); } });
        setTimeout(() => { try { input.focus(); if (input.select) input.select(); } catch (e) {} }, 30);
      }
    });
  }

  function esc(v) {
    return String(v == null ? '' : v)
      .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  }
  function uid() { return state.user ? String(state.user.Id) : ''; }
  function fmtBytes(n) {
    n = Number(n || 0);
    if (n > 1 << 30) return (n / (1 << 30)).toFixed(2) + ' GiB';
    if (n > 1 << 20) return (n / (1 << 20)).toFixed(1) + ' MiB';
    if (n > 1 << 10) return (n / (1 << 10)).toFixed(0) + ' KiB';
    return n + ' B';
  }
  function fmtNum(n) { return Number(n || 0).toLocaleString('zh-CN'); }
  function fmtRuntime(ticks) {
    if (!ticks) return '';
    const mins = Math.round(ticks / 600000000);
    if (mins < 60) return mins + ' 分钟';
    return Math.floor(mins / 60) + ' 小时 ' + (mins % 60) + ' 分';
  }
  function fmtTime(s) {
    if (!s) return '';
    const d = new Date(s);
    if (isNaN(d.getTime())) return s;
    const p = (x) => String(x).padStart(2, '0');
    return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
  }
  function toast(msg, isErr) {
    const el = document.getElementById('toast');
    el.textContent = msg;
    el.className = 'toast show' + (isErr ? ' err' : '');
    clearTimeout(toast._t);
    toast._t = setTimeout(() => { el.className = 'toast'; }, 3200);
  }
  function imageURL(id, type, width) {
    return `/Items/${encodeURIComponent(id)}/Images/${encodeURIComponent(type || 'Primary')}?maxWidth=${width || 320}&api_key=${encodeURIComponent(state.token)}`;
  }
  function deviceId() {
    let id = localStorage.getItem('embynext_device_id');
    if (!id) {
      id = 'web-' + Math.random().toString(36).slice(2) + Date.now().toString(36);
      localStorage.setItem('embynext_device_id', id);
    }
    return id;
  }

  async function api(path, opts) {
    opts = opts || {};
    const headers = Object.assign({ 'Accept': 'application/json' }, opts.headers || {});
    if (state.token) headers['X-Emby-Token'] = state.token;
    if (opts.body && typeof opts.body !== 'string') {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(opts.body);
    }
    const res = await fetch(path, Object.assign({}, opts, { headers }));
    let data = null;
    const text = await res.text();
    if (text) { try { data = JSON.parse(text); } catch (e) { data = text; } }
    if (res.status === 401 && state.token && !opts.noAuthRedirect) {
      clearSession();
      renderLogin('登录已失效，请重新登录');
      const err = new Error('登录已失效'); err.handled = true; throw err;
    }
    if (!res.ok) {
      const msg = (data && (data.Message || data.Error)) || ('请求失败 (' + res.status + ')');
      const err = new Error(msg); err.status = res.status; throw err;
    }
    return data;
  }

  function clearSession() {
    state.token = '';
    state.user = null;
    localStorage.removeItem('embynext_token');
    localStorage.removeItem('embynext_user');
    if (state.ws) { try { state.ws.close(); } catch (e) {} state.ws = null; }
    clearInterval(state.wsTimer);
  }
  function saveSession(auth) {
    state.token = auth.AccessToken;
    state.user = auth.User;
    localStorage.setItem('embynext_token', state.token);
    localStorage.setItem('embynext_user', JSON.stringify(state.user));
    connectWS();
  }

  function connectWS() {
    if (!state.token || state.ws) return;
    try {
      const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
      const ws = new WebSocket(`${proto}//${location.host}/embywebsocket?api_key=${encodeURIComponent(state.token)}`);
      state.ws = ws;
      ws.onopen = () => {
        clearInterval(state.wsTimer);
        state.wsTimer = setInterval(() => { try { ws.send('KeepAlive'); } catch (e) {} }, 30000);
      };
      ws.onmessage = ({ data }) => {
        if (state.ws !== ws || typeof data !== 'string' || !data.startsWith('{')) return;
        let event;
        try { event = JSON.parse(data); } catch { return; }
        if (event.MessageType !== 'UserDataChanged' || String(event.Data?.UserId) !== uid()) return;
        for (const change of event.Data.UserDataList || []) {
          const id = String(change.ItemId);
          if (!/^\d+$/.test(id)) continue;
          const detail = document.getElementById('btn-fav');
          if (detail) detail.dispatchEvent(new CustomEvent('user-data', { detail: change }));
          document.querySelectorAll(`[data-movie-id="${id}"] .badges`).forEach((el) => {
            el.innerHTML = movieBadges(change);
          });
        }
        document.getElementById('grid')?.dispatchEvent(new CustomEvent('user-data', {
          detail: event.Data.UserDataList || [],
        }));
      };
      ws.onclose = () => {
        clearInterval(state.wsTimer);
        if (state.ws === ws) state.ws = null;
        if (state.token) setTimeout(connectWS, 5000);
      };
      ws.onerror = () => { try { ws.close(); } catch (e) {} };
    } catch (e) { /* ignore */ }
  }

  /* ---------------- app shell: sidebar + topbar ---------------- */
  function renderHeader() {
    const top = document.getElementById('topbar');
    const side = document.getElementById('sidebar');
    if (!state.token) {
      setBodyClass('auth-mode', true);
      if (top) { top.innerHTML = ''; top.style.display = 'none'; }
      if (side) { side.innerHTML = ''; side.style.display = 'none'; }
      return;
    }
    setBodyClass('auth-mode', false);
    if (top) top.style.display = '';
    if (side) side.style.display = '';

    const hash = location.hash || '#/';
    const isActive = (p) => (p === '#/'
      ? hash === '#/' || hash === '' || hash === '#'
      : hash === p || hash.startsWith(p + '/') || hash.startsWith(p + '?') || (p === '#/collections' && hash.startsWith('#/collection/')));
    const activeCls = (p) => isActive(p) ? 'active' : '';
    const admin = state.user && state.user.Policy && state.user.Policy.IsAdministrator;
    const serverName = (state.server && state.server.ServerName) || 'EmbyNext';

    if (side) side.innerHTML = `
      <a class="sidebar-brand" href="#/">
        <span class="logo">${icon('play', 'sm')}</span>
        <span class="brand-text">${esc(serverName)}<span class="brand-sub">Media Index</span></span>
      </a>
      <div class="sidebar-group-label">浏览</div>
      <nav class="sidebar-nav" aria-label="浏览">
        <a class="sidebar-link ${activeCls('#/')}" href="#/">${icon('home')}<span>首页</span></a>
        <a class="sidebar-link ${activeCls('#/favorites')}" href="#/favorites">${icon('heart')}<span>收藏</span></a>
        <a class="sidebar-link ${activeCls('#/watched')}" href="#/watched">${icon('checkCircle')}<span>已看</span></a>
        <a class="sidebar-link ${activeCls('#/collections')}" href="#/collections">${icon('layers')}<span>合集</span></a>
      </nav>
      ${admin ? `
      <div class="sidebar-group-label">系统</div>
      <nav class="sidebar-nav" aria-label="系统">
        <a class="sidebar-link ${activeCls('#/admin')}" href="#/admin">${icon('sliders')}<span>管理控制台</span></a>
      </nav>` : ''}
      <div class="sidebar-spacer"></div>
      <div class="sidebar-foot">
        <div class="sidebar-status">
          <span class="dot"></span>
          <div class="status-copy">
            <span class="status-title">服务在线</span>
            <span class="status-sub">${esc(serverName)} · Emby 兼容</span>
          </div>
        </div>
      </div>`;

    const meta = routeMeta(hash);
    const initial = (state.user && state.user.Name ? state.user.Name : '?').slice(0, 1).toUpperCase();
    if (top) top.innerHTML = `
      <button class="btn ghost icon topbar-menu-btn" id="menu-btn" type="button" data-tip="导航" aria-label="打开导航">${icon('menu')}</button>
      <div class="topbar-heading">
        <span class="topbar-crumb">${esc(meta.group)}</span>
        <span class="topbar-title">${esc(meta.title)}</span>
      </div>
      <div class="topbar-spacer"></div>
      <form class="top-search" id="top-search-form" role="search">
        ${icon('search', 'sm')}
        <input type="search" id="top-search-input" placeholder="搜索标题 / 番号 / 演员" autocomplete="off" aria-label="搜索影片">
        <kbd>/</kbd>
      </form>
      <div class="user-menu" id="user-menu">
        <button class="user-menu-btn" id="user-menu-btn" type="button" aria-haspopup="menu" aria-label="账号菜单">
          <span class="user-avatar">${esc(initial)}</span>
          <span class="user-menu-name">${esc(state.user ? state.user.Name : '')}</span>
          ${icon('chevronDown', 'sm')}
        </button>
        <div class="user-menu-list" role="menu">
          ${admin ? `<a class="user-menu-item" href="#/admin" role="menuitem">${icon('settings', 'sm')}管理控制台</a><div class="user-menu-sep"></div>` : ''}
          <button class="user-menu-item danger" id="logout-btn" type="button" role="menuitem">${icon('logout', 'sm')}退出登录</button>
        </div>
      </div>`;

    const form = document.getElementById('top-search-form');
    if (form) form.addEventListener('submit', (e) => {
      e.preventDefault();
      const input = document.getElementById('top-search-input');
      const q = (input?.value || '').trim();
      if (q) location.hash = '#/search?q=' + encodeURIComponent(q);
    });
    const menuBtn = document.getElementById('user-menu-btn');
    const menu = document.getElementById('user-menu');
    if (menuBtn && menu) menuBtn.addEventListener('click', (e) => {
      e.stopPropagation();
      if (menu.classList) menu.classList.toggle('open');
    });
    const menuBtnMobile = document.getElementById('menu-btn');
    if (menuBtnMobile) menuBtnMobile.addEventListener('click', () => setBodyClass('sidebar-open', true));
    const logoutBtn = document.getElementById('logout-btn');
    if (logoutBtn) logoutBtn.addEventListener('click', async () => {
      try { await api('/Sessions/Logout', { method: 'POST', noAuthRedirect: true }); } catch (e) {}
      clearSession();
      closeUserMenu();
      closeMobileSidebar();
      renderHeader();
      renderLogin('');
    });
  }

  /* ---------------- login ---------------- */
  function renderLogin(message) {
    renderHeader();
    const name = state.server ? state.server.ServerName : 'EmbyNext';
    viewEl().innerHTML = `
      <div class="login-wrap">
        <div class="login-card">
          <div class="login-brand">
            <span class="logo">${icon('play', 'lg')}</span>
            <div>
              <h1>${esc(name)}</h1>
              <p class="login-sub">EmbyNext · 独立影视索引浏览服务</p>
            </div>
          </div>
          <form id="login-form">
            <div class="field"><label for="login-user">用户名</label><input type="text" id="login-user" autocomplete="username" required autofocus></div>
            <div class="field"><label for="login-pass">密码</label><input type="password" id="login-pass" autocomplete="current-password" required></div>
            <div class="error-text" id="login-error">${esc(message || '')}</div>
            <button class="btn primary wide" type="submit" id="login-submit">登录</button>
          </form>
          <div class="login-foot">
            <span>${icon('shield', 'sm')} 本机账号认证</span>
            <span>Emby 兼容</span>
          </div>
        </div>
      </div>`;
    document.getElementById('login-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      const username = document.getElementById('login-user').value.trim();
      const pw = document.getElementById('login-pass').value;
      const errEl = document.getElementById('login-error');
      const submit = document.getElementById('login-submit');
      errEl.textContent = '';
      if (submit) { submit.disabled = true; submit.classList?.add('loading'); submit.textContent = '正在登录…'; }
      try {
        const auth = await api('/Users/AuthenticateByName', {
          method: 'POST', noAuthRedirect: true,
          headers: { 'X-Emby-Authorization': `Emby Client="EmbyNext Web", Device="Browser", DeviceId="${deviceId()}", Version="1.0"` },
          body: { Username: username, Pw: pw },
        });
        saveSession(auth);
        renderHeader();
        if (location.hash === '#/login') location.hash = '#/';
        else route();
      } catch (err) {
        errEl.textContent = err.message || '登录失败';
        if (submit) { submit.disabled = false; submit.classList?.remove('loading'); submit.textContent = '登录'; }
      }
    });
  }

  /* ---------------- shared movie card / list row ---------------- */
  function movieBadges(ud) {
    const badges = [];
    if (ud.IsFavorite) badges.push('<span class="badge">收藏</span>');
    if (ud.Played) badges.push('<span class="badge ok">已看</span>');
    return badges.join('');
  }

  function viewMode() {
    try { return localStorage.getItem('embynext_view') === 'list' ? 'list' : 'grid'; } catch (e) { return 'grid'; }
  }

  function movieCard(item, extraHtml) {
    const ud = item.UserData || {};
    const sub = [];
    if (item.ProductionYear) sub.push(`<span>${item.ProductionYear}</span>`);
    if (item.CommunityRating) sub.push(`<span class="card-rating">${icon('star', 'sm')}${Number(item.CommunityRating).toFixed(1)}</span>`);
    else if (item.RunTimeTicks) sub.push(`<span>${esc(fmtRuntime(item.RunTimeTicks))}</span>`);
    return `
      <div class="card" data-movie-id="${esc(item.Id)}">
        <button type="button" class="select-box" aria-label="选择影片" aria-checked="false">${icon('check', 'sm')}</button>
        <a class="card-link" href="#/item/${encodeURIComponent(item.Id)}">
          <div class="poster">
            <div class="placeholder"><span class="ph-icon">${icon('film', 'lg')}</span><span>暂无海报</span></div>
            <img loading="lazy" decoding="async" src="${imageURL(item.Id, 'Primary', 320)}" alt="" onerror="this.style.display='none'">
            <div class="badges">${movieBadges(ud)}</div>
          </div>
          <div class="card-meta">
            <div class="card-title">${esc(item.Name)}</div>
            <div class="card-sub">${sub.join('<span class="sep">·</span>')}</div>
          </div>
        </a>
        ${extraHtml || ''}
      </div>`;
  }

  function movieRow(item) {
    const ud = item.UserData || {};
    const meta = [];
    if (item.ProductionYear) meta.push(`<span>${item.ProductionYear}</span>`);
    if (item.RunTimeTicks) meta.push(`<span>${esc(fmtRuntime(item.RunTimeTicks))}</span>`);
    if (item.CommunityRating) meta.push(`<span class="card-rating">${icon('star', 'sm')}${Number(item.CommunityRating).toFixed(1)}</span>`);
    const genres = (item.Genres || []).slice(0, 3).map((g) => `<span class="chip">${esc(g)}</span>`).join('');
    return `
      <div class="movie-row" data-movie-id="${esc(item.Id)}">
        <button type="button" class="select-box" aria-label="选择影片" aria-checked="false">${icon('check', 'sm')}</button>
        <a class="movie-row-thumb" href="#/item/${encodeURIComponent(item.Id)}" tabindex="-1" aria-hidden="true">
          <span class="ph-icon">${icon('film', 'sm')}</span>
          <img loading="lazy" decoding="async" src="${imageURL(item.Id, 'Primary', 120)}" alt="" onerror="this.style.display='none'">
        </a>
        <div class="movie-row-main">
          <a class="movie-row-title" href="#/item/${encodeURIComponent(item.Id)}">${esc(item.Name)}</a>
          <div class="movie-row-sub">
            ${meta.join('<span class="sep">·</span>')}
            ${genres}
            <span class="badges">${movieBadges(ud)}</span>
          </div>
        </div>
        <div class="movie-row-actions">
          <button type="button" class="btn ghost icon small fav ${ud.IsFavorite ? 'active' : ''}" data-row-action="fav" data-id="${esc(item.Id)}" data-tip="${ud.IsFavorite ? '取消收藏' : '收藏'}" aria-label="${ud.IsFavorite ? '取消收藏' : '收藏'}">${icon('heart', 'sm')}</button>
          <button type="button" class="btn ghost icon small ${ud.Played ? 'active' : ''}" data-row-action="played" data-id="${esc(item.Id)}" data-tip="${ud.Played ? '取消已看' : '标记已看'}" aria-label="${ud.Played ? '取消已看' : '标记已看'}">${icon('checkCircle', 'sm')}</button>
        </div>
      </div>`;
  }

  /* ---------------- home ---------------- */
  async function renderHome(seq) {
    const [views, latest] = await Promise.all([
      api(`/Users/${uid()}/Views`),
      api(`/Users/${uid()}/Items/Latest?Limit=18`).catch(() => []),
    ]);
    if (seq !== renderSeq) return;
    const items = views.Items || [];
    const libraries = items.filter((v) => v.CollectionType !== 'boxsets');
    const boxsets = items.find((v) => v.CollectionType === 'boxsets');
    const movieTotal = libraries.reduce((sum, v) => sum + (Number(v.RecursiveItemCount) || 0), 0);
    const boxCount = boxsets ? (Number(boxsets.ChildCount) || Number(boxsets.RecursiveItemCount) || 0) : 0;
    const firstLib = libraries[0];
    const heroAction = firstLib
      ? `<a class="btn primary" href="#/library/${encodeURIComponent(firstLib.Id)}?name=${encodeURIComponent(firstLib.Name)}">${icon('play', 'sm')}开始浏览</a>`
      : `<a class="btn primary" href="#/collections">${icon('layers', 'sm')}查看合集</a>`;
    let html = `
      <div class="page">
        <section class="home-hero">
          <div class="eyebrow">${icon('film', 'sm')} EmbyNext · 影视媒体索引</div>
          <h1>欢迎回来，${esc(state.user ? state.user.Name : '')}</h1>
          <p>统一管理你的 STRM 影片库。版本、资源与 CD 分段清晰归档，收藏与已看状态跨端同步。</p>
          <div class="home-hero-stats">
            <span class="hero-stat"><strong>${fmtNum(movieTotal)}</strong> 部影片</span>
            <span class="hero-stat"><strong>${fmtNum(libraries.length)}</strong> 个媒体库</span>
            <span class="hero-stat"><strong>${fmtNum(boxCount)}</strong> 个合集</span>
          </div>
          <div class="home-hero-actions">
            ${heroAction}
            <a class="btn ghost" href="#/favorites">${icon('heart', 'sm')}我的收藏</a>
            <a class="btn ghost" href="#/watched">${icon('checkCircle', 'sm')}已看记录</a>
          </div>
        </section>
        <div class="page-head">
          <div>
            <h1 class="page-title">媒体库</h1>
            <p class="page-sub">选择媒体库或合集，进入海报墙浏览</p>
          </div>
        </div>
        <div class="view-cards">
          ${items.map((v) => {
            const isBox = v.CollectionType === 'boxsets';
            const href = isBox ? '#/collections' : `#/library/${encodeURIComponent(v.Id)}?name=${encodeURIComponent(v.Name)}`;
            const meta = isBox ? `${fmtNum(v.ChildCount)} 个合集` : `${fmtNum(v.RecursiveItemCount)} 部影片`;
            return `
            <a class="view-card" href="${href}">
              <span class="vc-top"><span class="vc-icon">${icon(isBox ? 'layers' : 'film')}</span><span class="vc-arrow">${icon('arrowRight', 'sm')}</span></span>
              <span class="vc-name">${esc(v.Name)}</span>
              <span class="vc-meta">${meta}</span>
            </a>`;
          }).join('')}
        </div>
        ${latest && latest.length ? `
        <div class="section">
          <div class="section-head">
            <h2>${icon('clock', 'sm')} 最近入库</h2>
            ${firstLib ? `<a class="head-link" href="#/library/${encodeURIComponent(firstLib.Id)}?name=${encodeURIComponent(firstLib.Name)}">查看全部 ${icon('arrowRight', 'sm')}</a>` : ''}
          </div>
          <div class="grid">${latest.map((it) => movieCard(it)).join('')}</div>
        </div>` : ''}
      </div>`;
    viewEl().innerHTML = html;
  }

  /* ---------------- movie grid with infinite scroll ---------------- */
  function skeletonCards(n) {
    let html = '';
    for (let i = 0; i < n; i++) html += '<div class="sk-card"><div class="sk-poster"></div><div class="sk-line"></div><div class="sk-line short"></div></div>';
    return html;
  }

  async function renderGrid(seq, cfg) {
    // cfg: {title, sub, parentId, search, filters, showControls, showFilterChips}
    const baseFilters = cfg.filters || '';
    const ls = {
      parentId: cfg.parentId || '', search: cfg.search || '', filters: baseFilters,
      sortBy: 'SortName', order: 'Ascending',
      start: 0, limit: 60, total: null, loaded: 0, done: false, loading: false,
    };
    const showControls = cfg.showControls !== false;
    const showFilterChips = !!cfg.showFilterChips && !baseFilters;
    let mode = viewMode();
    const itemsById = new Map();
    const selected = new Set();
    let selectMode = false;
    let bulkBusy = false;

    const filtersHtml = showFilterChips ? `
      <div class="chip-tabs" id="grid-filters" role="tablist" aria-label="筛选">
        ${[['', '全部'], ['IsFavorite', '收藏'], ['IsPlayed', '已看'], ['IsUnplayed', '未看']].map(([val, label]) =>
          `<button type="button" class="chip-tab ${ls.filters === val ? 'active' : ''}" data-filter="${val}" role="tab" aria-selected="${ls.filters === val}">${label}</button>`).join('')}
      </div>` : '';

    viewEl().innerHTML = `
      <div class="page">
        <div class="page-head">
          <div>
            <h1 class="page-title">${esc(cfg.title)}</h1>
            <p class="page-sub" id="grid-sub">${esc(cfg.sub || '')}</p>
          </div>
        </div>
        ${showControls ? `
        <div class="filter-bar" role="toolbar" aria-label="筛选与排序">
          <div class="search-field">${icon('search', 'sm')}<input type="search" id="grid-q" placeholder="在当前列表中搜索" value="${esc(ls.search)}" autocomplete="off" aria-label="搜索当前列表"></div>
          ${filtersHtml}
          <div class="filter-select-wrap"><label for="grid-sort">排序</label>
            <select id="grid-sort" aria-label="排序字段">
              <option value="SortName">标题</option>
              <option value="DateCreated">入库时间</option>
              <option value="ProductionYear">年份</option>
              <option value="CommunityRating">评分</option>
              <option value="Runtime">时长</option>
            </select>
          </div>
          <div class="filter-select-wrap"><label for="grid-order">顺序</label>
            <select id="grid-order" aria-label="排序方向">
              <option value="Ascending">升序</option>
              <option value="Descending">降序</option>
            </select>
          </div>
          <button class="btn" id="grid-apply" type="button">${icon('filter', 'sm')}应用</button>
          <span class="spacer"></span>
          <div class="view-switch" role="group" aria-label="视图切换">
            <button type="button" class="btn icon small ${mode === 'grid' ? 'active' : ''}" id="view-grid" data-view="grid" data-tip="海报墙" aria-label="海报墙视图">${icon('grid', 'sm')}</button>
            <button type="button" class="btn icon small ${mode === 'list' ? 'active' : ''}" id="view-list" data-view="list" data-tip="列表" aria-label="列表视图">${icon('list', 'sm')}</button>
          </div>
          <button class="btn small" id="batch-toggle" type="button" aria-pressed="false" data-tip="批量选择">${icon('checkCircle', 'sm')}<span>批量选择</span></button>
          <span class="result-meta" id="grid-status"></span>
        </div>` : `
        <div class="filter-bar" role="toolbar" aria-label="列表信息">
          <span class="spacer"></span>
          <div class="view-switch" role="group" aria-label="视图切换">
            <button type="button" class="btn icon small ${mode === 'grid' ? 'active' : ''}" id="view-grid" data-view="grid" data-tip="海报墙" aria-label="海报墙视图">${icon('grid', 'sm')}</button>
            <button type="button" class="btn icon small ${mode === 'list' ? 'active' : ''}" id="view-list" data-view="list" data-tip="列表" aria-label="列表视图">${icon('list', 'sm')}</button>
          </div>
          <span class="result-meta" id="grid-status"></span>
        </div>`}
        <div class="${mode === 'list' ? 'movie-list' : 'grid'}" id="grid"></div>
        <div class="grid-skeleton" id="grid-skeleton">${skeletonCards(12)}</div>
        <div class="empty" id="grid-empty" style="display:none">
          <div class="big">${icon('film', 'lg')}</div>
          <div class="empty-title">没有找到影片</div>
          <div class="empty-desc">${ls.search ? '换个关键词试试，或调整筛选条件。' : '当前列表为空，调整筛选或稍后再试。'}</div>
        </div>
        <div class="load-more" id="grid-sentinel"></div>
        <div class="bulk-bar" id="bulk-bar" role="region" aria-label="批量操作">
          <span class="bulk-count"><span class="num" id="bulk-num">0</span> 已选择</span>
          <button class="btn small" type="button" data-bulk="fav-add">${icon('heart', 'sm')}收藏</button>
          <button class="btn small" type="button" data-bulk="fav-remove">取消收藏</button>
          <button class="btn small" type="button" data-bulk="played-add">${icon('checkCircle', 'sm')}标记已看</button>
          <button class="btn small" type="button" data-bulk="played-remove">取消已看</button>
          <button class="btn ghost small" type="button" data-bulk="clear">取消选择</button>
        </div>
      </div>`;

    const gridEl = document.getElementById('grid');
    const statusEl = document.getElementById('grid-status');
    const sentinel = document.getElementById('grid-sentinel');
    const emptyEl = document.getElementById('grid-empty');
    const skelEl = document.getElementById('grid-skeleton');
    const bulkBar = document.getElementById('bulk-bar');
    const bulkNum = document.getElementById('bulk-num');
    const batchBtn = document.getElementById('batch-toggle');

    function updateStatus() {
      if (ls.total == null) { statusEl.textContent = '加载中…'; return; }
      if (ls.total === 0) { statusEl.textContent = '共 0 部'; return; }
      if (ls.done) statusEl.textContent = `已全部加载 ${ls.loaded} / ${ls.total} 部`;
      else statusEl.textContent = `已加载 ${ls.loaded} / ${ls.total} 部，继续下滑加载更多`;
    }

    function cardEl(id) {
      try { return typeof gridEl.querySelector === 'function' ? gridEl.querySelector(`[data-movie-id="${id}"]`) : null; } catch (e) { return null; }
    }

    function syncBulkBar() {
      const n = selected.size;
      if (bulkNum) bulkNum.textContent = String(n);
      if (bulkBar && bulkBar.classList) bulkBar.classList.toggle('show', n > 0);
    }

    function syncCard(id) {
      const el = cardEl(id);
      if (!el || !el.classList) return;
      const on = selected.has(id);
      el.classList.toggle('selected', on);
      const box = el.querySelector ? el.querySelector('.select-box') : null;
      if (box && box.setAttribute) box.setAttribute('aria-checked', on ? 'true' : 'false');
    }

    function clearSelection() {
      for (const id of selected) syncCard(id);
      selected.clear();
      syncBulkBar();
    }

    function setSelectMode(on) {
      selectMode = !!on;
      if (gridEl.classList) gridEl.classList.toggle('select-mode', selectMode);
      if (batchBtn) {
        if (batchBtn.classList) batchBtn.classList.toggle('active', selectMode);
        if (batchBtn.setAttribute) batchBtn.setAttribute('aria-pressed', selectMode ? 'true' : 'false');
        const label = batchBtn.querySelector ? batchBtn.querySelector('span') : null;
        if (label) label.textContent = selectMode ? '完成选择' : '批量选择';
      }
      if (!selectMode) clearSelection();
    }

    function toggleSelect(id) {
      if (!id) return;
      if (selected.has(id)) selected.delete(id); else selected.add(id);
      syncCard(id);
      syncBulkBar();
    }

    function syncItemDOM(id) {
      const it = itemsById.get(String(id));
      const el = cardEl(id);
      if (!it || !el) return;
      const ud = it.UserData || {};
      const badges = el.querySelector ? el.querySelector('.badges') : null;
      if (badges) badges.innerHTML = movieBadges(ud);
      qa(el, '[data-row-action="fav"]').forEach((btn) => {
        btn.classList?.toggle('active', !!ud.IsFavorite);
        btn.dataset.tip = ud.IsFavorite ? '取消收藏' : '收藏';
        btn.setAttribute?.('aria-label', ud.IsFavorite ? '取消收藏' : '收藏');
      });
      qa(el, '[data-row-action="played"]').forEach((btn) => {
        btn.classList?.toggle('active', !!ud.Played);
        btn.dataset.tip = ud.Played ? '取消已看' : '标记已看';
        btn.setAttribute?.('aria-label', ud.Played ? '取消已看' : '标记已看');
      });
    }

    async function rowAction(id, action) {
      const it = itemsById.get(String(id));
      if (!it) return;
      const ud = it.UserData || {};
      const isFav = action === 'fav';
      const cur = isFav ? !!ud.IsFavorite : !!ud.Played;
      const path = isFav ? `/Users/${uid()}/FavoriteItems/${id}` : `/Users/${uid()}/PlayedItems/${id}`;
      try {
        const data = await api(path, { method: cur ? 'DELETE' : 'POST' });
        it.UserData = Object.assign({}, ud, data);
        syncItemDOM(id);
        if (ls.filters) reload();
        else toast(isFav ? (data.IsFavorite ? '已收藏' : '已取消收藏') : (data.Played ? '已标记为已看' : '已取消已看'));
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }

    async function applyBulk(action) {
      if (bulkBusy || selected.size === 0) return;
      if (action === 'clear') { clearSelection(); return; }
      const ids = Array.from(selected);
      const config = {
        'fav-add': { path: (id) => `/Users/${uid()}/FavoriteItems/${id}`, method: 'POST' },
        'fav-remove': { path: (id) => `/Users/${uid()}/FavoriteItems/${id}`, method: 'DELETE' },
        'played-add': { path: (id) => `/Users/${uid()}/PlayedItems/${id}`, method: 'POST' },
        'played-remove': { path: (id) => `/Users/${uid()}/PlayedItems/${id}`, method: 'DELETE' },
      }[action];
      if (!config) return;
      bulkBusy = true;
      qa(bulkBar, '[data-bulk]').forEach((b) => { b.disabled = true; });
      let ok = 0; let failed = 0;
      let cursor = 0;
      const worker = async () => {
        while (cursor < ids.length) {
          const id = ids[cursor++];
          try {
            const data = await api(config.path(id), { method: config.method });
            const it = itemsById.get(String(id));
            if (it) it.UserData = Object.assign({}, it.UserData, data);
            syncItemDOM(id);
            ok++;
          } catch (e) { failed++; }
        }
      };
      await Promise.all(Array.from({ length: Math.min(4, ids.length) }, worker));
      bulkBusy = false;
      qa(bulkBar, '[data-bulk]').forEach((b) => { b.disabled = false; });
      if (failed) toast(`已完成 ${ok} 项，失败 ${failed} 项`, true);
      else toast(`已更新 ${ok} 部影片`);
      if (ls.filters) { clearSelection(); reload(); }
      else { clearSelection(); }
    }

    async function loadMore() {
      if (ls.loading || ls.done || seq !== renderSeq) return;
      const request = new AbortController();
      gridRequest = request;
      ls.loading = true; updateStatus();
      try {
        const q = new URLSearchParams();
        if (ls.parentId) q.set('ParentId', ls.parentId);
        q.set('Recursive', 'true');
        q.set('IncludeItemTypes', 'Movie');
        q.set('StartIndex', String(ls.start));
        q.set('Limit', String(ls.limit));
        q.set('SortBy', ls.sortBy);
        q.set('SortOrder', ls.order);
        if (ls.search) q.set('SearchTerm', ls.search);
        if (ls.filters) q.set('Filters', ls.filters);
        const res = await api(`/Users/${uid()}/Items?${q.toString()}`, { signal: request.signal });
        if (seq !== renderSeq || request.signal.aborted) return;
        if (skelEl) skelEl.style.display = 'none';
        ls.total = res.TotalRecordCount;
        const items = res.Items || [];
        for (const it of items) itemsById.set(String(it.Id), it);
        if (items.length === 0) ls.done = true;
        gridEl.insertAdjacentHTML('beforeend', items.map((it) => mode === 'list' ? movieRow(it) : movieCard(it)).join(''));
        ls.loaded += items.length;
        ls.start += items.length;
        if (ls.start >= ls.total || items.length < ls.limit) ls.done = true;
        if (emptyEl) emptyEl.style.display = ls.total === 0 ? 'block' : 'none';
        updateStatus();
        if (!ls.done) {
          // Trigger next page if the sentinel is already visible.
          const rect = sentinel.getBoundingClientRect();
          if (rect.top < window.innerHeight + 600) setTimeout(loadMore, 30);
        }
      } catch (err) {
        if (seq !== renderSeq || request.signal.aborted) return;
        if (skelEl) skelEl.style.display = 'none';
        if (!err.handled) toast(err.message || '加载失败', true);
        statusEl.textContent = '加载失败';
      } finally {
        if (gridRequest === request) {
          gridRequest = null;
          ls.loading = false;
        }
      }
    }

    function renderLoaded() {
      const items = Array.from(itemsById.values());
      if (gridEl.classList) gridEl.className = mode === 'list' ? 'movie-list' : 'grid';
      gridEl.innerHTML = items.map((it) => mode === 'list' ? movieRow(it) : movieCard(it)).join('');
      for (const id of selected) syncCard(id);
      const vg = document.getElementById('view-grid');
      const vl = document.getElementById('view-list');
      if (vg && vg.classList) vg.classList.toggle('active', mode === 'grid');
      if (vl && vl.classList) vl.classList.toggle('active', mode === 'list');
    }

    function reload() {
      gridRequest?.abort();
      setSelectMode(false);
      ls.start = 0; ls.total = null; ls.loaded = 0; ls.done = false; ls.loading = false;
      itemsById.clear();
      gridEl.innerHTML = '';
      if (emptyEl) emptyEl.style.display = 'none';
      if (skelEl) skelEl.style.display = '';
      loadMore();
    }

    if (ls.filters) {
      const field = ls.filters === 'IsFavorite' ? 'IsFavorite' : 'Played';
      gridEl.addEventListener('user-data', ({ detail }) => {
        // Membership changes also shift the offset for the next page.
        if (detail.some((change) => {
          const id = String(change.ItemId);
          if (!/^\d+$/.test(id) || typeof change[field] !== 'boolean') return false;
          const listed = !!gridEl.querySelector(`[data-movie-id="${id}"]`);
          return ls.loading || !ls.done || listed !== change[field];
        })) reload();
      });
    }

    gridEl.addEventListener('click', (e) => {
      const closest = (t, sel) => (t && typeof t.closest === 'function') ? t.closest(sel) : null;
      const actionBtn = closest(e.target, '[data-row-action]');
      if (actionBtn) {
        e.preventDefault();
        rowAction(actionBtn.dataset.id, actionBtn.dataset.rowAction);
        return;
      }
      if (!selectMode) return;
      const card = closest(e.target, '.card, .movie-row');
      if (!card) return;
      if (closest(e.target, 'a')) e.preventDefault();
      e.stopPropagation();
      toggleSelect(card.dataset.movieId);
    });

    if (showControls) {
      const sortEl = document.getElementById('grid-sort');
      const orderEl = document.getElementById('grid-order');
      if (sortEl) sortEl.value = ls.sortBy;
      if (orderEl) orderEl.value = ls.order;
      const apply = () => {
        const qEl = document.getElementById('grid-q');
        ls.search = qEl ? qEl.value.trim() : '';
        ls.sortBy = sortEl ? sortEl.value : ls.sortBy;
        ls.order = orderEl ? orderEl.value : ls.order;
        reload();
      };
      const applyBtn = document.getElementById('grid-apply');
      if (applyBtn) applyBtn.addEventListener('click', apply);
      const qEl = document.getElementById('grid-q');
      if (qEl) qEl.addEventListener('keydown', (e) => { if (e.key === 'Enter') apply(); });
      if (sortEl) sortEl.addEventListener('change', apply);
      if (orderEl) orderEl.addEventListener('change', apply);
      qa(document.getElementById('grid-filters'), '[data-filter]').forEach((tab) => {
        tab.addEventListener('click', () => {
          ls.filters = tab.dataset.filter || '';
          qa(document.getElementById('grid-filters'), '[data-filter]').forEach((t) => {
            const on = (t.dataset.filter || '') === ls.filters;
            t.classList?.toggle('active', on);
            t.setAttribute?.('aria-selected', on ? 'true' : 'false');
          });
          reload();
        });
      });
      const batch = document.getElementById('batch-toggle');
      if (batch) batch.addEventListener('click', () => setSelectMode(!selectMode));
      qa(bulkBar, '[data-bulk]').forEach((btn) => btn.addEventListener('click', () => applyBulk(btn.dataset.bulk)));
    }
    const vg = document.getElementById('view-grid');
    const vl = document.getElementById('view-list');
    const switchView = (next) => {
      if (mode === next) return;
      mode = next;
      try { localStorage.setItem('embynext_view', mode); } catch (e) {}
      renderLoaded();
    };
    if (vg) vg.addEventListener('click', () => switchView('grid'));
    if (vl) vl.addEventListener('click', () => switchView('list'));

    if (gridObserver) gridObserver.disconnect();
    gridObserver = new IntersectionObserver((entries) => {
      for (const en of entries) if (en.isIntersecting) loadMore();
    }, { rootMargin: '600px 0px' });
    gridObserver.observe(sentinel);
    await loadMore();
  }

  /* ---------------- detail ---------------- */
  async function renderDetail(seq, id) {
    viewEl().innerHTML = `<div class="empty block"><div class="big"><span class="spinner"></span></div><div class="empty-title">正在加载影片详情…</div></div>`;
    const [item, res, cols, allCols] = await Promise.all([
      api(`/Users/${uid()}/Items/${encodeURIComponent(id)}`),
      api(`/EmbyNext/Items/${encodeURIComponent(id)}/Resources`).catch(() => null),
      api(`/EmbyNext/Items/${encodeURIComponent(id)}/Collections`).catch(() => ({ CollectionIds: [] })),
      api('/Collections?Limit=200').catch(() => ({ Items: [] })),
    ]);
    if (seq !== renderSeq) return;
    const ud = item.UserData || {};
    const member = new Set((cols && cols.CollectionIds) || []);
    const collections = (allCols && allCols.Items) || [];
    const bd = (i, w) => `/Items/${encodeURIComponent(item.Id)}/Images/Backdrop/${i}?maxWidth=${w}&api_key=${encodeURIComponent(state.token)}`;
    const backdrops = (res && res.images && res.images.backdrops) || 0;

    const meta = [];
    if (item.ProductionYear) meta.push(`<span class="meta-pill">${item.ProductionYear}</span>`);
    if (item.PremiereDate) meta.push(`<span class="meta-pill">${icon('clock', 'sm')}${esc(String(item.PremiereDate).slice(0, 10))}</span>`);
    if (item.RunTimeTicks) meta.push(`<span class="meta-pill">${esc(fmtRuntime(item.RunTimeTicks))}</span>`);
    if (item.CommunityRating) meta.push(`<span class="meta-pill rating">${icon('star', 'sm')} ${Number(item.CommunityRating).toFixed(1)}</span>`);
    if (item.OfficialRating) meta.push(`<span class="meta-pill">${esc(item.OfficialRating)}</span>`);
    if (res && res.code) meta.push(`<span class="meta-pill mono">${esc(res.code)}</span>`);

    let versionsHtml = '';
    if (res && res.versions && res.versions.length) {
      versionsHtml = res.versions.map((v) => `
        <div class="version-block">
          <div class="version-head">
            <span class="version-name">${esc(v.name)}</span>
            <span class="badge plain">${v.resources.length} 份资源</span>
          </div>
          ${v.resources.map((r) => `
            <div class="resource-card ${r.status !== 'ok' ? 'review' : ''}">
              <div class="resource-head">
                <span class="resource-label">${esc(r.label)}</span>
                ${r.segmented ? `<span class="badge accent">${icon('layers', 'sm')}CD 分段 ${r.files.length} 段</span>` : `<span class="badge plain">完整</span>`}
                ${r.status !== 'ok' ? `<span class="badge warn">${icon('alert', 'sm')}待核对</span>` : ''}
              </div>
              ${r.anomalyReason ? `<div class="anomaly">${icon('alert', 'sm')}${esc(r.anomalyReason)}</div>` : ''}
              ${r.files.map((f) => `
                <div class="file-row">
                  ${f.segment ? `<span class="seg-tag">CD${f.segment}</span>` : `${icon('film', 'sm')}`}
                  <span class="file-name">${esc(f.fileName)}</span>
                  <span class="file-path">${esc(f.relativePath)}</span>
                </div>`).join('')}
            </div>`).join('')}
        </div>`).join('');
    } else {
      versionsHtml = '<div class="dim">无版本 / 资源信息</div>';
    }

    let backdropHtml = '';
    if (backdrops > 0) {
      let imgs = '';
      for (let i = 0; i < Math.min(backdrops, 8); i++) {
        imgs += `<a class="backdrop-item" href="${bd(i, 1600)}" target="_blank" rel="noopener"><img loading="lazy" decoding="async" src="${bd(i, 360)}" alt="剧照 ${i + 1}"></a>`;
      }
      backdropHtml = `
        <section class="section">
          <div class="section-head"><h2>${icon('image', 'sm')} 剧照 <span class="count">${backdrops} 张</span></h2></div>
          <div class="backdrop-grid">${imgs}</div>
        </section>`;
    }

    const people = (item.People || []).map((p) => {
      const roleParts = [];
      if (p.Role) roleParts.push(p.Role);
      if (p.Type && p.Type !== 'Actor') roleParts.push(p.Type === 'Director' ? '导演' : (p.Type === 'Writer' ? '编剧' : p.Type));
      const role = roleParts.join(' · ');
      return `<div class="person-card"><span class="person-avatar">${esc((p.Name || '?').slice(0, 1))}</span><span class="person-copy"><span class="person-name">${esc(p.Name)}</span>${role ? `<span class="person-role">${esc(role)}</span>` : ''}</span></div>`;
    }).join('');
    const genres = (item.Genres || []).map((g) => `<span class="chip genre">${esc(g)}</span>`).join('');
    const tags = (item.Tags || []).map((t) => `<span class="chip tag">#${esc(t)}</span>`).join('');

    const collectionsHtml = collections.length ? collections.map((c) => `
      <label class="collection-check"><input type="checkbox" class="col-cb" data-cid="${esc(c.Id)}" ${member.has(c.Id) ? 'checked' : ''}><span>${esc(c.Name)}</span><span class="col-count">${c.ChildCount || 0} 部</span></label>`).join('') : '<div class="dim">还没有合集，可在下方新建。</div>';

    viewEl().innerHTML = `
      <div class="page">
        <div class="page-head" style="margin-bottom:16px">
          <a class="btn ghost small" href="#/">${icon('arrowLeft', 'sm')}返回首页</a>
        </div>
        <article class="detail-hero">
          ${backdrops > 0 ? `<div class="detail-backdrop" style="background-image:url('${bd(0, 1600)}')"></div>` : ''}
          <div class="detail-hero-inner">
            <div class="detail-poster">
              <div class="placeholder"><span class="ph-icon">${icon('film', 'lg')}</span><span>暂无海报</span></div>
              <img src="${imageURL(item.Id, 'Primary', 480)}" alt="" onerror="this.style.display='none'">
            </div>
            <div class="detail-info">
              <div class="eyebrow">${icon('film', 'sm')} ${esc((res && res.code) || 'MOVIE')} · 影片详情</div>
              <h1 class="detail-title">${esc(item.Name)}</h1>
              ${item.OriginalTitle ? `<div class="detail-alt">${esc(item.OriginalTitle)}</div>` : ''}
              <div class="meta-row">${meta.join('')}</div>
              <div class="detail-actions">
                <button class="btn fav ${ud.IsFavorite ? 'active' : ''}" id="btn-fav" type="button">${icon('heart', 'sm')}<span>${ud.IsFavorite ? '已收藏' : '收藏'}</span></button>
                <button class="btn ${ud.Played ? 'active' : ''}" id="btn-played" type="button">${icon('checkCircle', 'sm')}<span>${ud.Played ? '已看' : '标记已看'}</span></button>
                <button class="btn ghost" id="btn-collections" type="button">${icon('layers', 'sm')}<span>合集管理</span></button>
                <button class="btn ghost" id="btn-resources" type="button">${icon('hardDrive', 'sm')}<span>资源清单</span></button>
              </div>
              <p class="detail-overview">${item.Overview ? esc(item.Overview) : '<span class="dim">暂无简介</span>'}</p>
              ${(genres || tags) ? `<div class="chips">${genres}${tags}</div>` : ''}
            </div>
          </div>
        </article>

        ${people ? `
        <section class="section">
          <div class="section-head"><h2>${icon('users', 'sm')} 演员与制作 <span class="count">${(item.People || []).length} 人</span></h2></div>
          <div class="person-grid">${people}</div>
        </section>` : ''}

        <section class="section" id="versions-section">
          <div class="section-head">
            <h2>${icon('hardDrive', 'sm')} 版本与资源 <span class="count">${res && res.versions ? res.versions.length : 0} 个版本</span></h2>
          </div>
          <div class="panel">${versionsHtml}</div>
        </section>

        ${backdropHtml}

        <section class="section">
          <div class="section-head">
            <h2>${icon('layers', 'sm')} 所属合集</h2>
            <button class="btn small" id="btn-collections-2" type="button">${icon('edit', 'sm')}管理合集</button>
          </div>
          <div class="panel"><div class="collection-chips" id="detail-collections"></div></div>
        </section>
      </div>`;

    const summaryEl = document.getElementById('detail-collections');
    function renderCollectionChips() {
      if (!summaryEl) return;
      if (!collections.length) { summaryEl.innerHTML = '<span class="dim">还没有合集</span>'; return; }
      const current = collections.filter((c) => member.has(c.Id));
      summaryEl.innerHTML = current.length
        ? current.map((c) => `<a class="chip genre" href="#/collection/${encodeURIComponent(c.Id)}">${icon('layers', 'sm')}${esc(c.Name)}</a>`).join('')
        : '<span class="dim">未加入任何合集</span>';
    }
    renderCollectionChips();

    function openCollectionDrawer() {
      openDrawer({
        title: '合集管理',
        sub: item.Name,
        body: `
          <p class="form-hint">勾选即加入合集，取消勾选即移出；移出合集不会删除影片。</p>
          <div class="collection-list" id="collections-box">${collectionsHtml}</div>
          <div class="collection-create">
            <input type="text" id="new-collection-name" placeholder="新建合集名称" autocomplete="off">
            <button class="btn primary" id="new-collection-btn" type="button">${icon('plus', 'sm')}新建并加入</button>
          </div>`,
        onMount: (root) => {
          qa(root, '.col-cb').forEach((cb) => {
            cb.addEventListener('change', async () => {
              const cid = cb.dataset.cid;
              try {
                if (cb.checked) { await api(`/Collections/${cid}/Items?Ids=${item.Id}`, { method: 'POST' }); member.add(cid); }
                else { await api(`/Collections/${cid}/Items?Ids=${item.Id}`, { method: 'DELETE' }); member.delete(cid); }
                renderCollectionChips();
                toast(cb.checked ? '已加入合集' : '已移出合集');
              } catch (e) { cb.checked = !cb.checked; if (!e.handled) toast(e.message, true); }
            });
          });
          const createBtn = document.getElementById('new-collection-btn');
          if (createBtn) createBtn.addEventListener('click', async () => {
            const input = document.getElementById('new-collection-name');
            const name = input ? input.value.trim() : '';
            if (!name) { toast('请输入合集名称', true); if (input?.focus) input.focus(); return; }
            try {
              const box = await api('/Collections?Name=' + encodeURIComponent(name), { method: 'POST' });
              await api(`/Collections/${box.Id}/Items?Ids=${item.Id}`, { method: 'POST' });
              toast('已创建合集并加入');
              closeDrawer();
              route();
            } catch (e) { if (!e.handled) toast(e.message, true); }
          });
        },
      });
    }
    const openBtn = document.getElementById('btn-collections');
    const openBtn2 = document.getElementById('btn-collections-2');
    if (openBtn) openBtn.addEventListener('click', openCollectionDrawer);
    if (openBtn2) openBtn2.addEventListener('click', openCollectionDrawer);
    const resBtn = document.getElementById('btn-resources');
    if (resBtn) resBtn.addEventListener('click', () => {
      const target = document.getElementById('versions-section');
      if (target && target.scrollIntoView) target.scrollIntoView({ behavior: 'smooth', block: 'start' });
    });

    const btnFav = document.getElementById('btn-fav');
    const btnPlayed = document.getElementById('btn-played');
    function updateState(data) {
      ud.IsFavorite = data.IsFavorite;
      ud.Played = data.Played;
      if (btnFav) {
        if (btnFav.classList) btnFav.classList.toggle('active', !!ud.IsFavorite);
        btnFav.innerHTML = `${icon('heart', 'sm')}<span>${ud.IsFavorite ? '已收藏' : '收藏'}</span>`;
      }
      if (btnPlayed) {
        if (btnPlayed.classList) btnPlayed.classList.toggle('active', !!ud.Played);
        btnPlayed.innerHTML = `${icon('checkCircle', 'sm')}<span>${ud.Played ? '已看' : '标记已看'}</span>`;
      }
    }
    if (btnFav) {
      btnFav.addEventListener('user-data', ({ detail }) => {
        if (String(detail.ItemId) === String(item.Id)) updateState(detail);
      });
      btnFav.addEventListener('click', async () => {
        try {
          const method = ud.IsFavorite ? 'DELETE' : 'POST';
          const data = await api(`/Users/${uid()}/FavoriteItems/${item.Id}`, { method });
          updateState(data);
          toast(ud.IsFavorite ? '已收藏' : '已取消收藏');
        } catch (e) { if (!e.handled) toast(e.message, true); }
      });
    }
    if (btnPlayed) btnPlayed.addEventListener('click', async () => {
      try {
        const method = ud.Played ? 'DELETE' : 'POST';
        const data = await api(`/Users/${uid()}/PlayedItems/${item.Id}`, { method });
        updateState(data);
        toast(ud.Played ? '已标记为已看' : '已取消已看');
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
  }

  /* ---------------- collections ---------------- */
  async function askCreateCollection() {
    const name = await openModal({
      title: '新建合集',
      desc: '为影片分组整理合集，之后可随时添加或移出成员。',
      input: { label: '合集名称', placeholder: '例如：系列精选', requiredMessage: '请输入合集名称' },
      confirmText: '创建合集',
    });
    if (!name) return;
    try {
      await api('/Collections?Name=' + encodeURIComponent(name), { method: 'POST' });
      toast('合集已创建');
      route();
    } catch (e) { if (!e.handled) toast(e.message, true); }
  }

  async function renderCollections(seq) {
    const data = await api('/Collections?Limit=200');
    if (seq !== renderSeq) return;
    const items = data.Items || [];
    viewEl().innerHTML = `
      <div class="page">
        <div class="page-head">
          <div>
            <h1 class="page-title">合集</h1>
            <p class="page-sub">共 ${items.length} 个合集 · 可创建、重命名、删除及管理成员</p>
          </div>
          <button class="btn primary" id="col-create" type="button">${icon('plus', 'sm')}新建合集</button>
        </div>
        ${items.length === 0 ? `
        <div class="empty block">
          <div class="big">${icon('layers', 'lg')}</div>
          <div class="empty-title">还没有合集</div>
          <div class="empty-desc">创建合集，把相关影片整理到一起。</div>
          <button class="btn primary" id="col-create-empty" type="button">${icon('plus', 'sm')}新建合集</button>
        </div>` : `
        <div class="story-list">
          ${items.map((c) => `
          <div class="collection-row">
            <a class="collection-row-main" href="#/collection/${encodeURIComponent(c.Id)}">
              <span class="collection-row-icon">${icon('layers')}</span>
              <span class="grow">
                <span class="collection-row-name">${esc(c.Name)}</span>
                <span class="collection-row-meta">${c.ChildCount || 0} 部影片 · 创建于 ${esc(fmtTime(c.DateCreated))}</span>
              </span>
            </a>
            <div class="collection-row-actions">
              <a class="btn small ghost" href="#/collection/${encodeURIComponent(c.Id)}">打开</a>
              <button class="btn ghost icon small col-rename" type="button" data-id="${esc(c.Id)}" data-name="${esc(c.Name)}" data-tip="重命名" aria-label="重命名">${icon('edit', 'sm')}</button>
              <button class="btn ghost icon small danger col-delete" type="button" data-id="${esc(c.Id)}" data-name="${esc(c.Name)}" data-tip="删除" aria-label="删除">${icon('trash', 'sm')}</button>
            </div>
          </div>`).join('')}
        </div>`}
      </div>`;

    const createBtn = document.getElementById('col-create');
    if (createBtn) createBtn.addEventListener('click', askCreateCollection);
    const createEmpty = document.getElementById('col-create-empty');
    if (createEmpty) createEmpty.addEventListener('click', askCreateCollection);
    qa(viewEl(), '.col-rename').forEach((b) => b.addEventListener('click', async () => {
      const name = await openModal({
        title: '重命名合集',
        input: { label: '合集名称', value: b.dataset.name, requiredMessage: '请输入合集名称' },
        confirmText: '保存',
      });
      if (!name) return;
      try {
        await api(`/Collections/${b.dataset.id}?Name=` + encodeURIComponent(name), { method: 'POST' });
        toast('已重命名'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
    qa(viewEl(), '.col-delete').forEach((b) => b.addEventListener('click', async () => {
      const ok = await openModal({
        title: '删除合集',
        desc: `确定删除合集「${b.dataset.name}」？合集内的影片不会被删除。`,
        confirmText: '删除',
        danger: true,
      });
      if (!ok) return;
      try {
        await api(`/Collections/${b.dataset.id}`, { method: 'DELETE' });
        toast('合集已删除'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
  }

  async function renderCollectionDetail(seq, cid) {
    const [col, members] = await Promise.all([
      api(`/Users/${uid()}/Items/${encodeURIComponent(cid)}`),
      api(`/Collections/${encodeURIComponent(cid)}/Items?Limit=500`),
    ]);
    if (seq !== renderSeq) return;
    const items = members.Items || [];
    const created = col.DateCreated ? ` · 创建于 ${esc(fmtTime(col.DateCreated))}` : '';
    viewEl().innerHTML = `
      <div class="page">
        <div class="page-head" style="margin-bottom:14px">
          <a class="btn ghost small" href="#/collections">${icon('arrowLeft', 'sm')}合集列表</a>
        </div>
        <section class="collection-hero">
          <span class="hero-icon">${icon('layers', 'lg')}</span>
          <div class="hero-copy">
            <h1>${esc(col.Name)}</h1>
            <p>${items.length} 部影片${created}</p>
          </div>
          <button class="btn danger small" id="col-del-btn" type="button">${icon('trash', 'sm')}删除合集</button>
        </section>
        <div class="filter-bar" role="toolbar" aria-label="添加影片">
          <div class="search-field">${icon('search', 'sm')}<input type="search" id="col-add-q" placeholder="搜索影片标题 / 番号以添加" autocomplete="off" aria-label="搜索要添加的影片"></div>
          <button class="btn primary" id="col-add-search" type="button">${icon('plus', 'sm')}搜索添加</button>
          <span class="spacer"></span>
          <span class="result-meta">${items.length} 部影片</span>
        </div>
        <div class="col-add-results" id="col-add-results"></div>
        ${items.length === 0 ? `
        <div class="empty block">
          <div class="big">${icon('film', 'lg')}</div>
          <div class="empty-title">合集里还没有影片</div>
          <div class="empty-desc">在上方搜索影片并加入这个合集。</div>
        </div>` : `
        <div class="grid">
          ${items.map((it) => movieCard(it, `<button class="btn small danger col-remove" type="button" data-mid="${esc(it.Id)}" style="margin-top:8px;width:100%">${icon('x', 'sm')}移出合集</button>`)).join('')}
        </div>`}
      </div>`;

    const delBtn = document.getElementById('col-del-btn');
    if (delBtn) delBtn.addEventListener('click', async () => {
      const ok = await openModal({
        title: '删除合集',
        desc: `确定删除合集「${col.Name}」？影片本身不会被删除。`,
        confirmText: '删除',
        danger: true,
      });
      if (!ok) return;
      try { await api(`/Collections/${cid}`, { method: 'DELETE' }); toast('合集已删除'); location.hash = '#/collections'; } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    qa(viewEl(), '.col-remove').forEach((b) => b.addEventListener('click', async () => {
      try {
        await api(`/Collections/${cid}/Items?Ids=${b.dataset.mid}`, { method: 'DELETE' });
        toast('已移出合集'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
    const searchAdd = async () => {
      const qEl = document.getElementById('col-add-q');
      const q = qEl ? qEl.value.trim() : '';
      if (!q) return;
      const results = document.getElementById('col-add-results');
      results.innerHTML = '<div class="result-list"><div class="result-row"><span class="spinner"></span><span class="muted">搜索中…</span></div></div>';
      try {
        const res = await api(`/Users/${uid()}/Items?SearchTerm=${encodeURIComponent(q)}&Recursive=true&IncludeItemTypes=Movie&Limit=12`);
        const list = res.Items || [];
        if (!list.length) { results.innerHTML = '<div class="result-list"><div class="result-row"><span class="dim">没有匹配的影片</span></div></div>'; return; }
        results.innerHTML = `<div class="result-list">${list.map((it) => `
          <div class="result-row">
            <div class="result-row-main">
              <div class="result-row-title">${esc(it.Name)}</div>
              <div class="result-row-sub">${[it.ProductionYear, it.RunTimeTicks ? fmtRuntime(it.RunTimeTicks) : ''].filter(Boolean).map(esc).join(' · ')}</div>
            </div>
            <button class="btn small primary col-add-one" type="button" data-mid="${esc(it.Id)}">${icon('plus', 'sm')}加入合集</button>
          </div>`).join('')}</div>`;
        qa(results, '.col-add-one').forEach((b) => b.addEventListener('click', async () => {
          try {
            await api(`/Collections/${cid}/Items?Ids=${b.dataset.mid}`, { method: 'POST' });
            toast('已加入合集'); route();
          } catch (e) { if (!e.handled) toast(e.message, true); }
        }));
      } catch (e) { results.innerHTML = `<div class="result-list"><div class="result-row"><span class="muted">搜索失败：${esc(e.message)}</span></div></div>`; }
    };
    const searchBtn = document.getElementById('col-add-search');
    if (searchBtn) searchBtn.addEventListener('click', searchAdd);
    const qEl = document.getElementById('col-add-q');
    if (qEl) qEl.addEventListener('keydown', (e) => { if (e.key === 'Enter') searchAdd(); });
  }

  /* ---------------- admin ---------------- */
  let adminTab = 'overview';
  async function renderAdmin(seq) {
    if (!state.user || !state.user.Policy || !state.user.Policy.IsAdministrator) {
      viewEl().innerHTML = `<div class="page"><div class="empty block"><div class="big">${icon('shield', 'lg')}</div><div class="empty-title">需要管理员权限</div><div class="empty-desc">请使用管理员账号登录后访问管理控制台。</div></div></div>`;
      return;
    }
    const [status, users, anomalies, misses] = await Promise.all([
      api('/EmbyNext/Admin/Status'),
      api('/EmbyNext/Admin/Users'),
      api('/EmbyNext/Admin/Anomalies'),
      api('/EmbyNext/Admin/CompatMisses'),
    ]);
    if (seq !== renderSeq) return;
    const s = status.stats || {};
    const mem = status.memory || {};
    const running = !!status.scannerRunning;
    const tiles = [
      { label: '影片', value: fmtNum(s.movies), hint: '部已索引', accent: true },
      { label: '版本', value: fmtNum(s.versions), hint: '个版本记录' },
      { label: '资源', value: fmtNum(s.resources), hint: '份可播放资源' },
      { label: 'STRM 文件', value: fmtNum(s.files), hint: '个索引文件' },
      { label: 'CD 分段资源', value: fmtNum(s.segmentedResources), hint: '份分段资源' },
      { label: '分段异常', value: fmtNum(s.segmentedAnomalies), hint: '项待核对', warn: Number(s.segmentedAnomalies) > 0 },
      { label: '缺海报', value: fmtNum(s.missingPoster), hint: '部影片' },
      { label: '缺 NFO', value: fmtNum(s.missingNfo), hint: '部影片' },
      { label: '图片缓存', value: fmtBytes(status.cacheBytes), hint: `${status.cacheFiles} 文件 / 上限 ${fmtBytes(status.cacheLimitBytes)}` },
      { label: '内存占用', value: fmtBytes(mem.allocBytes), hint: `堆 ${fmtBytes(mem.heapInuseBytes)} · 软限制 ${fmtBytes(mem.memLimitBytes)}` },
      { label: '协程', value: fmtNum(status.goroutines), hint: `WebSocket ${status.wsConnections}` },
      { label: '兼容缺失', value: fmtNum(status.compatMisses), hint: '条客户端请求记录' },
    ];
    const kv = [
      ['扫描状态', running ? '扫描进行中' : '空闲'],
      ['运行时长', `${fmtNum(Math.floor((status.uptimeSeconds || 0) / 60))} 分钟`],
      ['服务版本', status.version || '-'],
      ['WebSocket 连接', fmtNum(status.wsConnections)],
      ['图片缓存', `${status.cacheFiles} 文件 · ${fmtBytes(status.cacheBytes)}`],
      ['内存分配', fmtBytes(mem.allocBytes)],
      ['堆占用', fmtBytes(mem.heapInuseBytes)],
      ['内存软限制', fmtBytes(mem.memLimitBytes)],
      ['服务时间', fmtTime(status.time)],
      ['服务器 ID', status.serverId || '-'],
    ];

    viewEl().innerHTML = `
      <div class="page">
        <div class="page-head">
          <div>
            <h1 class="page-title">管理控制台</h1>
            <p class="page-sub">服务 ID <span class="mono">${esc(status.serverId)}</span> · 版本 ${esc(status.version)} · 运行 ${Math.floor((status.uptimeSeconds || 0) / 60)} 分钟</p>
          </div>
          <div class="row">
            <button class="btn primary ${running ? 'loading' : ''}" id="scan-btn" type="button" ${running ? 'disabled' : ''}>${running ? '<span class="spinner"></span>扫描中…' : `${icon('refresh', 'sm')}扫描媒体库`}</button>
            <button class="btn" id="refresh-btn" type="button">${icon('activity', 'sm')}刷新</button>
            <button class="btn" id="cache-clear-btn" type="button">${icon('image', 'sm')}清空图片缓存</button>
          </div>
        </div>

        <div class="tabs" role="tablist" aria-label="管理分区">
          <button class="tab ${adminTab === 'overview' ? 'active' : ''}" type="button" role="tab" data-tab="overview">${icon('activity', 'sm')}概览</button>
          <button class="tab ${adminTab === 'libraries' ? 'active' : ''}" type="button" role="tab" data-tab="libraries">${icon('hardDrive', 'sm')}媒体库与扫描</button>
          <button class="tab ${adminTab === 'issues' ? 'active' : ''}" type="button" role="tab" data-tab="issues">${icon('alert', 'sm')}异常与兼容<span class="tab-badge">${anomalies.length + misses.length}</span></button>
          <button class="tab ${adminTab === 'users' ? 'active' : ''}" type="button" role="tab" data-tab="users">${icon('users', 'sm')}账号<span class="tab-badge">${users.length}</span></button>
        </div>

        <div class="tab-panel ${adminTab === 'overview' ? 'active' : ''}" data-tab="overview" role="tabpanel">
          ${running ? `<div class="filter-bar" style="margin-bottom:16px"><span class="spinner"></span><span class="muted">扫描进行中，页面将自动刷新状态</span></div>` : ''}
          <div class="stat-grid">
            ${tiles.map((t) => `
              <div class="stat ${t.accent ? 'accent' : ''} ${t.warn ? 'warn' : ''}">
                <div class="label">${esc(t.label)}</div>
                <div class="value">${esc(t.value)}</div>
                <div class="hint">${esc(t.hint)}</div>
              </div>`).join('')}
          </div>
          <div class="panel">
            <div class="section-head"><h2>${icon('activity', 'sm')} 运行状态</h2><span class="dim" style="font-size:12px">${esc(fmtTime(status.time))}</span></div>
            <div class="kv-grid">
              ${kv.map(([k, v]) => `<div class="kv"><div class="k">${esc(k)}</div><div class="v ${k === '服务器 ID' ? 'mono' : ''}">${esc(v)}</div></div>`).join('')}
            </div>
          </div>
        </div>

        <div class="tab-panel ${adminTab === 'libraries' ? 'active' : ''}" data-tab="libraries" role="tabpanel">
          <div class="admin-section-title">${icon('folder', 'sm')} 媒体库</div>
          <div class="table-wrap">
            <table>
              <thead><tr><th>名称</th><th>路径</th><th>类型</th><th>影片数</th><th>状态</th></tr></thead>
              <tbody>${(status.libraries || []).map((l) => `<tr>
                <td>${esc(l.name)}</td><td class="wrap mono">${esc(l.path)}</td><td>${esc(l.type)}</td><td>${fmtNum(l.movies)}</td>
                <td><span class="status-dot ${l.exists ? 'ok' : 'bad'}"></span>${l.exists ? '在线' : '不可达（已保留索引）'}</td></tr>`).join('') || '<tr><td colspan="5" class="table-empty">未配置媒体库</td></tr>'}</tbody>
            </table>
          </div>
          <div class="admin-section-title">${icon('refresh', 'sm')} 最近扫描</div>
          <div class="table-wrap">
            <table>
              <thead><tr><th>#</th><th>媒体库</th><th>状态</th><th>开始</th><th>结束</th><th>新增</th><th>更新</th><th>移除</th><th>目录（总 / 跳过）</th><th>文件</th><th>异常</th><th>说明</th></tr></thead>
              <tbody>${(status.scanRuns || []).map((r) => `<tr>
                <td>${r.id}</td><td>${esc(r.libraryName)}</td>
                <td><span class="status-dot ${r.status === 'completed' ? 'ok' : (r.status === 'aborted' ? 'warn' : 'bad')}"></span>${esc(r.status)}</td>
                <td>${esc(fmtTime(r.startedAt))}</td><td>${esc(fmtTime(r.finishedAt))}</td>
                <td>${r.moviesAdded}</td><td>${r.moviesUpdated}</td><td>${r.moviesRemoved}</td>
                <td>${r.dirsSeen} / ${r.dirsSkipped}</td><td>${r.filesSeen}</td><td>${r.segmentedAnomalies}</td><td class="wrap">${esc(r.errorText || '—')}</td></tr>`).join('') || '<tr><td colspan="12" class="table-empty">暂无扫描记录</td></tr>'}</tbody>
            </table>
          </div>
        </div>

        <div class="tab-panel ${adminTab === 'issues' ? 'active' : ''}" data-tab="issues" role="tabpanel">
          <div class="admin-section-title">${icon('alert', 'sm')} 分段待核对 <span class="count">${anomalies.length} 项</span></div>
          <div class="table-wrap">
            <table>
              <thead><tr><th>影片</th><th>番号</th><th>版本</th><th>资源</th><th>状态</th><th>原因</th><th>文件数</th></tr></thead>
              <tbody>${anomalies.map((a) => `<tr>
                <td><a href="#/item/${encodeURIComponent(a.movieId)}">${esc(a.title)}</a></td><td class="mono">${esc(a.code)}</td><td>${esc(a.version)}</td>
                <td class="mono">${esc(a.label)}</td><td><span class="badge warn">${esc(a.status)}</span></td><td>${esc(a.reason)}</td><td>${a.files}</td></tr>`).join('') || '<tr><td colspan="7" class="table-empty">没有异常</td></tr>'}</tbody>
            </table>
          </div>
          <div class="admin-section-title">${icon('activity', 'sm')} 兼容性缺失记录 <span class="count">最近 ${misses.length} 条</span></div>
          <div class="table-wrap">
            <table>
              <thead><tr><th>时间</th><th>方法</th><th>路径模板</th><th>状态码</th><th>客户端</th><th>版本</th><th>查询参数</th></tr></thead>
              <tbody>${misses.map((m) => `<tr><td>${esc(fmtTime(m.createdAt))}</td><td>${m.method}</td><td class="wrap mono">${esc(m.pathTemplate)}</td>
                <td><span class="status-dot ${m.status === 501 ? 'warn' : 'bad'}"></span>${m.status}</td><td>${esc(m.client || '-')}</td><td>${esc(m.appVersion || '-')}</td><td class="wrap">${esc(m.queryKeys || '-')}</td></tr>`).join('') || '<tr><td colspan="7" class="table-empty">暂无记录</td></tr>'}</tbody>
            </table>
          </div>
        </div>

        <div class="tab-panel ${adminTab === 'users' ? 'active' : ''}" data-tab="users" role="tabpanel">
          <div class="panel" style="margin-bottom:14px">
            <div class="section-head"><h2>${icon('users', 'sm')} 新增账号</h2></div>
            <div class="inline-form" style="margin-bottom:0">
              <input type="text" id="nu-name" placeholder="用户名" autocomplete="off" style="width:160px">
              <input type="password" id="nu-pass" placeholder="密码" autocomplete="new-password" style="width:160px">
              <label class="muted row" style="gap:6px;font-size:12.5px"><input type="checkbox" id="nu-admin"> 管理员</label>
              <button class="btn primary" id="nu-create" type="button">${icon('plus', 'sm')}新增账号</button>
            </div>
          </div>
          <div class="table-wrap">
            <table>
              <thead><tr><th>ID</th><th>用户名</th><th>管理员</th><th>创建时间</th><th>最近登录</th><th>操作</th></tr></thead>
              <tbody>${users.map((u) => `<tr>
                <td>${u.id}</td><td>${esc(u.name)}</td><td>${u.isAdmin ? '<span class="badge accent">管理员</span>' : '<span class="badge plain">普通</span>'}</td><td>${esc(fmtTime(u.createdAt))}</td><td>${esc(fmtTime(u.lastLoginAt) || '—')}</td>
                <td><button class="btn small usr-pass" type="button" data-id="${u.id}" data-name="${esc(u.name)}">${icon('edit', 'sm')}重置密码</button>
                <button class="btn small danger usr-del" type="button" data-id="${u.id}" data-name="${esc(u.name)}">${icon('trash', 'sm')}删除</button></td></tr>`).join('')}</tbody>
            </table>
          </div>
        </div>
      </div>`;

    qa(viewEl(), '.tab[data-tab]').forEach((tab) => tab.addEventListener('click', () => {
      adminTab = tab.dataset.tab || 'overview';
      qa(viewEl(), '.tab[data-tab]').forEach((t) => t.classList?.toggle('active', t.dataset.tab === adminTab));
      qa(viewEl(), '.tab-panel').forEach((p) => p.classList?.toggle('active', p.dataset.tab === adminTab));
    }));

    const refreshBtn = document.getElementById('refresh-btn');
    if (refreshBtn) refreshBtn.addEventListener('click', () => route());
    const scanBtn = document.getElementById('scan-btn');
    if (scanBtn) scanBtn.addEventListener('click', async () => {
      try {
        await api('/EmbyNext/Admin/Scan', { method: 'POST' });
        toast('已开始扫描');
        setTimeout(() => route(), 600);
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    const clearBtn = document.getElementById('cache-clear-btn');
    if (clearBtn) clearBtn.addEventListener('click', async () => {
      try { await api('/EmbyNext/Admin/Cache/Clear', { method: 'POST' }); toast('图片缓存已清空'); route(); } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    const createUser = document.getElementById('nu-create');
    if (createUser) createUser.addEventListener('click', async () => {
      const nameEl = document.getElementById('nu-name');
      const passEl = document.getElementById('nu-pass');
      const adminEl = document.getElementById('nu-admin');
      const name = nameEl ? nameEl.value.trim() : '';
      const pass = passEl ? passEl.value : '';
      const isAdmin = !!(adminEl && adminEl.checked);
      if (!name || !pass) { toast('请输入用户名和密码', true); return; }
      try {
        await api('/EmbyNext/Admin/Users', { method: 'POST', body: { Name: name, Password: pass, IsAdmin: isAdmin } });
        toast('账号已创建'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    qa(viewEl(), '.usr-pass').forEach((b) => b.addEventListener('click', async () => {
      const pass = await openModal({
        title: '重置密码',
        desc: `为账号「${b.dataset.name}」设置新密码，保存后该账号所有旧会话将被注销。`,
        input: { label: '新密码', type: 'password', placeholder: '输入新密码', requiredMessage: '请输入新密码' },
        confirmText: '重置密码',
      });
      if (!pass) return;
      try {
        await api(`/EmbyNext/Admin/Users/${b.dataset.id}/Password`, { method: 'POST', body: { Password: pass } });
        toast('密码已更新，已撤销其旧会话');
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
    qa(viewEl(), '.usr-del').forEach((b) => b.addEventListener('click', async () => {
      const ok = await openModal({
        title: '删除用户',
        desc: `确定删除用户「${b.dataset.name}」？其收藏与已看记录将一并移除。`,
        confirmText: '删除',
        danger: true,
      });
      if (!ok) return;
      try {
        await api(`/EmbyNext/Admin/Users/${b.dataset.id}`, { method: 'DELETE' });
        toast('用户已删除'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
    if (running) setTimeout(() => { if (location.hash.startsWith('#/admin')) route(); }, 2500);
  }

  /* ---------------- router ---------------- */
  function parseHash() {
    let h = location.hash || '#/';
    if (h === '#' || h === '') h = '#/';
    h = h.slice(1);
    const qi = h.indexOf('?');
    let path = qi >= 0 ? h.slice(0, qi) : h;
    const params = new URLSearchParams(qi >= 0 ? h.slice(qi + 1) : '');
    if (!path.startsWith('/')) path = '/' + path;
    return { path, params };
  }

  async function route() {
    const seq = ++renderSeq;
    gridRequest?.abort();
    gridRequest = null;
    if (gridObserver) { gridObserver.disconnect(); gridObserver = null; }
    closeMobileSidebar();
    closeUserMenu();
    closeDrawer();
    const { path, params } = parseHash();
    if (!state.token) { renderLogin(''); return; }
    renderHeader();
    animateView();
    try {
      if (path === '/' || path === '/index.html') {
        await renderHome(seq);
      } else if (path.startsWith('/library/')) {
        const id = decodeURIComponent(path.slice('/library/'.length));
        const name = params.get('name') || '媒体库';
        await renderGrid(seq, { title: name, sub: '按标题、入库时间、年份与评分排序，支持筛选与批量管理', parentId: id, showControls: true, showFilterChips: true });
      } else if (path === '/search') {
        const q = params.get('q') || '';
        await renderGrid(seq, { title: `搜索：${q}`, sub: '跨全部媒体库搜索标题、番号、演员与标签', search: q, showControls: true, showFilterChips: true });
      } else if (path === '/favorites') {
        await renderGrid(seq, { title: '收藏', sub: '当前账号收藏的影片 · 支持搜索、排序与批量管理', filters: 'IsFavorite', showControls: true });
      } else if (path === '/watched') {
        await renderGrid(seq, { title: '已看', sub: '当前账号标记为已看的影片 · 支持搜索、排序与批量管理', filters: 'IsPlayed', showControls: true });
      } else if (path.startsWith('/item/')) {
        const id = decodeURIComponent(path.slice('/item/'.length));
        await renderDetail(seq, id);
      } else if (path === '/collections') {
        await renderCollections(seq);
      } else if (path.startsWith('/collection/')) {
        const cid = decodeURIComponent(path.slice('/collection/'.length));
        await renderCollectionDetail(seq, cid);
      } else if (path === '/admin') {
        await renderAdmin(seq);
      } else if (path === '/login') {
        renderLogin('');
      } else {
        viewEl().innerHTML = `<div class="page"><div class="empty block"><div class="big">${icon('film', 'lg')}</div><div class="empty-title">页面不存在</div><div class="empty-desc">返回首页继续浏览媒体库。</div><a class="btn primary" href="#/">${icon('home', 'sm')}返回首页</a></div></div>`;
      }
    } catch (err) {
      if (err && err.handled) return;
      if (seq === renderSeq) {
        viewEl().innerHTML = `<div class="page"><div class="empty block"><div class="big">${icon('alert', 'lg')}</div><div class="empty-title">页面加载失败</div><div class="empty-desc">${esc(err.message || '请稍后重试')}</div><button class="btn" type="button" onclick="location.reload()">${icon('refresh', 'sm')}重新加载</button></div></div>`;
      }
    }
  }

  /* ---------------- boot ---------------- */
  async function boot() {
    try {
      state.server = await api('/System/Info/Public', { noAuthRedirect: true });
      document.title = state.server.ServerName || 'EmbyNext';
    } catch (e) { state.server = null; }
    if (state.token) {
      try {
        const me = await api('/Users/Me', { noAuthRedirect: true });
        state.user = me;
        localStorage.setItem('embynext_user', JSON.stringify(me));
        connectWS();
      } catch (e) {
        clearSession();
      }
    }
    window.addEventListener('hashchange', route);
    if (typeof document.addEventListener === 'function') {
      document.addEventListener('click', (e) => {
        const menu = document.getElementById('user-menu');
        if (menu && menu.classList && menu.classList.contains('open') && !(menu.contains && menu.contains(e.target))) menu.classList.remove('open');
      });
      document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
          const modalRoot = document.getElementById('modal-root');
          if (modalRoot && modalRoot.innerHTML && modalRoot.innerHTML.trim()) { closeModal(null); return; }
          const drawerRoot = document.getElementById('drawer-root');
          if (drawerRoot && drawerRoot.innerHTML && drawerRoot.innerHTML.trim()) { closeDrawer(); return; }
          closeUserMenu(); closeMobileSidebar();
        }
        if (e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey) {
          const t = e.target;
          const typing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable);
          const input = document.getElementById('top-search-input');
          if (!typing && input && input.offsetParent !== null) { e.preventDefault(); input.focus(); }
        }
      });
    }
    const scrim = document.getElementById('sidebar-scrim');
    if (scrim) scrim.addEventListener('click', closeMobileSidebar);
    if (!state.token) renderLogin(''); else route();
  }

  boot();
})();
