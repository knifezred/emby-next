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

  /* ---------------- header ---------------- */
  function renderHeader() {
    const top = document.getElementById('topbar');
    if (!state.token) { top.innerHTML = ''; top.style.display = 'none'; return; }
    top.style.display = 'flex';
    const hash = location.hash || '#/';
    const isActive = (p) => hash === p || hash.startsWith(p + '/') || (p !== '#/' && hash.startsWith(p + '?')) ? 'active' : '';
    const adminLink = state.user && state.user.Policy && state.user.Policy.IsAdministrator ? `<a href="#/admin" class="${isActive('#/admin')}">管理</a>` : '';
    top.innerHTML = `
      <a class="brand" href="#/"><span class="logo">E</span>${esc((state.server && state.server.ServerName) || 'EmbyNext')}</a>
      <nav>
        <a href="#/" class="${hash === '#/' ? 'active' : ''}">首页</a>
        <a href="#/favorites" class="${isActive('#/favorites')}">收藏</a>
        <a href="#/watched" class="${isActive('#/watched')}">已看</a>
        <a href="#/collections" class="${isActive('#/collections')}">合集</a>
        ${adminLink}
      </nav>
      <form class="top-search" id="top-search-form">
        <input type="search" id="top-search-input" placeholder="搜索标题 / 番号 / 演员" autocomplete="off">
        <button class="btn" type="submit">搜索</button>
      </form>
      <div class="user-box">
        <span class="user-chip">${esc(state.user ? state.user.Name : '')}</span>
        <button class="btn small" id="logout-btn">退出</button>
      </div>`;
    const form = document.getElementById('top-search-form');
    form.addEventListener('submit', (e) => {
      e.preventDefault();
      const q = document.getElementById('top-search-input').value.trim();
      if (q) location.hash = '#/search?q=' + encodeURIComponent(q);
    });
    document.getElementById('logout-btn').addEventListener('click', async () => {
      try { await api('/Sessions/Logout', { method: 'POST', noAuthRedirect: true }); } catch (e) {}
      clearSession();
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
          <h1>${esc(name)}</h1>
          <p>使用本机账号登录 EmbyNext</p>
          <form id="login-form">
            <div class="field"><label>用户名</label><input type="text" id="login-user" autocomplete="username" required autofocus></div>
            <div class="field"><label>密码</label><input type="password" id="login-pass" autocomplete="current-password" required></div>
            <div class="error-text" id="login-error">${esc(message || '')}</div>
            <button class="btn primary" type="submit" style="width:100%">登录</button>
          </form>
        </div>
      </div>`;
    document.getElementById('login-form').addEventListener('submit', async (e) => {
      e.preventDefault();
      const username = document.getElementById('login-user').value.trim();
      const pw = document.getElementById('login-pass').value;
      const errEl = document.getElementById('login-error');
      errEl.textContent = '';
      try {
        const auth = await api('/Users/AuthenticateByName', {
          method: 'POST', noAuthRedirect: true,
          headers: { 'X-Emby-Authorization': `Emby Client="EmbyNext Web", Device="Browser", DeviceId="${deviceId()}", Version="1.0"` },
          body: { Username: username, Pw: pw },
        });
        saveSession(auth);
        renderHeader();
        if (!location.hash || location.hash === '#/login') location.hash = '#/';
        else route();
      } catch (err) {
        errEl.textContent = err.message || '登录失败';
      }
    });
  }

  /* ---------------- shared movie card ---------------- */
  function movieBadges(ud) {
    const badges = [];
    if (ud.IsFavorite) badges.push('<span class="badge">收藏</span>');
    if (ud.Played) badges.push('<span class="badge ok">已看</span>');
    return badges.join('');
  }

  function movieCard(item, extraHtml) {
    const ud = item.UserData || {};
    const sub = [];
    if (item.ProductionYear) sub.push(`<span>${item.ProductionYear}</span>`);
    if (item.RunTimeTicks) sub.push(`<span>${esc(fmtRuntime(item.RunTimeTicks))}</span>`);
    return `
      <div class="card" data-movie-id="${esc(item.Id)}">
        <a href="#/item/${encodeURIComponent(item.Id)}" style="display:block;color:inherit">
          <div class="poster">
            <div class="placeholder"><span class="ph-icon">🎬</span><span>无海报</span></div>
            <img loading="lazy" src="${imageURL(item.Id, 'Primary', 320)}" alt="" onerror="this.style.display='none'">
            <div class="badges">${movieBadges(ud)}</div>
          </div>
          <div class="card-meta">
            <div class="card-title">${esc(item.Name)}</div>
            <div class="card-sub">${sub.join('')}</div>
          </div>
        </a>
        ${extraHtml || ''}
      </div>`;
  }

  /* ---------------- home ---------------- */
  async function renderHome(seq) {
    const views = await api(`/Users/${uid()}/Views`);
    if (seq !== renderSeq) return;
    const items = views.Items || [];
    const latest = await api(`/Users/${uid()}/Items/Latest?Limit=18`).catch(() => []);
    if (seq !== renderSeq) return;
    let html = `
      <h1 class="page-title">欢迎，${esc(state.user ? state.user.Name : '')}</h1>
      <p class="page-sub">EmbyNext · 独立索引浏览服务</p>
      <div class="view-cards">
        ${items.map((v) => `
          <a class="view-card" href="${v.CollectionType === 'boxsets' ? '#/collections' : `#/library/${encodeURIComponent(v.Id)}?name=${encodeURIComponent(v.Name)}`}">
            <span class="vc-icon">${v.CollectionType === 'boxsets' ? '📚' : '🎞️'}</span>
            <span class="vc-name">${esc(v.Name)}</span>
            <span class="vc-meta">${v.CollectionType === 'boxsets' ? fmtNum(v.ChildCount) + ' 个合集' : fmtNum(v.RecursiveItemCount) + ' 部影片'}</span>
          </a>`).join('')}
      </div>`;
    if (latest && latest.length) {
      html += `<div class="section"><h2>最近入库</h2><div class="grid">${latest.map((it) => movieCard(it)).join('')}</div></div>`;
    }
    viewEl().innerHTML = html;
  }

  /* ---------------- movie grid with infinite scroll ---------------- */
  async function renderGrid(seq, cfg) {
    // cfg: {title, sub, parentId, search, filters, sortBy, order, showControls}
    const ls = {
      parentId: cfg.parentId || '', search: cfg.search || '', filters: cfg.filters || '',
      sortBy: cfg.sortBy || 'SortName', order: cfg.order || 'Ascending',
      start: 0, limit: 60, total: null, loaded: 0, done: false, loading: false,
    };
    viewEl().innerHTML = `
      <h1 class="page-title">${esc(cfg.title)}</h1>
      <p class="page-sub" id="grid-sub">${esc(cfg.sub || '')}</p>
      ${cfg.showControls ? `
      <div class="toolbar">
        <input type="search" id="grid-q" placeholder="在当前列表内搜索" value="${esc(ls.search)}" style="width:240px">
        <select id="grid-sort">
          <option value="SortName">按标题</option>
          <option value="DateCreated">按入库时间</option>
          <option value="ProductionYear">按年份</option>
          <option value="CommunityRating">按评分</option>
          <option value="Runtime">按时长</option>
        </select>
        <select id="grid-order">
          <option value="Ascending">升序</option>
          <option value="Descending">降序</option>
        </select>
        <button class="btn" id="grid-apply">应用</button>
        <span class="spacer"></span>
        <span class="muted" id="grid-status"></span>
      </div>` : `<div class="muted" id="grid-status" style="margin-bottom:12px"></div>`}
      <div class="grid" id="grid"></div>
      <div class="empty" id="grid-empty" style="display:none"><div class="big">🎬</div><div>没有找到影片</div></div>
      <div class="load-more" id="grid-sentinel"></div>`;

    const gridEl = document.getElementById('grid');
    const statusEl = document.getElementById('grid-status');
    const sentinel = document.getElementById('grid-sentinel');
    const emptyEl = document.getElementById('grid-empty');

    function updateStatus() {
      if (ls.total == null) { statusEl.innerHTML = '<span class="spinner"></span>加载中…'; return; }
      if (ls.total === 0) { statusEl.textContent = '共 0 部'; return; }
      if (ls.done) statusEl.textContent = `已全部加载 ${ls.loaded} / ${ls.total} 部`;
      else statusEl.textContent = `已加载 ${ls.loaded} / ${ls.total} 部，继续下滑加载更多`;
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
        ls.total = res.TotalRecordCount;
        const items = res.Items || [];
        if (items.length === 0) ls.done = true;
        gridEl.insertAdjacentHTML('beforeend', items.map((it) => movieCard(it)).join(''));
        ls.loaded += items.length;
        ls.start += items.length;
        if (ls.start >= ls.total || items.length < ls.limit) ls.done = true;
        emptyEl.style.display = ls.total === 0 ? 'block' : 'none';
        updateStatus();
        if (!ls.done) {
          // Trigger next page if the sentinel is already visible.
          const rect = sentinel.getBoundingClientRect();
          if (rect.top < window.innerHeight + 600) setTimeout(loadMore, 30);
        }
      } catch (err) {
        if (seq !== renderSeq || request.signal.aborted) return;
        if (!err.handled) toast(err.message || '加载失败', true);
        statusEl.textContent = '加载失败';
      } finally {
        if (gridRequest === request) {
          gridRequest = null;
          ls.loading = false;
        }
      }
    }

    function reload() {
      gridRequest?.abort();
      ls.start = 0; ls.total = null; ls.loaded = 0; ls.done = false; ls.loading = false;
      gridEl.innerHTML = ''; emptyEl.style.display = 'none';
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

    if (cfg.showControls) {
      document.getElementById('grid-sort').value = ls.sortBy;
      document.getElementById('grid-order').value = ls.order;
      const apply = () => {
        ls.search = document.getElementById('grid-q').value.trim();
        ls.sortBy = document.getElementById('grid-sort').value;
        ls.order = document.getElementById('grid-order').value;
        reload();
      };
      document.getElementById('grid-apply').addEventListener('click', apply);
      document.getElementById('grid-q').addEventListener('keydown', (e) => { if (e.key === 'Enter') apply(); });
    }

    if (gridObserver) gridObserver.disconnect();
    gridObserver = new IntersectionObserver((entries) => {
      for (const en of entries) if (en.isIntersecting) loadMore();
    }, { rootMargin: '600px 0px' });
    gridObserver.observe(sentinel);
    await loadMore();
  }

  /* ---------------- detail ---------------- */
  async function renderDetail(seq, id) {
    viewEl().innerHTML = `<div class="empty"><span class="spinner"></span>加载中…</div>`;
    const [item, res, cols, allCols] = await Promise.all([
      api(`/Users/${uid()}/Items/${encodeURIComponent(id)}`),
      api(`/EmbyNext/Items/${encodeURIComponent(id)}/Resources`).catch(() => null),
      api(`/EmbyNext/Items/${encodeURIComponent(id)}/Collections`).catch(() => ({ CollectionIds: [] })),
      api('/Collections?Limit=200').catch(() => ({ Items: [] })),
    ]);
    if (seq !== renderSeq) return;
    const ud = item.UserData || {};
    const member = new Set((cols && cols.CollectionIds) || []);
    const meta = [];
    if (item.ProductionYear) meta.push(`<span class="meta-pill">${item.ProductionYear}</span>`);
    if (item.PremiereDate) meta.push(`<span class="meta-pill">${esc(String(item.PremiereDate).slice(0, 10))}</span>`);
    if (item.RunTimeTicks) meta.push(`<span class="meta-pill">${esc(fmtRuntime(item.RunTimeTicks))}</span>`);
    if (item.CommunityRating) meta.push(`<span class="meta-pill">★ ${Number(item.CommunityRating).toFixed(1)}</span>`);
    if (item.OfficialRating) meta.push(`<span class="meta-pill">${esc(item.OfficialRating)}</span>`);
    if (res && res.code) meta.push(`<span class="meta-pill mono">${esc(res.code)}</span>`);

    let versionsHtml = '';
    if (res && res.versions && res.versions.length) {
      versionsHtml = res.versions.map((v) => `
        <div class="version-block">
          <div class="version-name">${esc(v.name)} <span class="muted" style="font-weight:400;font-size:13px">${v.resources.length} 份资源</span></div>
          ${v.resources.map((r) => `
            <div class="resource-card">
              <div class="resource-head">
                <span class="resource-label">${esc(r.label)}</span>
                ${r.segmented ? `<span class="badge">CD 分段 ${r.files.length} 段</span>` : `<span class="badge">完整</span>`}
                ${r.status !== 'ok' ? `<span class="badge warn">待核对</span>` : ''}
              </div>
              ${r.anomalyReason ? `<div class="anomaly">⚠ ${esc(r.anomalyReason)}</div>` : ''}
              ${r.files.map((f) => `
                <div class="file-row">
                  ${f.segment ? `<span class="seg-tag">CD${f.segment}</span>` : ''}
                  <span class="file-name">${esc(f.fileName)}</span>
                  <span>${esc(f.relativePath)}</span>
                </div>`).join('')}
            </div>`).join('')}
        </div>`).join('');
    } else {
      versionsHtml = '<div class="muted">无版本 / 资源信息</div>';
    }

    const backdrops = (res && res.images && res.images.backdrops) || 0;
    let backdropHtml = '';
    if (backdrops > 0) {
      let imgs = '';
      const bd = (i, w) => `/Items/${encodeURIComponent(item.Id)}/Images/Backdrop/${i}?maxWidth=${w}&api_key=${encodeURIComponent(state.token)}`;
      for (let i = 0; i < Math.min(backdrops, 8); i++) {
        imgs += `<a href="${bd(i, 1280)}" target="_blank" style="display:block"><img src="${bd(i, 300)}" style="width:180px;height:101px;object-fit:cover;border-radius:8px;border:1px solid var(--border)" alt="剧照 ${i + 1}"></a>`;
      }
      backdropHtml = `<div class="section"><h2>剧照 <span class="count">${backdrops} 张</span></h2><div class="chips">${imgs}</div></div>`;
    }

    const people = (item.People || []).map((p) => `<span class="chip actor"><span>${esc(p.Name)}</span>${p.Role ? `<span class="role">${esc(p.Role)}${p.Type && p.Type !== 'Actor' ? ' · ' + esc(p.Type) : ''}</span>` : (p.Type && p.Type !== 'Actor' ? `<span class="role">${esc(p.Type)}</span>` : '')}</span>`).join('');
    const genres = (item.Genres || []).map((g) => `<span class="chip">${esc(g)}</span>`).join('');
    const tags = (item.Tags || []).map((t) => `<span class="chip">${esc(t)}</span>`).join('');
    const collections = (allCols && allCols.Items) || [];
    const collectionsHtml = collections.length ? collections.map((c) => `
      <label class="collection-check"><input type="checkbox" class="col-cb" data-cid="${esc(c.Id)}" ${member.has(c.Id) ? 'checked' : ''}> ${esc(c.Name)} <span class="muted">(${c.ChildCount || 0})</span></label>`).join('') : '<div class="muted">还没有合集</div>';

    viewEl().innerHTML = `
      <a class="btn small" href="#/" style="margin-bottom:14px;display:inline-block">← 返回</a>
      <div class="detail-top">
        <div class="detail-poster">
          <div class="placeholder" style="position:relative">🎬 无海报</div>
          <img src="${imageURL(item.Id, 'Primary', 480)}" alt="" onerror="this.style.display='none'">
        </div>
        <div>
          <h1 class="detail-title">${esc(item.Name)}</h1>
          ${item.OriginalTitle ? `<div class="detail-alt">${esc(item.OriginalTitle)}</div>` : ''}
          <div class="meta-row">${meta.join('')}</div>
          <div class="detail-actions">
            <button class="btn fav ${ud.IsFavorite ? 'active' : ''}" id="btn-fav">${ud.IsFavorite ? '★ 已收藏' : '☆ 收藏'}</button>
            <button class="btn ${ud.Played ? 'active' : ''}" id="btn-played">${ud.Played ? '✓ 已看' : '标记已看'}</button>
          </div>
          ${item.Overview ? `<p class="detail-overview">${esc(item.Overview)}</p>` : '<p class="detail-overview muted">暂无简介</p>'}
          ${genres ? `<div class="chips">${genres}${tags}</div>` : (tags ? `<div class="chips">${tags}</div>` : '')}
        </div>
      </div>
      ${people ? `<div class="section"><h2>演员与制作</h2><div class="chips">${people}</div></div>` : ''}
      <div class="section">
        <h2>版本与资源 <span class="count">${res && res.versions ? res.versions.length : 0} 个版本</span></h2>
        <div class="panel">${versionsHtml}</div>
      </div>
      ${backdropHtml}
      <div class="section">
        <h2>所属合集</h2>
        <div class="panel">
          <div id="collections-box">${collectionsHtml}</div>
          <div class="collection-create">
            <input type="text" id="new-collection-name" placeholder="新建合集名称" style="width:200px">
            <button class="btn" id="new-collection-btn">新建并加入</button>
          </div>
        </div>
      </div>`;

    const btnFav = document.getElementById('btn-fav');
    const btnPlayed = document.getElementById('btn-played');
    function updateState(data) {
      ud.IsFavorite = data.IsFavorite;
      ud.Played = data.Played;
      btnFav.classList.toggle('active', ud.IsFavorite);
      btnFav.textContent = ud.IsFavorite ? '★ 已收藏' : '☆ 收藏';
      btnPlayed.classList.toggle('active', ud.Played);
      btnPlayed.textContent = ud.Played ? '✓ 已看' : '标记已看';
    }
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
    btnPlayed.addEventListener('click', async () => {
      try {
        const method = ud.Played ? 'DELETE' : 'POST';
        const data = await api(`/Users/${uid()}/PlayedItems/${item.Id}`, { method });
        updateState(data);
        toast(ud.Played ? '已标记为已看' : '已取消已看');
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    viewEl().querySelectorAll('.col-cb').forEach((cb) => {
      cb.addEventListener('change', async () => {
        const cid = cb.dataset.cid;
        try {
          if (cb.checked) await api(`/Collections/${cid}/Items?Ids=${item.Id}`, { method: 'POST' });
          else await api(`/Collections/${cid}/Items?Ids=${item.Id}`, { method: 'DELETE' });
          toast(cb.checked ? '已加入合集' : '已移出合集');
        } catch (e) { cb.checked = !cb.checked; if (!e.handled) toast(e.message, true); }
      });
    });
    document.getElementById('new-collection-btn').addEventListener('click', async () => {
      const name = document.getElementById('new-collection-name').value.trim();
      if (!name) { toast('请输入合集名称', true); return; }
      try {
        const box = await api('/Collections?Name=' + encodeURIComponent(name), { method: 'POST' });
        await api(`/Collections/${box.Id}/Items?Ids=${item.Id}`, { method: 'POST' });
        toast('已创建合集并加入');
        route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
  }

  /* ---------------- collections ---------------- */
  async function renderCollections(seq) {
    const data = await api('/Collections?Limit=200');
    if (seq !== renderSeq) return;
    const items = data.Items || [];
    viewEl().innerHTML = `
      <h1 class="page-title">合集</h1>
      <p class="page-sub">共 ${items.length} 个合集，可创建、重命名、删除及管理成员</p>
      <div class="inline-form">
        <input type="text" id="col-new-name" placeholder="新合集名称" style="width:240px">
        <button class="btn primary" id="col-create">创建合集</button>
      </div>
      ${items.length === 0 ? '<div class="empty"><div class="big">📚</div><div>还没有合集</div></div>' : `
      <div class="table-wrap"><table>
        <thead><tr><th>名称</th><th>成员数</th><th>创建时间</th><th>操作</th></tr></thead>
        <tbody>
          ${items.map((c) => `
            <tr>
              <td><a href="#/collection/${encodeURIComponent(c.Id)}">${esc(c.Name)}</a></td>
              <td>${c.ChildCount || 0}</td>
              <td>${esc(fmtTime(c.DateCreated))}</td>
              <td>
                <a class="btn small" href="#/collection/${encodeURIComponent(c.Id)}">打开</a>
                <button class="btn small col-rename" data-id="${esc(c.Id)}" data-name="${esc(c.Name)}">重命名</button>
                <button class="btn small danger col-delete" data-id="${esc(c.Id)}" data-name="${esc(c.Name)}">删除</button>
              </td>
            </tr>`).join('')}
        </tbody>
      </table></div>`}`;
    document.getElementById('col-create').addEventListener('click', async () => {
      const name = document.getElementById('col-new-name').value.trim();
      if (!name) { toast('请输入合集名称', true); return; }
      try {
        await api('/Collections?Name=' + encodeURIComponent(name), { method: 'POST' });
        toast('合集已创建');
        route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    viewEl().querySelectorAll('.col-rename').forEach((b) => b.addEventListener('click', async () => {
      const name = prompt('新的合集名称', b.dataset.name);
      if (!name || !name.trim()) return;
      try {
        await api(`/Collections/${b.dataset.id}?Name=` + encodeURIComponent(name.trim()), { method: 'POST' });
        toast('已重命名'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
    viewEl().querySelectorAll('.col-delete').forEach((b) => b.addEventListener('click', async () => {
      if (!confirm(`确定删除合集「${b.dataset.name}」？合集内的影片不会被删除。`)) return;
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
    viewEl().innerHTML = `
      <a class="btn small" href="#/collections" style="margin-bottom:14px;display:inline-block">← 合集列表</a>
      <h1 class="page-title">${esc(col.Name)}</h1>
      <p class="page-sub">${items.length} 部影片</p>
      <div class="inline-form">
        <input type="search" id="col-add-q" placeholder="搜索影片标题 / 番号以添加" style="width:280px">
        <button class="btn primary" id="col-add-search">搜索添加</button>
        <button class="btn danger" id="col-del-btn">删除该合集</button>
      </div>
      <div id="col-add-results" style="margin-bottom:16px"></div>
      ${items.length === 0 ? '<div class="empty"><div class="big">🎬</div><div>合集里还没有影片</div></div>' : `
      <div class="grid">
        ${items.map((it) => movieCard(it, `<button class="btn small danger col-remove" data-mid="${esc(it.Id)}" style="margin-top:6px;width:100%">移出合集</button>`)).join('')}
      </div>`}`;

    document.getElementById('col-del-btn').addEventListener('click', async () => {
      if (!confirm(`确定删除合集「${col.Name}」？影片本身不会被删除。`)) return;
      try { await api(`/Collections/${cid}`, { method: 'DELETE' }); toast('合集已删除'); location.hash = '#/collections'; } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    viewEl().querySelectorAll('.col-remove').forEach((b) => b.addEventListener('click', async () => {
      try {
        await api(`/Collections/${cid}/Items?Ids=${b.dataset.mid}`, { method: 'DELETE' });
        toast('已移出合集'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
    const searchAdd = async () => {
      const q = document.getElementById('col-add-q').value.trim();
      if (!q) return;
      const results = document.getElementById('col-add-results');
      results.innerHTML = '<span class="spinner"></span>搜索中…';
      try {
        const res = await api(`/Users/${uid()}/Items?SearchTerm=${encodeURIComponent(q)}&Recursive=true&IncludeItemTypes=Movie&Limit=12`);
        const list = res.Items || [];
        if (!list.length) { results.innerHTML = '<div class="muted">没有匹配的影片</div>'; return; }
        results.innerHTML = `<div class="table-wrap"><table><tbody>${list.map((it) => `
          <tr><td>${esc(it.Name)}</td><td>${it.ProductionYear || ''}</td><td><button class="btn small primary col-add-one" data-mid="${esc(it.Id)}">加入合集</button></td></tr>`).join('')}</tbody></table></div>`;
        results.querySelectorAll('.col-add-one').forEach((b) => b.addEventListener('click', async () => {
          try {
            await api(`/Collections/${cid}/Items?Ids=${b.dataset.mid}`, { method: 'POST' });
            toast('已加入合集'); route();
          } catch (e) { if (!e.handled) toast(e.message, true); }
        }));
      } catch (e) { results.innerHTML = `<div class="muted">搜索失败：${esc(e.message)}</div>`; }
    };
    document.getElementById('col-add-search').addEventListener('click', searchAdd);
    document.getElementById('col-add-q').addEventListener('keydown', (e) => { if (e.key === 'Enter') searchAdd(); });
  }

  /* ---------------- admin ---------------- */
  async function renderAdmin(seq) {
    if (!state.user || !state.user.Policy || !state.user.Policy.IsAdministrator) {
      viewEl().innerHTML = `<div class="empty"><div class="big">🔒</div><div>需要管理员权限</div></div>`;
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
    const stats = [
      ['影片', fmtNum(s.movies), '部'],
      ['版本', fmtNum(s.versions), '个'],
      ['资源', fmtNum(s.resources), '份'],
      ['STRM 文件', fmtNum(s.files), '个'],
      ['CD 分段资源', fmtNum(s.segmentedResources), '份'],
      ['分段异常', fmtNum(s.segmentedAnomalies), '项待核对'],
      ['缺海报', fmtNum(s.missingPoster), '部'],
      ['缺 NFO', fmtNum(s.missingNfo), '部'],
      ['图片缓存', fmtBytes(status.cacheBytes), `${status.cacheFiles} 文件 / 上限 ${fmtBytes(status.cacheLimitBytes)}`],
      ['内存占用', fmtBytes(mem.allocBytes), `堆 ${fmtBytes(mem.heapInuseBytes)} · 软限制 ${fmtBytes(mem.memLimitBytes)}`],
      ['协程', fmtNum(status.goroutines), `WebSocket ${status.wsConnections}`],
      ['兼容缺失记录', fmtNum(status.compatMisses), '条'],
    ];
    const running = !!status.scannerRunning;
    viewEl().innerHTML = `
      <h1 class="page-title">管理</h1>
      <p class="page-sub">服务 ID <span class="mono">${esc(status.serverId)}</span> · 版本 ${esc(status.version)} · 运行 ${Math.floor(status.uptimeSeconds / 60)} 分钟 · ${esc(fmtTime(status.time))}</p>
      <div class="admin-actions">
        <button class="btn primary" id="scan-btn" ${running ? 'disabled' : ''}>${running ? '<span class="spinner"></span>扫描中…' : '扫描媒体库'}</button>
        <button class="btn" id="refresh-btn">刷新</button>
        <button class="btn" id="cache-clear-btn">清空图片缓存</button>
        <span class="muted">${running ? '扫描进行中，页面将自动刷新状态' : '当前没有扫描任务'}</span>
      </div>
      <div class="stat-grid">${stats.map(([label, value, hint]) => `<div class="stat"><div class="label">${esc(label)}</div><div class="value">${esc(value)}</div><div class="hint">${esc(hint)}</div></div>`).join('')}</div>

      <div class="section"><h2>媒体库</h2>
        <div class="table-wrap"><table>
          <thead><tr><th>名称</th><th>路径</th><th>类型</th><th>影片数</th><th>状态</th></tr></thead>
          <tbody>${(status.libraries || []).map((l) => `<tr>
            <td>${esc(l.name)}</td><td class="wrap mono">${esc(l.path)}</td><td>${esc(l.type)}</td><td>${fmtNum(l.movies)}</td>
            <td><span class="status-dot ${l.exists ? 'ok' : 'bad'}"></span>${l.exists ? '在线' : '不可达（已保留索引）'}</td></tr>`).join('') || '<tr><td colspan="5" class="muted">未配置媒体库</td></tr>'}</tbody>
        </table></div>
      </div>

      <div class="section"><h2>最近扫描</h2>
        <div class="table-wrap"><table>
          <thead><tr><th>#</th><th>媒体库</th><th>状态</th><th>开始</th><th>耗时/结束</th><th>新增</th><th>更新</th><th>移除</th><th>目录(总/跳过)</th><th>文件</th><th>异常</th><th>说明</th></tr></thead>
          <tbody>${(status.scanRuns || []).map((r) => `<tr>
            <td>${r.id}</td><td>${esc(r.libraryName)}</td>
            <td><span class="status-dot ${r.status === 'completed' ? 'ok' : (r.status === 'aborted' ? 'warn' : 'bad')}"></span>${esc(r.status)}</td>
            <td>${esc(fmtTime(r.startedAt))}</td><td>${esc(fmtTime(r.finishedAt))}</td>
            <td>${r.moviesAdded}</td><td>${r.moviesUpdated}</td><td>${r.moviesRemoved}</td>
            <td>${r.dirsSeen} / ${r.dirsSkipped}</td><td>${r.filesSeen}</td><td>${r.segmentedAnomalies}</td><td class="wrap">${esc(r.errorText)}</td></tr>`).join('') || '<tr><td colspan="12" class="muted">暂无扫描记录</td></tr>'}</tbody>
        </table></div>
      </div>

      <div class="section"><h2>分段待核对 <span class="count">${anomalies.length} 项</span></h2>
        <div class="table-wrap"><table>
          <thead><tr><th>影片</th><th>番号</th><th>版本</th><th>资源</th><th>状态</th><th>原因</th><th>文件数</th></tr></thead>
          <tbody>${anomalies.map((a) => `<tr>
            <td><a href="#/item/${encodeURIComponent(a.movieId)}">${esc(a.title)}</a></td><td class="mono">${esc(a.code)}</td><td>${esc(a.version)}</td>
            <td class="mono">${esc(a.label)}</td><td><span class="badge warn">${esc(a.status)}</span></td><td>${esc(a.reason)}</td><td>${a.files}</td></tr>`).join('') || '<tr><td colspan="7" class="muted">没有异常</td></tr>'}</tbody>
        </table></div>
      </div>

      <div class="section"><h2>账号</h2>
        <div class="inline-form">
          <input type="text" id="nu-name" placeholder="用户名" style="width:140px">
          <input type="password" id="nu-pass" placeholder="密码" style="width:140px">
          <label class="muted"><input type="checkbox" id="nu-admin"> 管理员</label>
          <button class="btn primary" id="nu-create">新增账号</button>
        </div>
        <div class="table-wrap"><table>
          <thead><tr><th>ID</th><th>用户名</th><th>管理员</th><th>创建时间</th><th>最近登录</th><th>操作</th></tr></thead>
          <tbody>${users.map((u) => `<tr>
            <td>${u.id}</td><td>${esc(u.name)}</td><td>${u.isAdmin ? '是' : '否'}</td><td>${esc(fmtTime(u.createdAt))}</td><td>${esc(fmtTime(u.lastLoginAt))}</td>
            <td><button class="btn small usr-pass" data-id="${u.id}" data-name="${esc(u.name)}">重置密码</button>
            <button class="btn small danger usr-del" data-id="${u.id}" data-name="${esc(u.name)}">删除</button></td></tr>`).join('')}</tbody>
        </table></div>
      </div>

      <div class="section"><h2>兼容性缺失记录 <span class="count">最近 ${misses.length} 条</span></h2>
        <div class="table-wrap"><table>
          <thead><tr><th>时间</th><th>方法</th><th>路径模板</th><th>状态码</th><th>客户端</th><th>版本</th><th>查询参数</th></tr></thead>
          <tbody>${misses.map((m) => `<tr><td>${esc(fmtTime(m.createdAt))}</td><td>${esc(m.method)}</td><td class="wrap mono">${esc(m.pathTemplate)}</td>
            <td><span class="status-dot ${m.status === 501 ? 'warn' : 'bad'}"></span>${m.status}</td><td>${esc(m.client || '-')}</td><td>${esc(m.appVersion || '-')}</td><td class="wrap">${esc(m.queryKeys || '-')}</td></tr>`).join('') || '<tr><td colspan="7" class="muted">暂无记录</td></tr>'}</tbody>
        </table></div>
      </div>`;

    document.getElementById('refresh-btn').addEventListener('click', () => route());
    document.getElementById('scan-btn').addEventListener('click', async () => {
      try {
        await api('/EmbyNext/Admin/Scan', { method: 'POST' });
        toast('已开始扫描');
        setTimeout(() => route(), 600);
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    document.getElementById('cache-clear-btn').addEventListener('click', async () => {
      try { await api('/EmbyNext/Admin/Cache/Clear', { method: 'POST' }); toast('图片缓存已清空'); route(); } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    document.getElementById('nu-create').addEventListener('click', async () => {
      const name = document.getElementById('nu-name').value.trim();
      const pass = document.getElementById('nu-pass').value;
      const isAdmin = document.getElementById('nu-admin').checked;
      if (!name || !pass) { toast('请输入用户名和密码', true); return; }
      try {
        await api('/EmbyNext/Admin/Users', { method: 'POST', body: { Name: name, Password: pass, IsAdmin: isAdmin } });
        toast('账号已创建'); route();
      } catch (e) { if (!e.handled) toast(e.message, true); }
    });
    viewEl().querySelectorAll('.usr-pass').forEach((b) => b.addEventListener('click', async () => {
      const pass = prompt(`为 ${b.dataset.name} 设置新密码`);
      if (!pass) return;
      try { await api(`/EmbyNext/Admin/Users/${b.dataset.id}/Password`, { method: 'POST', body: { Password: pass } }); toast('密码已更新，已撤销其旧会话'); } catch (e) { if (!e.handled) toast(e.message, true); }
    }));
    viewEl().querySelectorAll('.usr-del').forEach((b) => b.addEventListener('click', async () => {
      if (!confirm(`确定删除用户「${b.dataset.name}」？`)) return;
      try { await api(`/EmbyNext/Admin/Users/${b.dataset.id}`, { method: 'DELETE' }); toast('用户已删除'); route(); } catch (e) { if (!e.handled) toast(e.message, true); }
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
    const { path, params } = parseHash();
    if (!state.token) { renderLogin(''); return; }
    renderHeader();
    try {
      if (path === '/' || path === '/index.html') {
        await renderHome(seq);
      } else if (path.startsWith('/library/')) {
        const id = decodeURIComponent(path.slice('/library/'.length));
        const name = params.get('name') || '媒体库';
        await renderGrid(seq, { title: name, sub: '按标题、入库时间或年份排序与筛选', parentId: id, showControls: true });
      } else if (path === '/search') {
        const q = params.get('q') || '';
        await renderGrid(seq, { title: `搜索：${q}`, sub: '跨全部媒体库搜索标题、番号、演员与标签', search: q, showControls: true });
      } else if (path === '/favorites') {
        await renderGrid(seq, { title: '收藏', sub: '当前账号收藏的影片', filters: 'IsFavorite', showControls: false });
      } else if (path === '/watched') {
        await renderGrid(seq, { title: '已看', sub: '当前账号标记为已看的影片', filters: 'IsPlayed', showControls: false });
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
        viewEl().innerHTML = `<div class="empty"><div class="big">🧭</div><div>页面不存在</div></div>`;
      }
    } catch (err) {
      if (err && err.handled) return;
      if (seq === renderSeq) {
        viewEl().innerHTML = `<div class="empty"><div class="big">⚠️</div><div>${esc(err.message || '加载失败')}</div></div>`;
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
    if (!state.token) renderLogin(''); else route();
  }

  boot();
})();
