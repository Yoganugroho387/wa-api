/* WA API Dashboard - dibuat oleh Yoganugroho387 */
(function () {
  'use strict';

  var ACCOUNT_KEY = 'wa-api-dash-account';

  try { localStorage.removeItem('wa-api-dash-token'); } catch (e) {}

  function storageGet(key) {
    try { return localStorage.getItem(key) || ''; } catch (e) { return ''; }
  }
  function storageSet(key, value) {
    try { if (value === null || value === undefined || value === '') localStorage.removeItem(key); else localStorage.setItem(key, value); } catch (e) {}
  }
  function $(sel, root) { return (root || document).querySelector(sel); }
  function $$(sel, root) { return Array.prototype.slice.call((root || document).querySelectorAll(sel)); }

  function esc(value) {
    if (value === null || value === undefined) return '';
    return String(value).replace(/[&<>"']/g, function (ch) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch];
    });
  }

  function pretty(value) {
    try { return JSON.stringify(value, null, 2); } catch (e) { return String(value); }
  }

  function fmtTime(value) {
    if (!value) return '-';
    var d = new Date(value);
    if (isNaN(d.getTime())) return String(value);
    return d.toLocaleString('id-ID', { day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit' });
  }

  function fmtUptime(sec) {
    sec = Math.max(0, Number(sec) || 0);
    var d = Math.floor(sec / 86400), h = Math.floor((sec % 86400) / 3600), m = Math.floor((sec % 3600) / 60), s = Math.floor(sec % 60);
    if (d > 0) return d + 'h ' + h + 'j ' + m + 'm';
    if (h > 0) return h + 'j ' + m + 'm ' + s + 'd';
    if (m > 0) return m + 'm ' + s + 'd';
    return s + 'd';
  }

  function stateLabel(state) {
    switch (state) {
      case 'connected': return 'Terhubung';
      case 'connecting': return 'Menghubungkan…';
      case 'qr': return 'Menunggu scan QR';
      case 'pair': return 'Menunggu kode pairing';
      case 'disconnected': return 'Terputus';
      case 'logged_out': return 'Keluar (logout)';
      case 'error': return 'Gagal';
      default: return state ? String(state) : '-';
    }
  }

  function fmtBytes(n) {
    n = Number(n) || 0;
    if (n >= 1048576) return (n / 1048576).toFixed(1) + ' MB';
    if (n >= 1024) return (n / 1024).toFixed(1) + ' KB';
    return n + ' B';
  }

  function asArray(data, keys) {
    if (Array.isArray(data)) return data;
    if (data && typeof data === 'object') {
      for (var i = 0; i < keys.length; i++) {
        if (Array.isArray(data[keys[i]])) return data[keys[i]];
      }
    }
    return [];
  }

  var ICONS = {
    arrow: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 17 17 7"/><path d="M8 7h9v9"/></svg>',
    users: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="9" cy="8" r="3.2"/><path d="M2.8 20a6.2 6.2 0 0 1 12.4 0"/><path d="M16 5.2a3 3 0 0 1 0 5.6"/><path d="M17.6 14.4A6 6 0 0 1 21.2 20"/></svg>',
    queue: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v5h5"/><path d="M12 7.5V12l3 2"/></svg>',
    bolt: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 4 14h7l-1 8 9-12h-7Z"/></svg>',
    chat: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11.5a8.4 8.4 0 0 1-12.3 7.4L3 20.5l1.7-5.4A8.4 8.4 0 1 1 21 11.5Z"/><path d="M8.5 9.2c.4 3 2.4 5 5.4 5.4"/></svg>',
    refresh: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/></svg>',
    back: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>',
    search: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.2-3.2"/></svg>',
    pin: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17v5"/><path d="M9 3h6l-1 6 3 3H7l3-3Z"/></svg>',
    send: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21.5 2.5 10.5 13.5"/><path d="M21.5 2.5 14.8 21l-4.3-7.5L3 9.2Z"/></svg>'
  };

  var S = {
    user: '',
    configured: true,
    account: storageGet(ACCOUNT_KEY) || 'default',
    accounts: [],
    page: 'ringkasan',
    status: null,
    timers: [],
    pageTimers: [],
    qrTimer: null,
    qrAutoTries: 0,
    pairTimer: null,
    events: [],
    inbox: { items: [], total: 0, offset: 0, limit: 25 },
    chat: { list: [], filter: 'all', q: '', active: null, messages: [], connected: false, info: null, searchTimer: null },
    msgOffset: 0,
    logOffset: 0,
    toastTimer: null
  };

  var PAGE_META = {
    ringkasan: ['Ringkasan', 'Status koneksi dan aktifitas terbaru'],
    kirim: ['Kirim pesan', 'Kirim teks, media, atau poll lewat API'],
    inbox: ['Inbox', 'Pesan masuk yang tersimpan di database'],
    grup: ['Grup', 'Daftar grup WhatsApp akun aktif'],
    event: ['Event & webhook', 'Event whatsmeow dan pengiriman webhook'],
    riwayat: ['Antrean & riwayat', 'Antrean async dan riwayat pesan keluar'],
    akun: ['Akun WhatsApp', 'Kelola akun WhatsApp di server ini'],
    chat: ['Chat', 'Semua percakapan pribadi dan grup WhatsApp'],
    log: ['Audit log', 'Jejak akses API terbaru']
  };

  /* ---------- Toast & modal ---------- */
  function toast(message, type) {
    var el = $('#toast');
    if (!el) return;
    el.textContent = message || '';
    el.className = 'toast' + (type ? ' ' + type : '');
    el.hidden = !message;
    if (S.toastTimer) clearTimeout(S.toastTimer);
    if (message) S.toastTimer = setTimeout(function () { el.hidden = true; }, 3200);
  }

  function openModal(title, html, afterRender) {
    var modal = $('#modal');
    $('#modalTitle').textContent = title || '';
    var body = $('#modalBody');
    body.innerHTML = html || '';
    modal.hidden = false;
    document.body.style.overflow = 'hidden';
    if (typeof afterRender === 'function') afterRender(body);
    var closeBtn = $('#modalClose');
    if (closeBtn) closeBtn.focus();
  }

  function closeModal() {
    var modal = $('#modal');
    if (!modal) return;
    modal.hidden = true;
    $('#modalBody').innerHTML = '';
    document.body.style.overflow = '';
  }

  /* ---------- API ---------- */
  function handleUnauthorized(message) {
    var app = $('#appView');
    if (!app || app.hidden) return;
    stopHeartbeat();
    clearPageTimers();
    closeModal();
    showLogin(message || 'Sesi login berakhir. Silakan masuk kembali.', true);
  }

  function api(method, path, body, opt) {
    opt = opt || {};
    var headers = { 'Accept': 'application/json' };
    var acc = opt.account || S.account;
    if (acc && acc !== 'default') headers['X-Account'] = acc;
    var init = { method: method, headers: headers, credentials: 'same-origin' };
    if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(body);
    }
    return fetch(path, init).then(function (res) {
      return res.text().then(function (text) {
        var parsed = null;
        try { parsed = text ? JSON.parse(text) : null; } catch (e) {}
        var out = {
          http: res.status,
          ok: !!(parsed && parsed.status),
          data: parsed ? parsed.data : null,
          error: (parsed && parsed.error) || ('HTTP ' + res.status),
          raw: parsed
        };
        if (res.status === 401 && !opt.noAuth) handleUnauthorized(out.error);
        return out;
      });
    }).catch(function (err) {
      return { http: 0, ok: false, data: null, error: 'Gagal terhubung ke server: ' + (err && err.message ? err.message : err) };
    });
  }

  function errHtml(message) {
    return '<div class="error-box">' + esc(message || 'Terjadi kesalahan') + '</div>';
  }

  /* ---------- Login ---------- */
  function showLogin(message, isError) {
    $('#appView').hidden = true;
    $('#loginView').hidden = false;
    stopHeartbeat();
    clearPageTimers();
    var msg = $('#loginMsg');
    msg.textContent = message || '';
    msg.className = 'form-msg' + (message && !isError ? ' ok' : '');
    setTimeout(function () {
      var u = $('#userInput');
      if (u && !u.value) u.focus();
    }, 30);
  }

  function checkSession() {
    return api('GET', '/api/dashboard/session', undefined, { noAuth: true });
  }

  function boot() {
    checkSession().then(function (r) {
      if (r.ok && r.data && r.data.authenticated) {
        S.user = r.data.user || '';
        S.configured = r.data.configured !== false;
        enterApp();
        return;
      }
      if (r.ok && r.data && r.data.configured === false) {
        showLogin('Login dashboard belum diatur. Isi DASHBOARD_USERNAME dan DASHBOARD_PASSWORD di environment, lalu restart server.', true);
        return;
      }
      showLogin(r.ok ? '' : r.error, !r.ok);
    });
  }

  function enterApp() {
    $('#loginView').hidden = true;
    $('#appView').hidden = false;
    var name = S.user || 'admin';
    var userEl = $('#userLabel');
    if (userEl) userEl.textContent = name;
    var avatar = $('#userAvatar');
    if (avatar) avatar.textContent = name.charAt(0).toUpperCase();
    var topAvatar = $('#topAvatar');
    if (topAvatar) topAvatar.textContent = name.charAt(0).toUpperCase();
    renderAccountSelect();
    startHeartbeat();
    setPage(S.page || 'ringkasan', true);
  }

  function doLogout(message) {
    var btn = $('#dashLogout');
    if (btn) btn.disabled = true;
    api('POST', '/api/dashboard/logout', undefined, { noAuth: true }).then(function () {
      if (btn) btn.disabled = false;
      var pass = $('#passInput');
      if (pass) pass.value = '';
      showLogin(message || '', false);
    });
  }

  function submitLogin(ev) {
    if (ev) ev.preventDefault();
    var userInput = $('#userInput');
    var passInput = $('#passInput');
    var username = (userInput.value || '').trim();
    var password = passInput.value || '';
    var btn = $('#loginBtn');
    var msg = $('#loginMsg');
    msg.className = 'form-msg';
    if (!username || !password) {
      msg.textContent = 'Username dan password wajib diisi.';
      return;
    }
    msg.textContent = '';
    btn.disabled = true;
    btn.textContent = 'Memeriksa...';
    api('POST', '/api/dashboard/login', { username: username, password: password }, { noAuth: true }).then(function (r) {
      btn.disabled = false;
      btn.textContent = 'Masuk';
      if (r.ok) {
        S.user = (r.data && r.data.user) || username;
        passInput.value = '';
        enterApp();
      } else {
        msg.className = 'form-msg';
        msg.textContent = r.http === 401 ? 'Username atau password salah.' : r.error;
      }
    });
  }

  /* ---------- Header / akun WhatsApp ---------- */
  function accountExists(name) {
    if (name === 'default') return true;
    return S.accounts.some(function (a) { return a && a.name === name; });
  }

  function renderAccountSelect() {
    var sel = $('#accountSelect');
    if (!sel) return;
    var names = ['default'];
    S.accounts.forEach(function (a) { if (a && a.name && names.indexOf(a.name) === -1) names.push(a.name); });
    if (names.indexOf(S.account) === -1) S.account = 'default';
    sel.innerHTML = names.map(function (n) {
      return '<option value="' + esc(n) + '"' + (n === S.account ? ' selected' : '') + '>' + esc(n) + '</option>';
    }).join('');
  }

  function updateConnPill() {
    var pill = $('#connPill');
    if (!pill) return;
    var st = S.status;
    if (!st) { pill.className = 'pill'; pill.textContent = 'memuat...'; return; }
    var loggedIn = !!st.logged_in;
    if (loggedIn && st.connected) {
      pill.className = 'pill ok';
      pill.textContent = 'terhubung';
    } else if (loggedIn) {
      pill.className = 'pill warn';
      pill.textContent = 'belum terhubung';
    } else {
      pill.className = 'pill bad';
      pill.textContent = st.state === 'qr' || st.state === 'pair' ? 'menunggu login' : 'belum login';
    }
    pill.title = st.jid || '';
  }

  function refreshHeader() {
    return Promise.all([api('GET', '/api/status'), api('GET', '/api/accounts')]).then(function (res) {
      var st = res[0], acc = res[1];
      if (st.ok && st.data) S.status = st.data;
      if (acc.ok) {
        var accounts = asArray(acc.data, ['accounts']);
        S.accounts = accounts;
        var names = ['default'];
        accounts.forEach(function (a) { if (a && a.name && names.indexOf(a.name) === -1) names.push(a.name); });
        var sel = $('#accountSelect');
        var current = sel ? $$('option', sel).map(function (o) { return o.value; }) : [];
        var accountGone = !accountExists(S.account);
        if (names.join(',') !== current.join(',') || accountGone) {
          if (accountGone) {
            S.account = 'default';
            storageSet(ACCOUNT_KEY, S.account);
          }
          renderAccountSelect();
          if (accountGone) setPage(S.page, true);
        }
      }
      updateConnPill();
    });
  }

  function startHeartbeat() {
    stopHeartbeat();
    refreshHeader();
    S.timers.push(setInterval(function () {
      if (!document.hidden && !$('#appView').hidden) refreshHeader();
    }, 6000));
  }
  function stopHeartbeat() {
    S.timers.forEach(clearInterval);
    S.timers = [];
  }
  function clearPageTimers() {
    S.pageTimers.forEach(clearInterval);
    S.pageTimers = [];
    if (S.qrTimer) { clearInterval(S.qrTimer); S.qrTimer = null; }
    if (S.pairTimer) { clearInterval(S.pairTimer); S.pairTimer = null; }
  }
  function stopQRPoll() {
    if (S.qrTimer) { clearInterval(S.qrTimer); S.qrTimer = null; }
  }
  function stopPairWatch() {
    if (S.pairTimer) { clearInterval(S.pairTimer); S.pairTimer = null; }
  }

  /* ---------- Navigasi halaman ---------- */
  function setPage(page, force) {
    if (!PAGE_META[page]) page = 'ringkasan';
    if (!force && page === S.page && $('#view').dataset.rendered === page) {
      refreshHeader();
      return;
    }
    clearPageTimers();
    closeModal();
    S.page = page;
    $$('.nav-item[data-page], .bn-item[data-page]').forEach(function (btn) {
      btn.classList.toggle('active', btn.dataset.page === page);
      if (btn.dataset.page === page) btn.setAttribute('aria-current', 'page');
      else btn.removeAttribute('aria-current');
    });
    var meta = PAGE_META[page];
    $('#pageTitle').textContent = meta[0];
    $('#pageSub').textContent = meta[1];
    var view = $('#view');
    view.dataset.rendered = page;
    closeSidebar();
    var renderers = {
      ringkasan: renderRingkasan,
      kirim: renderKirim,
      inbox: renderInbox,
      chat: renderChat,
      grup: renderGrup,
      event: renderEvent,
      riwayat: renderRiwayat,
      akun: renderAkun,
      log: renderLog
    };
    renderers[page]();
    view.focus({ preventScroll: true });
    window.scrollTo(0, 0);
  }

  function openSidebar() {
    $('#sidebar').classList.add('open');
    $('#scrim').hidden = false;
  }
  function closeSidebar() {
    $('#sidebar').classList.remove('open');
    $('#scrim').hidden = true;
  }

  /* =========================================================
     RINGKASAN
     ========================================================= */
  function renderRingkasan() {
    var view = $('#view');
    view.innerHTML =
      '<div class="grid stats" id="dashStats">' +
        '<article class="stat stat-hero"><div class="stat-top"><span class="label">Koneksi</span><span class="stat-ico">' + ICONS.arrow + '</span></div><div class="value">memuat...</div><div class="sub">memeriksa status…</div></article>' +
        '<article class="stat"><div class="stat-top"><span class="label">Akun WhatsApp</span><span class="stat-ico">' + ICONS.users + '</span></div><div class="value muted">...</div><div class="sub">memuat…</div></article>' +
        '<article class="stat"><div class="stat-top"><span class="label">Antrean</span><span class="stat-ico">' + ICONS.queue + '</span></div><div class="value muted">...</div><div class="sub">memuat…</div></article>' +
        '<article class="stat"><div class="stat-top"><span class="label">Webhook</span><span class="stat-ico">' + ICONS.bolt + '</span></div><div class="value muted">...</div><div class="sub">memuat…</div></article>' +
      '</div>' +
      '<div class="grid two" id="dashMain">' +
        '<section class="panel">' +
          '<div class="panel-head"><div><p class="eyebrow">Sesi aktif</p><h2>Status sesi</h2><p class="hint">Akun WhatsApp aktif: <b id="dashAccName">' + esc(S.account) + '</b></p></div><span class="pill" id="dashStatePill">...</span></div>' +
          '<div id="dashStatus" class="loading">Memuat status…</div>' +
          '<div class="row" id="dashActions" style="margin-top:14px"></div>' +
        '</section>' +
        '<section class="panel" id="loginPanel">' +
          '<div class="panel-head"><div><p class="eyebrow">Mulai</p><h2>Hubungkan WhatsApp</h2><p class="hint">Tautkan akun WhatsApp lewat QR atau kode pairing.</p></div></div>' +
          '<div id="loginCta" class="connect-cta">' +
            '<span class="connect-art" aria-hidden="true">' + ICONS.chat + '</span>' +
            '<button type="button" class="btn primary" id="btnConnect">Hubungkan WhatsApp</button>' +
            '<p class="hint">Klik tombol di atas, lalu scan QR dari WhatsApp &gt; Perangkat Tertaut &gt; Tautkan perangkat.</p>' +
          '</div>' +
          '<div id="loginFlow" hidden>' +
            '<div class="row" style="margin-bottom:12px">' +
              '<button type="button" class="btn primary sm" id="btnQR">Minta QR baru</button>' +
              '<button type="button" class="btn ghost sm" id="btnQRStop" hidden>Batalkan</button>' +
            '</div>' +
            '<div class="qr-box" id="qrBox">' +
              '<div class="qr-placeholder" id="qrPlaceholder">QR belum tersedia. Klik "Minta QR baru", lalu scan dari WhatsApp &gt; Perangkat Tertaut &gt; Tautkan perangkat.</div>' +
              '<img id="qrImg" alt="QR login WhatsApp" hidden>' +
            '</div>' +
            '<p class="qr-status" id="qrStatus" role="status" aria-live="polite"></p>' +
            '<details class="fold" id="pairFold">' +
              '<summary>Login dengan kode pairing (tanpa scan)</summary>' +
              '<div class="form-grid" style="margin-top:10px">' +
                '<div class="field span-2"><span>Nomor WhatsApp</span><input type="text" id="pairPhone" placeholder="081234567890" inputmode="tel"><small class="hint">Boleh format lokal <b>0812…</b> atau internasional <b>62812…</b> (kode negara 62).</small></div>' +
                '<div class="field span-2"><span>&nbsp;</span><button type="button" class="btn" id="btnPair">Minta kode pairing</button></div>' +
              '</div>' +
              '<div id="pairResult" style="margin-top:10px"></div>' +
            '</details>' +
          '</div>' +
        '</section>' +
      '</div>';

    $('#btnConnect').addEventListener('click', startLoginFlow);
    $('#btnQR').addEventListener('click', function () { requestQR(true); });
    $('#btnQRStop').addEventListener('click', cancelLoginFlow);
    $('#btnPair').addEventListener('click', requestPair);
    $('#dashActions').addEventListener('click', function (ev) {
      var btn = ev.target.closest('[data-act]');
      if (btn) ringkasanAction(btn.dataset.act, btn);
    });

    loadRingkasan();
    S.pageTimers.push(setInterval(function () { if (!document.hidden) loadRingkasan(); }, 5000));
  }

  function startLoginFlow() {
    var cta = $('#loginCta'), flow = $('#loginFlow');
    if (cta) cta.hidden = true;
    if (flow) flow.hidden = false;
    requestQR(true);
  }

  function setQRStatus(text, tone) {
    var el = $('#qrStatus');
    if (!el) return;
    el.textContent = text || '';
    el.className = 'qr-status' + (tone ? ' ' + tone : '');
  }

  function resetQRVisual(message) {
    var img = $('#qrImg'), ph = $('#qrPlaceholder');
    if (img) { img.hidden = true; img.removeAttribute('src'); }
    if (ph) { ph.hidden = false; ph.textContent = message || 'Menyiapkan QR…'; }
  }

  function cancelLoginFlow() {
    stopQRPoll();
    stopPairWatch();
    var btn = $('#btnQRStop');
    if (btn) btn.hidden = true;
    var pairRes = $('#pairResult');
    if (pairRes) pairRes.innerHTML = '';
    resetQRVisual('Dibatalkan. Klik "Minta QR baru" bila perlu.');
    setQRStatus('');
    // Hanya putuskan websocket pra-login; jangan ganggu sesi yang sudah tertaut.
    if (!(S.status && S.status.logged_in)) {
      api('POST', '/api/disconnect').then(function (r) {
        if (!r.ok) return toast(r.error, 'err');
        loadRingkasan();
        refreshHeader();
      });
    }
  }

  function loadRingkasan() {
    return Promise.all([
      api('GET', '/api/status'),
      api('GET', '/api/accounts'),
      api('GET', '/api/queue'),
      api('GET', '/api/webhook')
    ]).then(function (res) {
      if (!$('#dashStats')) return;
      var stR = res[0], accR = res[1], qR = res[2], hR = res[3];
      var st = stR.ok ? (stR.data || {}) : {};
      if (stR.ok) { S.status = st; updateConnPill(); }

      // "Terhubung" hanya berarti sesi WhatsApp benar-benar siap dipakai
      // (logged_in). Websocket pra-login saat QR/pairing bukan sesi aktif.
      var loggedIn = !!st.logged_in;
      var online = loggedIn && !!st.connected;

      var accs = accR.ok ? asArray(accR.data, ['accounts']) : [];
      if (accR.ok) S.accounts = accs;
      var connectedCount = accs.filter(function (a) { return a && a.logged_in && a.connected; }).length;
      var q = qR.ok ? (qR.data || {}) : null;
      var qs = q ? (q.stats || {}) : {};
      var pending = q ? asArray(q.pending, ['pending']) : [];
      var hook = hR.ok ? (hR.data || {}) : null;

      var connText = online ? 'Terhubung' : (loggedIn ? 'Terputus' : (st.state === 'pair' ? 'Menunggu pairing' : (st.state === 'qr' ? 'Menunggu scan' : 'Belum login')));
      var connFoot = esc(st.account || S.account) + (st.push_name ? ' · ' + esc(st.push_name) : '') + (online && st.platform ? ' · ' + esc(st.platform) : '');
      $('#dashStats').innerHTML =
        '<article class="stat stat-hero">' +
          '<div class="stat-top"><span class="label">Koneksi</span><span class="stat-ico">' + ICONS.arrow + '</span></div>' +
          '<div class="value">' + connText + '</div>' +
          '<div class="sub">' + connFoot + '</div>' +
        '</article>' +
        '<article class="stat">' +
          '<div class="stat-top"><span class="label">Akun WhatsApp</span><span class="stat-ico">' + ICONS.users + '</span></div>' +
          '<div class="value">' + esc(accR.ok ? accs.length : '-') + '</div>' +
          '<div class="sub">' + (accR.ok ? esc(connectedCount) + ' akun terhubung' : 'tidak tersedia') + '</div>' +
        '</article>' +
        '<article class="stat">' +
          '<div class="stat-top"><span class="label">Antrean</span><span class="stat-ico">' + ICONS.queue + '</span></div>' +
          '<div class="value">' + esc(q ? pending.length : '-') + '</div>' +
          '<div class="sub">' + (q ? esc(qs.sent || 0) + ' terkirim · ' + esc(qs.failed || 0) + ' gagal' : 'tidak tersedia') + '</div>' +
        '</article>' +
        '<article class="stat">' +
          '<div class="stat-top"><span class="label">Webhook</span><span class="stat-ico">' + ICONS.bolt + '</span></div>' +
          '<div class="value value-sm">' + (hook ? (hook.enabled ? 'Aktif' : 'Nonaktif') : '-') + '</div>' +
          '<div class="sub' + (hook && !hook.enabled ? ' muted' : '') + '">' + (hook ? esc(hook.sent || 0) + ' terkirim · ' + esc(hook.failed || 0) + ' gagal · ' + esc(hook.queued || 0) + ' antre' : 'tidak tersedia') + '</div>' +
        '</article>';

      var pill = $('#dashStatePill');
      if (pill) {
        if (online) { pill.className = 'pill ok'; pill.textContent = 'terhubung'; }
        else if (loggedIn) { pill.className = 'pill warn'; pill.textContent = stateLabel(st.state).toLowerCase(); }
        else { pill.className = 'pill bad'; pill.textContent = st.state && st.state !== 'disconnected' && st.state !== 'error' ? stateLabel(st.state).toLowerCase() : 'belum login'; }
      }
      var accName = $('#dashAccName');
      if (accName) accName.textContent = st.account || S.account;

      var statusBox = $('#dashStatus');
      if (statusBox) {
        if (stR.ok) {
          var kvItem = function (label, value) {
            return '<div class="kv-item"><dt>' + label + '</dt><dd>' + value + '</dd></div>';
          };
          statusBox.className = '';
          statusBox.innerHTML = '<dl class="kv kv-grid">' +
            kvItem('Akun', esc(st.account || S.account)) +
            kvItem('Status', esc(stateLabel(st.state))) +
            kvItem('Sesi tertaut', st.logged_in ? 'ya' : 'belum') +
            kvItem('Terhubung', online ? 'ya' : 'tidak') +
            kvItem('JID', '<span class="mono break">' + esc(st.jid || '-') + '</span>') +
            kvItem('LID', '<span class="mono break">' + esc(st.lid || '-') + '</span>') +
            kvItem('Nama profil', esc(st.push_name || '-')) +
            kvItem('Platform', esc(st.platform || '-')) +
            kvItem('Proxy', '<span class="mono break">' + esc(st.proxy || 'tanpa proxy') + '</span>') +
            kvItem('Uptime', esc(fmtUptime(st.uptime_secs))) +
            kvItem('Aktivitas terakhir', esc(fmtTime(st.last_event))) +
            kvItem('Kesalahan terakhir', st.last_error ? '<span class="muted">' + esc(st.last_error) + '</span>' : '-') +
            '</dl>';
        } else {
          statusBox.className = '';
          statusBox.innerHTML = errHtml(stR.error);
        }
      }

      var actions = $('#dashActions');
      if (actions) {
        if (!loggedIn) {
          actions.innerHTML = '';
        } else if (online) {
          actions.innerHTML = '<button type="button" class="btn danger" data-act="logout">Logout WhatsApp</button>';
        } else {
          actions.innerHTML = '<button type="button" class="btn primary" data-act="connect">Connect</button>' +
            '<button type="button" class="btn danger" data-act="logout">Logout WhatsApp</button>';
        }
      }

      var loginPanel = $('#loginPanel'), dashMain = $('#dashMain');
      if (loginPanel) loginPanel.hidden = loggedIn;
      if (dashMain) dashMain.className = 'grid two' + (loggedIn ? ' single' : '');
      if (loggedIn) {
        stopQRPoll();
        stopPairWatch();
        var flow = $('#loginFlow'), cta = $('#loginCta'), pairRes = $('#pairResult'), stopBtn = $('#btnQRStop'), qrStatus = $('#qrStatus');
        if (flow) flow.hidden = true;
        if (cta) cta.hidden = false;
        if (pairRes) pairRes.innerHTML = '';
        if (stopBtn) stopBtn.hidden = true;
        if (qrStatus) { qrStatus.textContent = ''; qrStatus.className = 'qr-status'; }
      }
    });
  }

  function requestQR(manual) {
    if (manual) S.qrAutoTries = 0;
    stopPairWatch();
    var pairRes = $('#pairResult');
    if (pairRes) pairRes.innerHTML = '';
    setQRStatus('Menyiapkan QR…');
    resetQRVisual('Menyiapkan QR…');
    api('POST', '/api/login/qr').then(function (r) {
      if (!r.ok) {
        resetQRVisual('QR gagal dibuat.');
        setQRStatus('Gagal membuat QR: ' + r.error, 'err');
        return toast(r.error, 'err');
      }
      toast('QR diminta, menunggu QR dari WhatsApp…', 'ok');
      var stopBtn = $('#btnQRStop');
      if (stopBtn) stopBtn.hidden = false;
      startQRPoll();
      loadRingkasan();
      refreshHeader();
    });
  }

  function startQRPoll() {
    stopQRPoll();
    pollQR();
    S.qrTimer = setInterval(function () { if (!document.hidden) pollQR(); }, 2000);
  }

  function pollQR() {
    api('GET', '/api/qr').then(function (r) {
      var img = $('#qrImg'), ph = $('#qrPlaceholder'), stopBtn = $('#btnQRStop');
      if (!img || !ph) return;
      if (!r.ok) return;
      var d = r.data || {};
      if (d.event === 'code' && d.qr_image) {
        S.qrAutoTries = 0;
        img.src = d.qr_image;
        img.hidden = false;
        ph.hidden = true;
        if (stopBtn) stopBtn.hidden = false;
        setQRStatus('QR siap. Scan dari WhatsApp > Perangkat Tertaut > Tautkan perangkat.');
        return;
      }
      if (d.event === 'code') {
        img.hidden = true;
        ph.hidden = false;
        ph.textContent = 'QR tersedia, tetapi gambar tidak dapat ditampilkan. Minta QR baru.';
        return;
      }
      if (d.event === 'waiting') {
        img.hidden = true;
        ph.hidden = false;
        ph.textContent = 'Menyiapkan QR…';
        setQRStatus('Menunggu QR dari WhatsApp…');
        return;
      }
      if (d.event === 'success') {
        stopQRPoll();
        img.hidden = true;
        ph.hidden = false;
        ph.textContent = 'Perangkat berhasil ditautkan. Memuat ulang status…';
        setQRStatus('Perangkat berhasil ditautkan.', 'ok');
        if (stopBtn) stopBtn.hidden = true;
        loadRingkasan();
        refreshHeader();
        return;
      }
      // timeout / stopped / error: jangan tampilkan gambar QR lama (stale).
      stopQRPoll();
      resetQRVisual(d.event === 'timeout' ? 'QR kedaluwarsa. Menyiapkan QR baru…' : 'QR tidak aktif.');
      if (d.event === 'timeout') {
        if (S.qrAutoTries < 3) {
          S.qrAutoTries++;
          setQRStatus('QR kedaluwarsa. Menyegarkan QR otomatis…', 'warn');
          setTimeout(function () {
            var flow = $('#loginFlow');
            if (flow && !flow.hidden) requestQR(false);
          }, 1500);
        } else {
          setQRStatus('QR terus kedaluwarsa. Klik "Minta QR baru" untuk mencoba lagi.', 'err');
        }
        return;
      }
      if (d.event === 'stopped') {
        setQRStatus(d.error || 'QR dihentikan.', 'warn');
        return;
      }
      setQRStatus(d.error || (d.event === 'error' ? 'QR gagal dibuat.' : 'QR belum tersedia.'), d.event === 'error' ? 'err' : 'warn');
    });
  }

  function requestPair() {
    var input = $('#pairPhone');
    var phone = (input.value || '').trim();
    if (!phone) return toast('Isi nomor WhatsApp terlebih dahulu', 'err');
    var btn = $('#btnPair');
    var box = $('#pairResult');
    btn.disabled = true;
    if (box) box.innerHTML = '<p class="hint">Meminta kode pairing…</p>';
    api('POST', '/api/login/pair', { phone: phone }).then(function (r) {
      btn.disabled = false;
      if (!box) return;
      if (!r.ok) {
        box.innerHTML = errHtml(r.error) +
          '<p class="hint" style="margin-top:8px">Periksa nomor lalu coba lagi. Contoh: 081234567890 atau 6281234567890.</p>';
        return toast(r.error, 'err');
      }
      // Mode pairing aktif: QR tidak dipakai, hentikan polling QR.
      stopQRPoll();
      resetQRVisual('Mode kode pairing aktif. Kode dapat dimasukkan di WhatsApp tanpa scan QR.');
      setQRStatus('Menunggu kode pairing dimasukkan di WhatsApp…');
      box.innerHTML =
        '<p class="hint">Buka WhatsApp &gt; Perangkat Tertaut &gt; Tautkan dengan nomor telepon, lalu masukkan kode ini:</p>' +
        '<div class="pair-code">' + esc((r.data && r.data.pair_code) || '-') + '</div>' +
        '<p class="hint" id="pairStatus" role="status">Menunggu konfirmasi di ponsel… (kode berlaku ±160 detik)</p>';
      toast('Kode pairing dibuat', 'ok');
      startPairWatch();
      loadRingkasan();
      refreshHeader();
    });
  }

  function startPairWatch() {
    stopPairWatch();
    var started = Date.now();
    S.pairTimer = setInterval(function () {
      if (document.hidden || Date.now() - started > 180000) {
        stopPairWatch();
        var ps = $('#pairStatus');
        if (ps && !(S.status && S.status.logged_in)) {
          ps.textContent = 'Waktu kode pairing hampir habis. Minta kode baru bila belum berhasil.';
        }
        return;
      }
      api('GET', '/api/status').then(function (r) {
        if (!r.ok || !r.data) return;
        if (r.data.logged_in) {
          stopPairWatch();
          var ps = $('#pairStatus');
          if (ps) ps.textContent = 'Perangkat berhasil ditautkan.';
          setQRStatus('Perangkat berhasil ditautkan.', 'ok');
          loadRingkasan();
          refreshHeader();
        } else if (r.data.state === 'error') {
          stopPairWatch();
          var ps2 = $('#pairStatus');
          if (ps2) ps2.textContent = r.data.last_error || 'Pairing gagal. Minta kode baru.';
          setQRStatus(r.data.last_error || 'Pairing gagal.', 'err');
        }
      });
    }, 2500);
  }

  function ringkasanAction(act, btn) {
    var map = {
      connect: { method: 'POST', path: '/api/connect', ok: 'Perintah connect dikirim', confirm: '' },
      disconnect: { method: 'POST', path: '/api/disconnect', ok: 'Koneksi diputus', confirm: 'Putuskan koneksi WhatsApp akun ini?' },
      reset: { method: 'POST', path: '/api/connection/reset', ok: 'Koneksi direset', confirm: '' },
      logout: { method: 'POST', path: '/api/logout', ok: 'Berhasil logout dari WhatsApp', confirm: 'Logout WhatsApp akun ini? Perangkat tertaut akan dilepas.' }
    };
    var item = map[act];
    if (!item) return;
    if (item.confirm && !window.confirm(item.confirm)) return;
    btn.disabled = true;
    api(item.method, item.path).then(function (r) {
      btn.disabled = false;
      if (!r.ok) return toast(r.error, 'err');
      toast(item.ok, 'ok');
      loadRingkasan();
      refreshHeader();
    });
  }

  /* =========================================================
     KIRIM PESAN
     ========================================================= */
  function renderKirim() {
    var view = $('#view');
    view.innerHTML =
      '<div class="grid two">' +
        '<section class="panel">' +
          '<div class="panel-head"><div><h2>Kirim pesan</h2><p class="hint">Pakai akun aktif di pojok kanan atas.</p></div></div>' +
          '<form id="sendForm" autocomplete="off">' +
            '<div class="form-grid">' +
              '<div class="field span-2"><span>Mode</span>' +
                '<select id="sendMode">' +
                  '<option value="text">Teks</option>' +
                  '<option value="media">Media (URL)</option>' +
                  '<option value="poll">Poll</option>' +
                '</select>' +
              '</div>' +
              '<div class="field span-2"><span>Tujuan (nomor, JID user, atau JID grup)</span><input type="text" id="sendTo" placeholder="6281234567890" required></div>' +
              '<div class="mode-block span-2" data-mode="text">' +
                '<div class="form-grid">' +
                  '<div class="field span-2"><span>Pesan</span><textarea id="sendMessage" placeholder="Halo dari WA API" required></textarea></div>' +
                  '<div class="field"><span>Reply to (opsional)</span><input type="text" id="sendReplyTo" placeholder="3EB0..."></div>' +
                  '<div class="field"><span>Reply text (opsional)</span><input type="text" id="sendReplyText" placeholder="Teks yang dikutip"></div>' +
                  '<div class="field span-2"><label class="check"><input type="checkbox" id="sendAsync"> Kirim lewat antrean async</label></div>' +
                '</div>' +
              '</div>' +
              '<div class="mode-block span-2" data-mode="media" hidden>' +
                '<div class="form-grid">' +
                  '<div class="field"><span>Tipe media</span>' +
                    '<select id="sendMediaType">' +
                      '<option value="image">image</option><option value="video">video</option><option value="audio">audio</option><option value="document">document</option><option value="sticker">sticker</option>' +
                    '</select>' +
                  '</div>' +
                  '<div class="field"><span>Nama file (opsional)</span><input type="text" id="sendFilename" placeholder="laporan.pdf"></div>' +
                  '<div class="field span-2"><span>URL media</span><input type="url" id="sendUrl" placeholder="https://example.com/file.jpg"></div>' +
                  '<div class="field span-2"><span>Caption (opsional)</span><input type="text" id="sendCaption" placeholder="Keterangan"></div>' +
                '</div>' +
              '</div>' +
              '<div class="mode-block span-2" data-mode="poll" hidden>' +
                '<div class="form-grid">' +
                  '<div class="field span-2"><span>Pertanyaan</span><input type="text" id="sendPollName" placeholder="Pilih jadwal?"></div>' +
                  '<div class="field span-2"><span>Opsi (satu per baris, minimal 2)</span><textarea id="sendPollOptions" placeholder="Senin&#10;Selasa&#10;Rabu"></textarea></div>' +
                  '<div class="field"><span>Pilihan maksimal</span><input type="number" id="sendPollCount" min="1" value="1"></div>' +
                '</div>' +
              '</div>' +
            '</div>' +
            '<div class="form-actions"><button type="submit" class="btn primary" id="sendBtn">Kirim</button><button type="button" class="btn ghost" id="sendReset">Reset</button></div>' +
          '</form>' +
        '</section>' +
        '<section class="panel">' +
          '<div class="panel-head"><div><h2>Hasil</h2><p class="hint" id="sendResultHint">Response JSON dari server muncul di sini.</p></div></div>' +
          '<div id="sendResult" class="empty">Belum ada pesan dikirim.</div>' +
        '</section>' +
      '</div>';

    var modeSel = $('#sendMode');
    modeSel.addEventListener('change', syncSendMode);
    syncSendMode();

    $('#sendReset').addEventListener('click', function () {
      $('#sendForm').reset();
      syncSendMode();
      $('#sendResult').className = 'empty';
      $('#sendResult').textContent = 'Belum ada pesan dikirim.';
      $('#sendResultHint').textContent = 'Response JSON dari server muncul di sini.';
    });

    $('#sendForm').addEventListener('submit', function (ev) {
      ev.preventDefault();
      var mode = modeSel.value;
      var to = ($('#sendTo').value || '').trim();
      if (!to) return toast('Tujuan wajib diisi', 'err');
      var method = 'POST', path = '', body = {};
      if (mode === 'text') {
        var message = ($('#sendMessage').value || '').trim();
        if (!message) return toast('Pesan wajib diisi', 'err');
        var async = $('#sendAsync').checked;
        path = async ? '/api/send/async' : '/api/send/text';
        body = { to: to, message: message };
        var rt = ($('#sendReplyTo').value || '').trim();
        if (rt) {
          body.reply_to = rt;
          var rtext = ($('#sendReplyText').value || '').trim();
          if (rtext) body.reply_text = rtext;
        }
      } else if (mode === 'media') {
        var url = ($('#sendUrl').value || '').trim();
        if (!url) return toast('URL media wajib diisi', 'err');
        path = '/api/send/media';
        body = { to: to, type: $('#sendMediaType').value, url: url };
        var caption = ($('#sendCaption').value || '').trim();
        if (caption) body.caption = caption;
        var filename = ($('#sendFilename').value || '').trim();
        if (filename) body.filename = filename;
      } else {
        var name = ($('#sendPollName').value || '').trim();
        var options = ($('#sendPollOptions').value || '').split('\n').map(function (v) { return v.trim(); }).filter(Boolean);
        if (!name) return toast('Pertanyaan poll wajib diisi', 'err');
        if (options.length < 2) return toast('Poll butuh minimal 2 opsi', 'err');
        path = '/api/send/poll';
        body = { to: to, name: name, options: options, selectable_count: Math.max(1, parseInt($('#sendPollCount').value, 10) || 1) };
      }
      var btn = $('#sendBtn');
      btn.disabled = true;
      btn.textContent = 'Mengirim…';
      api(method, path, body).then(function (r) {
        btn.disabled = false;
        btn.textContent = 'Kirim';
        $('#sendResultHint').textContent = method + ' ' + path + (r.ok ? '' : ' · gagal');
        var box = $('#sendResult');
        box.className = '';
        box.innerHTML = '<div class="row between" style="margin-bottom:8px">' +
          (r.ok ? '<span class="pill ok">berhasil</span>' : '<span class="pill bad">gagal · HTTP ' + esc(r.http) + '</span>') +
          '<span class="hint mono">' + esc(method + ' ' + path) + '</span></div>' +
          '<pre class="json">' + esc(pretty(r.raw)) + '</pre>';
        if (r.ok) toast('Request berhasil dikirim', 'ok');
        else toast(r.error, 'err');
      });
    });
  }

  function syncSendMode() {
    var mode = $('#sendMode').value;
    $$('.mode-block').forEach(function (block) {
      var active = block.dataset.mode === mode;
      block.hidden = !active;
      $$('input, textarea, select', block).forEach(function (input) {
        if (active) input.removeAttribute('disabled');
        else input.setAttribute('disabled', 'disabled');
      });
    });
  }

  /* =========================================================
     INBOX
     ========================================================= */
  function renderInbox() {
    var view = $('#view');
    S.inbox = { items: [], total: 0, offset: 0, limit: 25 };
    view.innerHTML =
      '<section class="panel flush">' +
        '<div class="panel-head">' +
          '<div><h2>Pesan masuk</h2><p class="hint" id="inboxTotal">Memuat…</p></div>' +
          '<div class="row">' +
            '<input type="text" id="inboxQ" placeholder="Cari teks / pengirim" aria-label="Cari pesan masuk">' +
            '<select id="inboxType" aria-label="Filter tipe pesan">' +
              '<option value="">Semua tipe</option><option value="text">text</option><option value="image">image</option><option value="video">video</option><option value="audio">audio</option><option value="document">document</option><option value="sticker">sticker</option><option value="poll">poll</option><option value="reaction">reaction</option>' +
            '</select>' +
            '<button type="button" class="btn primary" id="inboxApply">Terapkan</button>' +
            '<button type="button" class="btn ghost" id="inboxReload">Refresh</button>' +
          '</div>' +
        '</div>' +
        '<div class="panel-body">' +
          '<div id="inboxList" class="loading">Memuat inbox…</div>' +
          '<div class="pager" id="inboxPager"></div>' +
        '</div>' +
      '</section>';

    $('#inboxApply').addEventListener('click', function () { loadInbox(true); });
    $('#inboxQ').addEventListener('keydown', function (ev) { if (ev.key === 'Enter') loadInbox(true); });
    $('#inboxType').addEventListener('change', function () { loadInbox(true); });
    $('#inboxReload').addEventListener('click', function () { loadInbox(true); });
    $('#inboxList').addEventListener('click', function (ev) {
      var detailBtn = ev.target.closest('[data-inbox]');
      if (detailBtn) return openInboxDetail(detailBtn.dataset.inbox);
      var delBtn = ev.target.closest('[data-inbox-del]');
      if (delBtn) {
        var seq = delBtn.dataset.inboxDel;
        if (window.confirm('Hapus pesan masuk #' + seq + ' dari inbox?')) {
          api('DELETE', '/api/inbox/' + encodeURIComponent(seq)).then(function (r) {
            if (!r.ok) return toast(r.error, 'err');
            toast('Pesan inbox dihapus', 'ok');
            loadInbox(true);
          });
        }
      }
    });
    $('#inboxPager').addEventListener('click', function (ev) {
      if (ev.target.closest('#inboxMore')) loadInbox(false);
    });
    loadInbox(true);
  }

  function loadInbox(reset) {
    if (reset) S.inbox = { items: [], total: 0, offset: 0, limit: 25 };
    var params = new URLSearchParams();
    params.set('limit', String(S.inbox.limit));
    params.set('offset', String(S.inbox.offset));
    var q = ($('#inboxQ') && $('#inboxQ').value || '').trim();
    var type = $('#inboxType') ? $('#inboxType').value : '';
    if (q) params.set('q', q);
    if (type) params.set('type', type);
    api('GET', '/api/inbox?' + params.toString()).then(function (r) {
      var list = $('#inboxList');
      if (!list) return;
      if (!r.ok) { list.className = ''; list.innerHTML = errHtml(r.error); $('#inboxPager').innerHTML = ''; return; }
      var items = asArray(r.data, ['items']);
      S.inbox.items = S.inbox.items.concat(items);
      S.inbox.total = Number(r.data && r.data.total) || S.inbox.items.length;
      S.inbox.offset = S.inbox.items.length;
      var totalEl = $('#inboxTotal');
      if (totalEl) totalEl.textContent = S.inbox.total + ' pesan tersimpan';
      list.className = 'list';
      if (!S.inbox.items.length) {
        list.innerHTML = '<div class="empty"><strong>Belum ada pesan masuk</strong>Pesan yang diterima akun ini akan muncul di sini.</div>';
      } else {
        list.innerHTML = S.inbox.items.map(inboxItemHtml).join('');
      }
      var pager = $('#inboxPager');
      if (S.inbox.items.length < S.inbox.total) {
        pager.innerHTML = '<span>Menampilkan ' + S.inbox.items.length + ' dari ' + S.inbox.total + '</span><button type="button" class="btn sm" id="inboxMore">Muat lebih</button>';
      } else {
        pager.innerHTML = '<span>' + S.inbox.items.length + ' pesan</span><span></span>';
      }
    });
  }

  function inboxItemHtml(m) {
    m = m || {};
    var who = m.push_name || m.sender || m.chat || 'tanpa nama';
    var text = m.text || m.caption || (m.filename ? '(' + m.filename + ')' : '(tanpa teks)');
    return '<div class="list-item">' +
      '<div class="list-item-head">' +
        '<span class="badge">' + esc(m.message_type || 'pesan') + '</span>' +
        '<span class="list-item-title">' + esc(who) + '</span>' +
        (m.is_group ? '<span class="pill plain info">grup</span>' : '') +
        (m.is_from_me ? '<span class="pill plain">dari saya</span>' : '') +
        '<span class="list-item-meta">' + esc(fmtTime(m.timestamp || m.created_at)) + '</span>' +
      '</div>' +
      '<div class="list-item-text pre-wrap">' + esc(text) + '</div>' +
      '<div class="list-item-meta break">#' + esc(m.seq) + ' · chat ' + esc(m.chat || '-') + (m.mime_type ? ' · ' + esc(m.mime_type) : '') + '</div>' +
      '<div class="list-actions">' +
        '<button type="button" class="btn sm" data-inbox="' + esc(m.seq) + '">Detail</button>' +
        '<button type="button" class="btn sm danger" data-inbox-del="' + esc(m.seq) + '">Hapus</button>' +
      '</div>' +
    '</div>';
  }

  function openInboxDetail(id) {
    openModal('Detail pesan masuk #' + id, '<div class="loading">Memuat detail…</div>', function (body) {
      api('GET', '/api/inbox/' + encodeURIComponent(id)).then(function (r) {
        if (!r.ok) { body.innerHTML = errHtml(r.error); return; }
        var d = r.data || {};
        var protoInfo = d.proto ? d.proto.length + ' karakter base64' : '-';
        body.innerHTML =
          '<dl class="kv">' +
            '<dt>Seq</dt><dd>' + esc(d.seq) + '</dd>' +
            '<dt>Message ID</dt><dd class="mono break">' + esc(d.message_id || '-') + '</dd>' +
            '<dt>Chat</dt><dd class="mono break">' + esc(d.chat || '-') + '</dd>' +
            '<dt>Sender</dt><dd class="mono break">' + esc(d.sender || '-') + '</dd>' +
            '<dt>Push name</dt><dd>' + esc(d.push_name || '-') + '</dd>' +
            '<dt>Waktu</dt><dd>' + esc(fmtTime(d.timestamp || d.created_at)) + '</dd>' +
            '<dt>Tipe</dt><dd>' + esc(d.message_type || '-') + '</dd>' +
            '<dt>Grup / dari saya</dt><dd>' + (d.is_group ? 'grup' : 'pribadi') + ' · ' + (d.is_from_me ? 'ya' : 'tidak') + '</dd>' +
            '<dt>File</dt><dd>' + esc(d.filename || '-') + (d.mime_type ? ' · ' + esc(d.mime_type) : '') + '</dd>' +
            '<dt>Proto</dt><dd>' + esc(protoInfo) + '</dd>' +
          '</dl>' +
          (d.text || d.caption ? '<div><p class="field-label" style="margin-bottom:5px">Isi pesan</p><pre class="json" style="white-space:pre-wrap">' + esc(d.text || d.caption) + '</pre></div>' : '') +
          '<div class="row">' +
            '<button type="button" class="btn primary" id="inboxDownload">Unduh media</button>' +
            '<button type="button" class="btn danger" id="inboxDelete">Hapus pesan</button>' +
          '</div>' +
          '<div id="inboxMediaResult"></div>';

        $('#inboxDownload').addEventListener('click', function () { downloadInboxMedia(d); });
        $('#inboxDelete').addEventListener('click', function () {
          if (!window.confirm('Hapus pesan masuk #' + d.seq + ' dari inbox?')) return;
          api('DELETE', '/api/inbox/' + encodeURIComponent(d.seq)).then(function (res) {
            if (!res.ok) return toast(res.error, 'err');
            toast('Pesan inbox dihapus', 'ok');
            closeModal();
            loadInbox(true);
          });
        });
      });
    });
  }

  function mimeFor(mediaType, existing) {
    if (existing) return existing;
    var map = { image: 'image/jpeg', sticker: 'image/webp', video: 'video/mp4', audio: 'audio/mpeg', document: 'application/octet-stream' };
    return map[mediaType] || 'application/octet-stream';
  }

  function downloadInboxMedia(d) {
    var btn = $('#inboxDownload');
    var box = $('#inboxMediaResult');
    btn.disabled = true;
    btn.textContent = 'Mengunduh…';
    box.innerHTML = '';
    api('POST', '/api/inbox/' + encodeURIComponent(d.seq) + '/download').then(function (r) {
      btn.disabled = false;
      btn.textContent = 'Unduh media';
      if (!r.ok) {
        box.innerHTML = errHtml(r.error);
        return;
      }
      var res = r.data || {};
      if (!res.base64) {
        box.innerHTML = '<div class="error-box">Server tidak mengembalikan data media' + (res.file_path ? ' (file: ' + esc(res.file_path) + ')' : '') + '.</div>';
        return;
      }
      var kind = res.media_type || d.message_type || '';
      var rawType = String(kind).split('/')[0];
      var mime = rawType === 'image' ? mimeFor(kind, d.mime_type) : mimeFor(rawType, d.mime_type);
      if (d.mime_type && (rawType === 'image' || rawType === 'sticker' || rawType === 'video' || rawType === 'audio')) mime = d.mime_type;
      var dataUrl = 'data:' + mime + ';base64,' + res.base64;
      var ext = (d.filename && d.filename.indexOf('.') !== -1) ? d.filename.split('.').pop() : (mime.split('/')[1] || 'bin').split(';')[0];
      var name = 'inbox-' + d.seq + '.' + ext;
      box.innerHTML =
        '<p class="hint">Media siap · ' + esc(kind || 'media') + ' · ' + esc(fmtBytes(res.size || Math.round(res.base64.length * 0.75))) + '</p>' +
        (rawType === 'image' ? '<img alt="Pratinjau media" style="max-width:100%;border-radius:10px;border:1px solid var(--border);margin-top:8px" src="' + esc(dataUrl) + '">' : '') +
        '<div class="row" style="margin-top:10px"><a class="btn sm primary" id="inboxSaveLink" download="' + esc(name) + '" href="' + esc(dataUrl) + '">Unduh file</a></div>';
    });
  }

  /* =========================================================
     GRUP
     ========================================================= */
  function renderGrup() {
    var view = $('#view');
    view.innerHTML =
      '<section class="panel flush">' +
        '<div class="panel-head">' +
          '<div><h2>Grup WhatsApp</h2><p class="hint" id="groupHint">Memuat daftar grup…</p></div>' +
          '<button type="button" class="btn ghost" id="groupReload">Refresh</button>' +
        '</div>' +
        '<div class="panel-body"><div id="groupList" class="loading">Memuat grup…</div></div>' +
      '</section>';

    $('#groupReload').addEventListener('click', loadGroups);
    $('#groupList').addEventListener('click', function (ev) {
      var detailBtn = ev.target.closest('[data-group-info]');
      if (detailBtn) return openGroupDetail(detailBtn.dataset.groupInfo);
      var linkBtn = ev.target.closest('[data-group-link]');
      if (linkBtn) return openGroupLink(linkBtn.dataset.groupLink);
      var copyBtn = ev.target.closest('[data-copy]');
      if (copyBtn) copyToClipboard(copyBtn.dataset.copy, copyBtn);
    });
    loadGroups();
  }

  function loadGroups() {
    api('GET', '/api/groups').then(function (r) {
      var box = $('#groupList');
      if (!box) return;
      if (!r.ok) {
        box.className = '';
        box.innerHTML = errHtml(r.error) + '<p class="hint" style="margin-top:10px">Pastikan akun WhatsApp sudah login dan terhubung.</p>';
        $('#groupHint').textContent = 'Gagal memuat grup';
        return;
      }
      var groups = asArray(r.data, ['groups', 'items']);
      $('#groupHint').textContent = groups.length + ' grup diikuti';
      if (!groups.length) {
        box.className = '';
        box.innerHTML = '<div class="empty"><strong>Belum ada grup</strong>Akun ini belum mengikuti grup WhatsApp apa pun.</div>';
        return;
      }
      box.className = 'list';
      box.innerHTML = groups.map(function (g) {
        g = g || {};
        var jid = g.jid || g.id || '';
        return '<div class="list-item">' +
          '<div class="list-item-head">' +
            '<span class="list-item-title">' + esc(g.name || jid || 'Grup tanpa nama') + '</span>' +
            '<span class="badge">' + esc(g.participant_count !== undefined ? g.participant_count + ' peserta' : 'grup') + '</span>' +
            (g.is_locked ? '<span class="pill plain warn">terkunci</span>' : '') +
            (g.is_announce ? '<span class="pill plain info">hanya admin</span>' : '') +
          '</div>' +
          '<div class="list-item-meta mono break">' + esc(jid) + '</div>' +
          (g.topic ? '<div class="list-item-text" style="margin-top:4px">' + esc(g.topic) + '</div>' : '') +
          '<div class="list-actions">' +
            '<button type="button" class="btn sm" data-group-info="' + esc(jid) + '">Detail</button>' +
            '<button type="button" class="btn sm" data-group-link="' + esc(jid) + '">Link undangan</button>' +
          '</div>' +
        '</div>';
      }).join('');
    });
  }

  function openGroupDetail(jid) {
    openModal('Detail grup', '<div class="loading">Memuat detail grup…</div>', function (body) {
      api('GET', '/api/groups/info?jid=' + encodeURIComponent(jid)).then(function (r) {
        if (!r.ok) { body.innerHTML = errHtml(r.error); return; }
        body.innerHTML = '<p class="hint mono break">' + esc(jid) + '</p><pre class="json">' + esc(pretty(r.raw && r.raw.data !== undefined ? r.raw.data : r.raw)) + '</pre>';
      });
    });
  }

  function openGroupLink(jid) {
    openModal('Link undangan grup', '<div class="loading">Mengambil link undangan…</div>', function (body) {
      api('POST', '/api/groups/invite-link', { jid: jid, reset: false }).then(function (r) {
        if (!r.ok) { body.innerHTML = errHtml(r.error); return; }
        var d = r.data || {};
        var link = d.link || d.invite_link || d.url || '';
        body.innerHTML = (link
          ? '<div class="field"><span>Bagikan link ini</span><input type="text" readonly value="' + esc(link) + '"></div><div class="row"><button type="button" class="btn primary" data-copy="' + esc(link) + '">Salin link</button></div>'
          : '<pre class="json">' + esc(pretty(d)) + '</pre>');
        $$('[data-copy]', body).forEach(function (btn) {
          btn.addEventListener('click', function () { copyToClipboard(btn.dataset.copy, btn); });
        });
      });
    });
  }

  function copyToClipboard(text, btn) {
    var done = function () {
      if (btn) {
        var old = btn.textContent;
        btn.textContent = 'Tersalin';
        setTimeout(function () { btn.textContent = old; }, 1600);
      }
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done, function () { fallbackCopy(text, done); });
    } else {
      fallbackCopy(text, done);
    }
  }
  function fallbackCopy(text, done) {
    var ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.top = '-1000px';
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand('copy'); } catch (e) {}
    document.body.removeChild(ta);
    done();
  }

  /* =========================================================
     CHAT
     ========================================================= */
  function chatInitials(name) {
    var parts = String(name || '?').trim().split(/\s+/).filter(Boolean);
    if (!parts.length) return '?';
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    return (parts[0].charAt(0) + parts[1].charAt(0)).toUpperCase();
  }

  function chatColor(name) {
    var s = String(name || ''), h = 0;
    for (var i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) % 997;
    return 'av-c' + (h % 6);
  }

  function chatAvatar(name, cls) {
    return '<span class="chat-av ' + chatColor(name) + (cls ? ' ' + cls : '') + '" aria-hidden="true">' + esc(chatInitials(name)) + '</span>';
  }

  function jidToPhone(jid) {
    var user = String(jid || '');
    if (user.indexOf('@') >= 0) user = user.slice(0, user.indexOf('@'));
    if (user.indexOf(':') >= 0) user = user.slice(0, user.indexOf(':'));
    return user;
  }

  function normalizeChatPhone(input) {
    var digits = String(input || '').replace(/\D+/g, '');
    if (!digits) return '';
    if (digits.indexOf('00') === 0) digits = digits.replace(/^0+/, '');
    else if (digits.charAt(0) === '0') digits = '62' + digits.replace(/^0+/, '');
    else if (digits.charAt(0) === '8') digits = '62' + digits;
    if (digits.length < 8 || digits.length > 15) return '';
    return digits;
  }

  function fmtChatTime(value) {
    if (!value) return '';
    var d = new Date(value);
    if (isNaN(d.getTime())) return '';
    var now = new Date();
    if (d.toDateString() === now.toDateString()) {
      return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
    }
    var yest = new Date(now.getTime() - 86400000);
    if (d.toDateString() === yest.toDateString()) return 'Kemarin';
    if (d.getFullYear() === now.getFullYear()) return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short' });
    return d.toLocaleDateString('id-ID', { day: '2-digit', month: '2-digit', year: '2-digit' });
  }

  function chatDayLabel(d) {
    var now = new Date();
    if (d.toDateString() === now.toDateString()) return 'Hari ini';
    var yest = new Date(now.getTime() - 86400000);
    if (d.toDateString() === yest.toDateString()) return 'Kemarin';
    return d.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
  }

  function chatTypeLabel(type) {
    switch (type) {
      case 'image': return 'Gambar';
      case 'video': return 'Video';
      case 'audio': return 'Pesan suara';
      case 'document': return 'Dokumen';
      case 'sticker': return 'Stiker';
      case 'location': return 'Lokasi';
      case 'live_location': return 'Lokasi langsung';
      case 'contact': case 'contacts': return 'Kontak';
      case 'poll': return 'Poll';
      case 'reaction': return 'Reaksi';
      case 'product': return 'Produk';
      case 'order': return 'Pesanan';
      default: return type ? String(type) : 'Pesan';
    }
  }

  function chatMessageBody(m) {
    var type = m.type || 'text';
    var text = m.text || '';
    var caption = m.caption || '';
    var textTypes = { text: 1, buttons_response: 1, interactive_response: 1, list_response: 1, template_button_reply: 1 };
    if (textTypes[type]) return esc(text).replace(/\n/g, '<br>');
    var out = '<span class="msg-tag">' + esc(chatTypeLabel(type)) + '</span>';
    if (m.filename) out += ' <span class="msg-file">' + esc(m.filename) + '</span>';
    if (caption) out += '<br>' + esc(caption).replace(/\n/g, '<br>');
    else if (text && text !== '[' + type + ']' && !/^\[[a-z_]+\]$/.test(text)) out += '<br>' + esc(text).replace(/\n/g, '<br>');
    return out;
  }

  function chatBlankHtml() {
    return '<div class="chat-blank">' +
      '<span class="chat-blank-art" aria-hidden="true">' + ICONS.chat + '</span>' +
      '<strong>Pilih chat untuk mulai membaca</strong>' +
      '<p>Semua percakapan pribadi dan grup WhatsApp akun aktif muncul di daftar sebelah kiri.</p>' +
    '</div>';
  }

  function renderChat() {
    S.chat.filter = 'all';
    S.chat.q = '';
    S.chat.active = null;
    S.chat.messages = [];
    S.chat.info = null;
    var view = $('#view');
    view.innerHTML =
      '<section class="chat-shell" id="chatShell">' +
        '<aside class="chat-side">' +
          '<div class="chat-side-head">' +
            '<label class="chat-search">' +
              '<span aria-hidden="true">' + ICONS.search + '</span>' +
              '<input id="chatSearch" type="search" placeholder="Cari nama atau pesan…" aria-label="Cari chat">' +
            '</label>' +
            '<button type="button" class="btn primary sm" id="chatNewBtn">Chat baru</button>' +
          '</div>' +
          '<div class="chat-tabs" id="chatTabs" role="tablist" aria-label="Filter chat">' +
            '<button type="button" data-cfilter="all" class="active">Semua</button>' +
            '<button type="button" data-cfilter="group">Grup</button>' +
            '<button type="button" data-cfilter="dm">Pribadi</button>' +
          '</div>' +
          '<div class="chat-list" id="chatList"><div class="chat-empty">Memuat chat…</div></div>' +
        '</aside>' +
        '<section class="chat-main" id="chatMain">' + chatBlankHtml() + '</section>' +
      '</section>';

    $('#chatSearch').addEventListener('input', function (ev) {
      S.chat.q = ev.target.value || '';
      if (S.chat.searchTimer) clearTimeout(S.chat.searchTimer);
      S.chat.searchTimer = setTimeout(function () { loadChatList(false); }, 250);
    });
    $('#chatTabs').addEventListener('click', function (ev) {
      var btn = ev.target.closest('[data-cfilter]');
      if (!btn) return;
      S.chat.filter = btn.dataset.cfilter;
      $$('#chatTabs [data-cfilter]').forEach(function (b) { b.classList.toggle('active', b === btn); });
      renderChatList();
    });
    $('#chatList').addEventListener('click', function (ev) {
      var item = ev.target.closest('[data-chat-jid]');
      if (item) openChat(item.dataset.chatJid);
    });
    $('#chatNewBtn').addEventListener('click', openNewChatModal);
    loadChatList(false);
    S.pageTimers.push(setInterval(function () {
      if (document.hidden) return;
      loadChatList(true);
      if (S.chat.active && !$('#modal').hidden) return;
      if (S.chat.active) loadChatMessages(false);
    }, 5000));
  }

  function loadChatList(silent) {
    var q = S.chat.q || '';
    var path = '/api/chats?limit=200' + (q ? '&q=' + encodeURIComponent(q) : '');
    return api('GET', path).then(function (r) {
      if (S.page !== 'chat') return;
      if (!r.ok) {
        if (!silent) {
          var box = $('#chatList');
          if (box) box.innerHTML = errHtml(r.error);
        }
        return;
      }
      var d = r.data || {};
      S.chat.list = asArray(d, ['chats']);
      S.chat.connected = !!d.connected;
      if (S.chat.active) {
        for (var i = 0; i < S.chat.list.length; i++) {
          if (S.chat.list[i].jid === S.chat.active.jid) {
            S.chat.active = S.chat.list[i];
            break;
          }
        }
      }
      renderChatList();
    });
  }

  function renderChatList() {
    var box = $('#chatList');
    if (!box) return;
    var list = S.chat.list || [];
    var filter = S.chat.filter;
    var items = list.filter(function (c) {
      if (filter === 'group' && !c.is_group) return false;
      if (filter === 'dm' && c.is_group) return false;
      return true;
    });
    var offline = !S.chat.connected ? '<div class="chat-offline">Akun WhatsApp belum terhubung. Percakapan lama tetap bisa dilihat.</div>' : '';
    if (!items.length) {
      var emptyText = list.length ? 'Tidak ada chat pada filter ini.' : (S.chat.q ? 'Chat tidak ditemukan.' : 'Belum ada chat. Hubungkan WhatsApp atau mulai chat baru.');
      box.innerHTML = offline + '<div class="chat-empty">' + emptyText + '</div>';
      return;
    }
    box.innerHTML = offline + items.map(function (c) {
      var active = S.chat.active && S.chat.active.jid === c.jid;
      var preview = c.last_message || (c.is_group ? 'Grup tanpa pesan' : 'Belum ada pesan');
      if (c.last_message && c.is_group && c.last_sender_name) preview = (c.last_from_me ? 'Anda' : c.last_sender_name) + ': ' + preview;
      else if (c.last_message && c.last_from_me) preview = 'Anda: ' + preview;
      return '<button type="button" class="chat-item' + (active ? ' active' : '') + '" data-chat-jid="' + esc(c.jid) + '">' +
        chatAvatar(c.name || c.jid) +
        '<span class="chat-item-body">' +
          '<span class="chat-item-top"><strong>' + esc(c.name || c.jid) + '</strong><time>' + esc(fmtChatTime(c.last_message_at)) + '</time></span>' +
          '<span class="chat-item-bottom"><span class="chat-preview">' + esc(preview) + '</span>' +
            (c.pinned ? '<span class="chat-pin" title="Disematkan">' + ICONS.pin + '</span>' : '') +
            (c.unread > 0 ? '<span class="chat-unread">' + esc(c.unread > 99 ? '99+' : c.unread) + '</span>' : '') +
          '</span>' +
        '</span>' +
      '</button>';
    }).join('');
  }

  function openChat(jid) {
    if (!jid) return;
    var chat = null;
    for (var i = 0; i < S.chat.list.length; i++) {
      if (S.chat.list[i].jid === jid) { chat = S.chat.list[i]; break; }
    }
    if (!chat) {
      var isGroup = /@g\.us$/.test(jid);
      chat = { jid: jid, name: isGroup ? jidToPhone(jid) : jidToPhone(jid), is_group: isGroup };
    }
    S.chat.active = chat;
    S.chat.messages = [];
    S.chat.info = null;
    var shell = $('#chatShell'), main = $('#chatMain');
    if (shell) shell.classList.add('has-active');
    if (main) main.innerHTML = renderChatConversation();
    bindChatConversation();
    renderChatList();
    loadChatMessages(true);
    loadChatInfo();
    var input = $('#chatInput');
    if (input && window.matchMedia && window.matchMedia('(min-width: 901px)').matches) input.focus();
    if (chat.unread > 0) {
      api('POST', '/api/chats/read', { chat: jid }).then(function (r) {
        if (r.ok) {
          chat.unread = 0;
          renderChatList();
        }
      });
    }
  }

  function renderChatConversation() {
    var c = S.chat.active;
    var name = c.name || c.jid;
    return '<header class="chat-head">' +
      '<button type="button" class="icon-btn only-mobile" id="chatBack" aria-label="Kembali ke daftar chat">' + ICONS.back + '</button>' +
      chatAvatar(name, 'chat-head-av') +
      '<div class="chat-head-info"><strong id="chatTitle">' + esc(name) + '</strong><small id="chatSubtitle">' + esc(c.is_group ? 'Grup WhatsApp' : '+' + jidToPhone(c.jid)) + '</small></div>' +
      '<button type="button" class="btn sm" id="chatInfoBtn">Info</button>' +
      '<button type="button" class="icon-btn" id="chatReload" title="Muat ulang" aria-label="Muat ulang percakapan">' + ICONS.refresh + '</button>' +
    '</header>' +
    '<div class="chat-messages" id="chatMessages"><div class="chat-empty">Memuat pesan…</div></div>' +
    '<form class="chat-composer" id="chatComposer" autocomplete="off">' +
      '<textarea id="chatInput" rows="1" placeholder="Ketik pesan…" aria-label="Tulis pesan"></textarea>' +
      '<button type="submit" class="btn primary chat-send" id="chatSend" aria-label="Kirim pesan">' + ICONS.send + '<span>Kirim</span></button>' +
    '</form>';
  }

  function bindChatConversation() {
    var back = $('#chatBack');
    if (back) back.addEventListener('click', closeChat);
    var infoBtn = $('#chatInfoBtn');
    if (infoBtn) infoBtn.addEventListener('click', showChatInfo);
    var reload = $('#chatReload');
    if (reload) reload.addEventListener('click', function () { loadChatMessages(true); loadChatInfo(); loadChatList(true); });
    var form = $('#chatComposer');
    if (form) form.addEventListener('submit', function (ev) { ev.preventDefault(); sendChatMessage(); });
    var input = $('#chatInput');
    if (input) {
      input.addEventListener('input', function () {
        input.style.height = 'auto';
        input.style.height = Math.min(input.scrollHeight, 128) + 'px';
      });
      input.addEventListener('keydown', function (ev) {
        if (ev.key === 'Enter' && !ev.shiftKey) { ev.preventDefault(); sendChatMessage(); }
      });
    }
  }

  function closeChat() {
    S.chat.active = null;
    S.chat.messages = [];
    S.chat.info = null;
    var shell = $('#chatShell');
    if (shell) shell.classList.remove('has-active');
    var main = $('#chatMain');
    if (main) main.innerHTML = chatBlankHtml();
    renderChatList();
  }

  function loadChatMessages(scrollToBottom) {
    var active = S.chat.active;
    if (!active) return;
    var jid = active.jid;
    api('GET', '/api/chats/messages?limit=100&chat=' + encodeURIComponent(jid)).then(function (r) {
      if (!S.chat.active || S.chat.active.jid !== jid) return;
      var box = $('#chatMessages');
      if (!box) return;
      if (!r.ok) {
        if (!S.chat.messages.length) box.innerHTML = errHtml(r.error);
        return;
      }
      var wasNearBottom = box.scrollHeight - box.scrollTop - box.clientHeight < 90;
      S.chat.messages = asArray(r.data, ['messages']);
      renderChatMessages();
      if (scrollToBottom || wasNearBottom) scrollChatBottom();
    });
  }

  function renderChatMessages() {
    var box = $('#chatMessages');
    if (!box) return;
    var msgs = S.chat.messages || [];
    var active = S.chat.active || {};
    if (!msgs.length) {
      box.innerHTML = '<div class="chat-empty">Belum ada pesan di chat ini.<br>Mulai percakapan dengan mengetik pesan di bawah.</div>';
      return;
    }
    var html = '', lastDay = '';
    msgs.forEach(function (m) {
      var t = m.timestamp ? new Date(m.timestamp) : null;
      var valid = t && !isNaN(t.getTime());
      var day = valid ? t.toDateString() : '';
      if (day && day !== lastDay) {
        lastDay = day;
        html += '<div class="chat-day"><span>' + esc(chatDayLabel(t)) + '</span></div>';
      }
      var mine = !!m.from_me;
      var time = valid ? t.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }) : '';
      var meta = time + (mine && m.status === 'failed' ? ' · gagal' : '');
      html += '<div class="msg-row' + (mine ? ' mine' : '') + '">' +
        '<div class="msg-bubble">' +
          (!mine && active.is_group && m.sender_name ? '<span class="msg-sender">' + esc(m.sender_name) + '</span>' : '') +
          '<div class="msg-text">' + chatMessageBody(m) + '</div>' +
          (meta ? '<span class="msg-meta">' + esc(meta) + '</span>' : '') +
        '</div>' +
      '</div>';
    });
    box.innerHTML = html;
  }

  function scrollChatBottom() {
    var box = $('#chatMessages');
    if (box) box.scrollTop = box.scrollHeight;
  }

  function sendChatMessage() {
    var active = S.chat.active;
    var input = $('#chatInput');
    if (!active || !input) return;
    var text = (input.value || '').trim();
    if (!text) return;
    var btn = $('#chatSend');
    if (btn) btn.disabled = true;
    input.value = '';
    input.style.height = 'auto';
    var tempId = 'local-' + Date.now();
    S.chat.messages.push({
      id: tempId, chat: active.jid, from_me: true, is_group: active.is_group,
      type: 'text', text: text, timestamp: new Date().toISOString(), status: 'sending'
    });
    renderChatMessages();
    scrollChatBottom();
    api('POST', '/api/send/text', { to: active.jid, message: text }).then(function (r) {
      if (btn) btn.disabled = false;
      if (!r.ok) {
        S.chat.messages.forEach(function (m) { if (m.id === tempId) m.status = 'failed'; });
        renderChatMessages();
        scrollChatBottom();
        if (!input.value) input.value = text;
        return toast(r.error || 'Gagal mengirim pesan', 'err');
      }
      loadChatList(true);
      setTimeout(function () {
        if (S.chat.active && S.chat.active.jid === active.jid) loadChatMessages(false);
      }, 800);
    });
  }

  function loadChatInfo() {
    var active = S.chat.active;
    if (!active) return;
    var jid = active.jid;
    api('GET', '/api/chats/info?chat=' + encodeURIComponent(jid)).then(function (r) {
      if (!S.chat.active || S.chat.active.jid !== jid || !r.ok) return;
      var d = r.data || {};
      S.chat.info = d;
      if (d.name) {
        active.name = d.name;
        var title = $('#chatTitle');
        if (title) title.textContent = d.name;
      }
      var sub = $('#chatSubtitle');
      if (sub) {
        if (active.is_group) {
          var n = d.group && d.group.participant_count ? d.group.participant_count : 0;
          sub.textContent = n ? 'Grup · ' + n + ' anggota' : 'Grup WhatsApp';
        } else {
          sub.textContent = '+' + (d.phone || jidToPhone(jid));
        }
      }
    });
  }

  function showChatInfo() {
    var active = S.chat.active;
    if (!active) return;
    api('GET', '/api/chats/info?chat=' + encodeURIComponent(active.jid)).then(function (r) {
      if (!r.ok) return toast(r.error, 'err');
      var d = r.data || {};
      var isGroup = !!active.is_group;
      var name = d.name || active.name;
      var html = '<div class="chat-info-head">' + chatAvatar(name, 'chat-info-av') +
        '<div><strong>' + esc(name) + '</strong><small>' + esc(isGroup ? 'Grup WhatsApp' : '+' + (d.phone || jidToPhone(active.jid))) + '</small></div></div>' +
        '<dl class="kv">' +
          '<dt>JID</dt><dd class="mono break">' + esc(d.jid || active.jid) + '</dd>' +
          (!isGroup && d.phone ? '<dt>Nomor</dt><dd>' + esc(d.phone) + '</dd>' : '') +
          (!isGroup && d.push_name ? '<dt>Nama profil</dt><dd>' + esc(d.push_name) + '</dd>' : '') +
        '</dl>';
      if (d.group) {
        var g = d.group;
        if (g.topic) html += '<div class="chat-info-topic"><span>Deskripsi</span><p>' + esc(g.topic) + '</p></div>';
        var parts = asArray(g, ['participants']);
        html += '<h3 class="chat-info-title">Anggota (' + esc(g.participant_count || parts.length) + ')</h3>';
        if (!parts.length && !(g.participant_count > 0)) {
          html += '<p class="hint">Daftar anggota belum tersedia. Pastikan akun WhatsApp terhubung.</p>';
        } else {
          html += '<div class="chat-members">' + parts.map(function (p) {
            var pname = p.name || '';
            if (!pname && p.phone_number && p.phone_number !== '0') pname = '+' + jidToPhone(p.phone_number);
            if (!pname) pname = jidToPhone(p.jid || p.lid || '');
            return '<div class="chat-member">' + chatAvatar(pname, 'chat-member-av') +
              '<div class="chat-member-info"><strong>' + esc(pname) + '</strong><small class="mono">' + esc(p.jid || p.lid || '') + '</small></div>' +
              (p.is_super_admin ? '<span class="badge">Pembuat</span>' : (p.is_admin ? '<span class="badge">Admin</span>' : '')) +
            '</div>';
          }).join('') + '</div>';
        }
      }
      openModal('Info chat', html);
    });
  }

  function openNewChatModal() {
    openModal('Chat baru',
      '<form id="newChatForm" autocomplete="off">' +
        '<div class="field"><label for="newChatPhone">Nomor WhatsApp</label>' +
          '<input id="newChatPhone" type="text" inputmode="tel" placeholder="081234567890" required>' +
          '<small class="hint">Format lokal <b>0812…</b> atau internasional <b>62812…</b></small>' +
        '</div>' +
        '<div class="row" style="margin-top:14px"><button type="submit" class="btn primary">Buka chat</button></div>' +
      '</form>', function (body) {
        var form = body.querySelector('#newChatForm');
        form.addEventListener('submit', function (ev) {
          ev.preventDefault();
          var raw = (body.querySelector('#newChatPhone').value || '').trim();
          var phone = normalizeChatPhone(raw);
          if (!phone) return toast('Nomor WhatsApp tidak valid. Contoh: 081234567890', 'err');
          closeModal();
          openChat(phone + '@s.whatsapp.net');
        });
      });
  }

  /* =========================================================
     EVENT & WEBHOOK
     ========================================================= */
  function renderEvent() {
    var view = $('#view');
    view.innerHTML =
      '<div class="grid two">' +
        '<section class="panel">' +
          '<div class="panel-head"><div><h2>Status webhook</h2><p class="hint">Konfigurasi lewat env WEBHOOK_URL.</p></div><span id="hookPill"></span></div>' +
          '<div id="hookStats" class="loading">Memuat status webhook…</div>' +
          '<div class="row" style="margin-top:14px">' +
            '<button type="button" class="btn" id="hookTest">Kirim event test</button>' +
            '<button type="button" class="btn" id="hookRetry">Kirim ulang semua dead</button>' +
          '</div>' +
        '</section>' +
        '<section class="panel">' +
          '<div class="panel-head">' +
            '<div><h2>Event terbaru</h2><p class="hint" id="evCount">Buffer maksimal 200 event.</p></div>' +
            '<div class="row">' +
              '<input type="text" id="evFilter" placeholder="Filter tipe event" aria-label="Filter tipe event">' +
              '<label class="check"><input type="checkbox" id="evAuto" checked> Auto</label>' +
            '</div>' +
          '</div>' +
          '<div id="evList" class="loading">Memuat event…</div>' +
        '</section>' +
      '</div>' +
      '<section class="panel flush">' +
        '<div class="panel-head">' +
          '<div><h2>Riwayat pengiriman webhook</h2><p class="hint" id="dlvHint">Pengiriman terbaru dari tabel webhook_logs.</p></div>' +
          '<div class="row">' +
            '<select id="dlvStatus" aria-label="Filter status"><option value="">Semua status</option><option value="pending">pending</option><option value="sent">sent</option><option value="dead">dead</option></select>' +
            '<button type="button" class="btn ghost" id="dlvReload">Refresh</button>' +
          '</div>' +
        '</div>' +
        '<div class="panel-body"><div id="dlvList" class="loading">Memuat riwayat…</div></div>' +
      '</section>';

    $('#hookTest').addEventListener('click', function () {
      api('POST', '/api/webhook/test').then(function (r) {
        if (!r.ok) return toast(r.error, 'err');
        toast('Event test masuk antrean webhook', 'ok');
        loadHook();
      });
    });
    $('#hookRetry').addEventListener('click', function () {
      if (!window.confirm('Kirim ulang semua webhook berstatus dead (maks 100)?')) return;
      api('POST', '/api/webhook/retry', {}).then(function (r) {
        if (!r.ok) return toast(r.error, 'err');
        toast('Diantrekan ulang: ' + ((r.data && r.data.requeued) || 0), 'ok');
        loadHook();
        loadDeliveries();
      });
    });
    $('#evFilter').addEventListener('input', renderEventsList);
    $('#evAuto').addEventListener('change', function () { if ($('#evAuto').checked) loadEvents(); });
    $('#dlvStatus').addEventListener('change', loadDeliveries);
    $('#dlvReload').addEventListener('click', loadDeliveries);
    $('#dlvList').addEventListener('click', function (ev) {
      var retryBtn = ev.target.closest('[data-hook-retry]');
      if (!retryBtn) return;
      var seq = parseInt(retryBtn.dataset.hookRetry, 10);
      retryBtn.disabled = true;
      api('POST', '/api/webhook/retry', { seq: seq }).then(function (r) {
        retryBtn.disabled = false;
        if (!r.ok) return toast(r.error, 'err');
        toast('Webhook #' + seq + ' diantrekan ulang', 'ok');
        loadDeliveries();
        loadHook();
      });
    });

    loadHook();
    loadEvents();
    loadDeliveries();
    S.pageTimers.push(setInterval(function () {
      if (document.hidden) return;
      if ($('#evAuto') && $('#evAuto').checked) loadEvents();
    }, 3000));
  }

  function loadHook() {
    return api('GET', '/api/webhook').then(function (r) {
      var box = $('#hookStats');
      if (!box) return;
      if (!r.ok) { box.className = ''; box.innerHTML = errHtml(r.error); return; }
      var h = r.data || {};
      var pill = $('#hookPill');
      if (pill) pill.innerHTML = h.enabled ? '<span class="pill ok">aktif</span>' : '<span class="pill">nonaktif</span>';
      box.className = '';
      box.innerHTML = '<dl class="kv">' +
        '<dt>URL</dt><dd class="mono break">' + esc(h.url || '-') + '</dd>' +
        '<dt>Signature</dt><dd>' + (h.signed ? 'HMAC SHA-256 aktif' : 'tanpa signature') + '</dd>' +
        '<dt>Filter event</dt><dd>' + esc((h.events && h.events.length) ? h.events.join(', ') : 'semua event') + '</dd>' +
        '<dt>Antrean</dt><dd>' + esc(h.queued || 0) + '</dd>' +
        '<dt>Terkirim</dt><dd>' + esc(h.sent || 0) + '</dd>' +
        '<dt>Gagal</dt><dd>' + esc(h.failed || 0) + '</dd>' +
        '<dt>Retry</dt><dd>' + esc(h.retried || 0) + '</dd>' +
        '<dt>Dilewati / dibuang</dt><dd>' + esc(h.skipped || 0) + ' / ' + esc(h.dropped || 0) + '</dd>' +
        '<dt>HTTP terakhir</dt><dd>' + esc(h.last_status || '-') + '</dd>' +
        '<dt>Error terakhir</dt><dd>' + (h.last_error ? '<span class="muted">' + esc(h.last_error) + '</span>' : '-') + '</dd>' +
        '<dt>Sukses terakhir</dt><dd>' + esc(fmtTime(h.last_success_at)) + '</dd>' +
        '</dl>';
    });
  }

  function loadEvents() {
    return api('GET', '/api/events').then(function (r) {
      if (!r.ok) {
        if ($('#evList')) { $('#evList').className = ''; $('#evList').innerHTML = errHtml(r.error); }
        return;
      }
      S.events = asArray(r.data, ['events']);
      renderEventsList();
    });
  }

  function renderEventsList() {
    var box = $('#evList');
    if (!box) return;
    var filter = ($('#evFilter') && $('#evFilter').value || '').trim().toLowerCase();
    var items = S.events.slice().reverse().filter(function (ev) {
      if (!filter) return true;
      return String((ev && ev.type) || '').toLowerCase().indexOf(filter) !== -1;
    });
    var count = $('#evCount');
    if (count) count.textContent = S.events.length + ' event di buffer' + (filter ? ' · ' + items.length + ' cocok' : '');
    if (!items.length) {
      box.className = '';
      box.innerHTML = '<div class="empty"><strong>Tidak ada event</strong>Event WhatsApp akan muncul di sini setelah akun terhubung.</div>';
      return;
    }
    box.className = 'list';
    box.innerHTML = items.slice(0, 60).map(function (ev) {
      ev = ev || {};
      var payload = ev.payload && Object.keys(ev.payload).length ? '<details class="fold"><summary>Payload</summary><div><pre class="json">' + esc(pretty(ev.payload)) + '</pre></div></details>' : '';
      return '<div class="list-item">' +
        '<div class="list-item-head">' +
          '<span class="badge">' + esc(ev.type || 'event') + '</span>' +
          (ev.message_type ? '<span class="pill plain">' + esc(ev.message_type) + '</span>' : '') +
          '<span class="list-item-meta">' + esc(fmtTime(ev.time)) + '</span>' +
        '</div>' +
        '<div class="list-item-text pre-wrap">' + esc(ev.text || '') + '</div>' +
        (ev.chat || ev.sender || ev.message_id ? '<div class="list-item-meta break">' + esc([ev.push_name, ev.chat, ev.sender, ev.message_id].filter(Boolean).join(' · ')) + '</div>' : '') +
        payload +
      '</div>';
    }).join('') + (items.length > 60 ? '<div class="hint" style="padding-top:10px">Menampilkan 60 event terbaru dari ' + items.length + ' event.</div>' : '');
  }

  function loadDeliveries() {
    var status = $('#dlvStatus') ? $('#dlvStatus').value : '';
    var params = new URLSearchParams();
    params.set('limit', '25');
    if (status) params.set('status', status);
    return api('GET', '/api/webhook/deliveries?' + params.toString()).then(function (r) {
      var box = $('#dlvList');
      if (!box) return;
      if (!r.ok) { box.className = ''; box.innerHTML = errHtml(r.error); return; }
      var items = asArray(r.data, ['items']);
      var total = Number(r.data && r.data.total) || items.length;
      $('#dlvHint').textContent = total + ' riwayat' + (status ? ' · status ' + status : '');
      if (!items.length) {
        box.className = '';
        box.innerHTML = '<div class="empty"><strong>Belum ada riwayat</strong>Pengiriman webhook akan tercatat di sini.</div>';
        return;
      }
      box.className = '';
      box.innerHTML = '<div class="table-wrap"><table class="tbl"><thead><tr><th>Waktu</th><th>Tipe</th><th>Event ID</th><th>Status</th><th>Percobaan</th><th>HTTP</th><th></th></tr></thead><tbody>' +
        items.map(function (d) {
          d = d || {};
          var st = d.status || '';
          var cls = st === 'sent' ? 'ok' : (st === 'dead' ? 'bad' : 'warn');
          return '<tr>' +
            '<td class="nowrap" data-label="Waktu">' + esc(fmtTime(d.created_at)) + '</td>' +
            '<td data-label="Tipe"><span class="badge">' + esc(d.type || '-') + '</span><div class="cell-sub break">' + esc(d.text || '') + '</div></td>' +
            '<td class="mono break" data-label="Event ID">' + esc(d.event_id || '-') + '</td>' +
            '<td data-label="Status"><span class="pill ' + cls + '">' + esc(st || '-') + '</span>' + (d.error ? '<div class="cell-sub break">' + esc(d.error) + '</div>' : '') + '</td>' +
            '<td data-label="Percobaan">' + esc(d.attempts || 0) + '</td>' +
            '<td data-label="HTTP">' + esc(d.http_status || '-') + '</td>' +
            '<td data-label="Aksi">' + (st === 'dead' ? '<button type="button" class="btn sm" data-hook-retry="' + esc(d.seq) + '">Retry</button>' : '') + '</td>' +
          '</tr>';
        }).join('') + '</tbody></table></div>';
    });
  }

  /* =========================================================
     ANTREAN & RIWAYAT
     ========================================================= */
  function renderRiwayat() {
    var view = $('#view');
    view.innerHTML =
      '<section class="panel">' +
        '<div class="panel-head">' +
          '<div><h2>Antrean async</h2><p class="hint">Pesan dari POST /api/send/async diproses di background.</p></div>' +
          '<div class="row"><button type="button" class="btn" id="queueRetry">Kirim ulang yang gagal</button><button type="button" class="btn ghost" id="queueReload">Refresh</button></div>' +
        '</div>' +
        '<div id="queueBox" class="loading">Memuat antrean…</div>' +
      '</section>' +
      '<section class="panel flush">' +
        '<div class="panel-head">' +
          '<div><h2>Riwayat pesan keluar</h2><p class="hint" id="msgHint">Tersimpan di tabel messages.</p></div>' +
          '<div class="row">' +
            '<select id="msgStatus" aria-label="Filter status pesan"><option value="">Semua status</option><option value="sent">sent</option><option value="pending">pending</option><option value="failed">failed</option></select>' +
            '<input type="text" id="msgTo" placeholder="Filter tujuan (to)" aria-label="Filter tujuan pesan">' +
            '<button type="button" class="btn primary" id="msgApply">Terapkan</button>' +
          '</div>' +
        '</div>' +
        '<div class="panel-body">' +
          '<div id="msgList" class="loading">Memuat riwayat pesan…</div>' +
          '<div class="pager" id="msgPager"></div>' +
        '</div>' +
      '</section>';

    $('#queueReload').addEventListener('click', loadQueue);
    $('#queueRetry').addEventListener('click', function () {
      if (!window.confirm('Kirim ulang semua pesan berstatus failed di antrean?')) return;
      api('POST', '/api/queue/retry', {}).then(function (r) {
        if (!r.ok) return toast(r.error, 'err');
        toast('Pesan gagal diantrekan ulang', 'ok');
        loadQueue();
        loadMessages(S.msgOffset);
      });
    });
    $('#msgApply').addEventListener('click', function () { loadMessages(0); });
    $('#msgStatus').addEventListener('change', function () { loadMessages(0); });
    $('#msgTo').addEventListener('keydown', function (ev) { if (ev.key === 'Enter') loadMessages(0); });
    $('#msgPager').addEventListener('click', function (ev) {
      var btn = ev.target.closest('[data-msg-page]');
      if (!btn) return;
      loadMessages(parseInt(btn.dataset.msgPage, 10) || 0);
    });

    loadQueue();
    loadMessages(S.msgOffset);
  }

  function loadQueue() {
    return api('GET', '/api/queue').then(function (r) {
      var box = $('#queueBox');
      if (!box) return;
      if (!r.ok) { box.className = ''; box.innerHTML = errHtml(r.error); return; }
      var data = r.data || {};
      var st = data.stats || {};
      var pending = asArray(data.pending, ['pending']);
      box.className = '';
      box.innerHTML =
        '<div class="grid stats" style="margin-bottom:12px">' +
          '<div class="stat"><div class="label">Berjalan</div><div class="value">' + (st.running ? '<span class="pill ok">ya</span>' : '<span class="pill">tidak</span>') + '</div><div class="sub">mulai ' + esc(st.started_at ? fmtTime(st.started_at) : '-') + '</div></div>' +
          '<div class="stat"><div class="label">Di antrean</div><div class="value">' + esc(pending.length) + '</div><div class="sub">buffered ' + esc(st.buffered || 0) + ' · resumed ' + esc(st.resumed || 0) + '</div></div>' +
          '<div class="stat"><div class="label">Terkirim</div><div class="value">' + esc(st.sent || 0) + '</div><div class="sub">diproses ' + esc(st.processed || 0) + '</div></div>' +
          '<div class="stat"><div class="label">Gagal</div><div class="value">' + esc(st.failed || 0) + '</div><div class="sub break">' + esc(st.last_error || 'tanpa error') + '</div></div>' +
        '</div>' +
        (pending.length
          ? '<div class="table-wrap"><table class="tbl"><thead><tr><th>Seq</th><th>Tujuan</th><th>Pesan</th><th>Reply</th><th>Resumed</th></tr></thead><tbody>' +
            pending.map(function (p) {
              return '<tr><td data-label="Seq">' + esc(p.seq) + '</td><td class="mono break" data-label="Tujuan">' + esc(p.to || '-') + '</td><td class="pre-wrap" data-label="Pesan">' + esc(p.message || '') + '</td><td class="mono" data-label="Reply">' + esc(p.reply_to || '-') + '</td><td data-label="Resumed">' + (p.resumed ? 'ya' : 'tidak') + '</td></tr>';
            }).join('') + '</tbody></table></div>'
          : '<div class="empty"><strong>Antrean kosong</strong>Tidak ada pesan pending saat ini.</div>');
    });
  }

  function loadMessages(offset) {
    offset = Math.max(0, offset || 0);
    var params = new URLSearchParams();
    params.set('limit', '25');
    params.set('offset', String(offset));
    var status = $('#msgStatus') ? $('#msgStatus').value : '';
    var to = ($('#msgTo') && $('#msgTo').value || '').trim();
    if (status) params.set('status', status);
    if (to) params.set('to', to);
    api('GET', '/api/messages?' + params.toString()).then(function (r) {
      var box = $('#msgList');
      if (!box) return;
      if (!r.ok) { box.className = ''; box.innerHTML = errHtml(r.error); $('#msgPager').innerHTML = ''; return; }
      var items = asArray(r.data, ['items']);
      var total = Number(r.data && r.data.total) || items.length;
      S.msgOffset = offset;
      $('#msgHint').textContent = total + ' pesan tercatat';
      box.className = '';
      if (!items.length) {
        box.innerHTML = '<div class="empty"><strong>Belum ada pesan keluar</strong>Pesan yang dikirim lewat API akan tercatat di sini.</div>';
      } else {
        var start = offset + items.length;
        box.innerHTML = '<div class="table-wrap"><table class="tbl"><thead><tr><th>Waktu</th><th>Tujuan</th><th>Tipe</th><th>Isi</th><th>Status</th><th>Receipt</th></tr></thead><tbody>' +
          items.map(function (m) {
            m = m || {};
            var stCls = m.status === 'sent' ? 'ok' : (m.status === 'failed' ? 'bad' : 'warn');
            return '<tr>' +
              '<td class="nowrap" data-label="Waktu">' + esc(fmtTime(m.created_at)) + (m.sent_at ? '<div class="cell-sub">' + esc(fmtTime(m.sent_at)) + '</div>' : '') + '</td>' +
              '<td class="mono break" data-label="Tujuan">' + esc(m.to || '-') + (m.to_jid && m.to_jid !== m.to ? '<div class="cell-sub break">' + esc(m.to_jid) + '</div>' : '') + '</td>' +
              '<td data-label="Tipe"><span class="badge">' + esc(m.type || '-') + '</span></td>' +
              '<td data-label="Isi"><div class="truncate" title="' + esc(m.content || '') + '">' + esc(m.content || '-') + '</div>' + (m.error ? '<div class="cell-sub break">' + esc(m.error) + '</div>' : '') + '</td>' +
              '<td data-label="Status"><span class="pill ' + stCls + '">' + esc(m.status || '-') + '</span></td>' +
              '<td data-label="Receipt">' + (m.receipt ? esc(m.receipt) + '<div class="cell-sub">' + esc(fmtTime(m.receipt_at)) + '</div>' : '-') + '</td>' +
            '</tr>';
          }).join('') + '</tbody></table></div>';
      }
      var pager = $('#msgPager');
      var prevDis = offset <= 0 ? ' disabled' : '';
      var nextDis = offset + 25 >= total ? ' disabled' : '';
      pager.innerHTML = '<span>' + (total ? (offset + 1) + '–' + Math.min(total, offset + items.length) + ' dari ' + total : '0 pesan') + '</span>' +
        '<span class="row"><button type="button" class="btn sm" data-msg-page="' + Math.max(0, offset - 25) + '"' + prevDis + '>Sebelumnya</button><button type="button" class="btn sm" data-msg-page="' + (offset + 25) + '"' + nextDis + '>Berikutnya</button></span>';
    });
  }

  /* =========================================================
     AKUN
     ========================================================= */
  function renderAkun() {
    var view = $('#view');
    view.innerHTML =
      '<section class="panel">' +
        '<div class="panel-head"><div><h2>Tambah akun WhatsApp</h2><p class="hint">Nama akun: huruf kecil, angka, tanda minus, dan garis bawah (maks 32 karakter).</p></div></div>' +
        '<form id="accForm" class="row" autocomplete="off">' +
          '<input type="text" id="accName" placeholder="contoh: cs" style="max-width:260px" aria-label="Nama akun baru" required>' +
          '<button type="submit" class="btn primary">Tambah akun</button>' +
        '</form>' +
      '</section>' +
      '<div id="accList" class="grid accounts"><div class="loading">Memuat akun…</div></div>';

    $('#accForm').addEventListener('submit', function (ev) {
      ev.preventDefault();
      var name = ($('#accName').value || '').trim().toLowerCase();
      if (!name) return toast('Nama akun wajib diisi', 'err');
      api('POST', '/api/accounts', { name: name }).then(function (r) {
        if (!r.ok) return toast(r.error, 'err');
        $('#accName').value = '';
        toast('Akun "' + name + '" ditambahkan', 'ok');
        refreshHeader();
        loadAccountsPage();
      });
    });
    $('#accList').addEventListener('click', function (ev) {
      var btn = ev.target.closest('[data-acc-act]');
      if (!btn) return;
      accountAction(btn.dataset.accAct, btn.dataset.accName, btn);
    });
    loadAccountsPage();
  }

  function loadAccountsPage() {
    api('GET', '/api/accounts').then(function (r) {
      var box = $('#accList');
      if (!box) return;
      if (!r.ok) { box.innerHTML = '<div class="panel">' + errHtml(r.error) + '</div>'; return; }
      var accounts = asArray(r.data, ['accounts']);
      S.accounts = accounts;
      renderAccountSelect();
      if (!accounts.length) {
        box.innerHTML = '<div class="panel"><div class="empty"><strong>Belum ada akun</strong></div></div>';
        return;
      }
      box.innerHTML = accounts.map(function (a) {
        a = a || {};
        var name = a.name || 'default';
        var pill = (a.logged_in && a.connected) ? '<span class="pill ok">terhubung</span>' : (a.logged_in ? '<span class="pill warn">' + esc(a.state || 'belum terhubung') + '</span>' : '<span class="pill bad">belum login</span>');
        var current = name === S.account;
        return '<article class="panel">' +
          '<div class="panel-head" style="margin-bottom:10px">' +
            '<div class="row"><h2>' + esc(name) + '</h2>' + (a.default ? '<span class="badge">default</span>' : '') + (current ? '<span class="badge">aktif</span>' : '') + '</div>' +
            pill +
          '</div>' +
          '<dl class="kv">' +
            '<dt>Status</dt><dd>' + esc(stateLabel(a.state)) + '</dd>' +
            '<dt>Sesi tertaut</dt><dd>' + (a.logged_in ? 'ya' : 'belum') + '</dd>' +
            '<dt>Terhubung</dt><dd>' + ((a.logged_in && a.connected) ? 'ya' : 'tidak') + '</dd>' +
            '<dt>JID</dt><dd class="mono break">' + esc(a.jid || '-') + '</dd>' +
            '<dt>Nama profil</dt><dd>' + esc(a.push_name || '-') + '</dd>' +
            '<dt>Database</dt><dd class="mono break">' + esc(a.db_path || '-') + '</dd>' +
          '</dl>' +
          '<div class="list-actions">' +
            (!current ? '<button type="button" class="btn sm primary" data-acc-act="use" data-acc-name="' + esc(name) + '">Gunakan akun</button>' : '') +
            '<button type="button" class="btn sm" data-acc-act="connect" data-acc-name="' + esc(name) + '">Connect</button>' +
            '<button type="button" class="btn sm" data-acc-act="disconnect" data-acc-name="' + esc(name) + '">Disconnect</button>' +
            '<button type="button" class="btn sm" data-acc-act="logout" data-acc-name="' + esc(name) + '">Logout</button>' +
            (!a.default ? '<button type="button" class="btn sm danger" data-acc-act="delete" data-acc-name="' + esc(name) + '">Hapus</button>' : '') +
          '</div>' +
        '</article>';
      }).join('');
    });
  }

  function accountAction(act, name, btn) {
    if (act === 'use') {
      S.account = name;
      storageSet(ACCOUNT_KEY, name);
      renderAccountSelect();
      toast('Akun aktif: ' + name, 'ok');
      refreshHeader();
      loadAccountsPage();
      return;
    }
    if (act === 'delete') {
      if (!window.confirm('Hapus akun "' + name + '" dari daftar aktif? File database di disk tetap ada.')) return;
      btn.disabled = true;
      api('DELETE', '/api/accounts/' + encodeURIComponent(name)).then(function (r) {
        btn.disabled = false;
        if (!r.ok) return toast(r.error, 'err');
        toast('Akun "' + name + '" dihapus', 'ok');
        if (S.account === name) { S.account = 'default'; storageSet(ACCOUNT_KEY, 'default'); }
        refreshHeader();
        loadAccountsPage();
      });
      return;
    }
    var paths = { connect: '/api/connect', disconnect: '/api/disconnect', logout: '/api/logout' };
    var okMsg = { connect: 'Perintah connect dikirim', disconnect: 'Koneksi diputus', logout: 'Berhasil logout' };
    if (act === 'logout' && !window.confirm('Logout WhatsApp akun "' + name + '"?')) return;
    btn.disabled = true;
    api('POST', paths[act], undefined, { account: name }).then(function (r) {
      btn.disabled = false;
      if (!r.ok) return toast(r.error, 'err');
      toast(okMsg[act] + ' (' + name + ')', 'ok');
      refreshHeader();
      loadAccountsPage();
    });
  }

  /* =========================================================
     AUDIT LOG
     ========================================================= */
  function renderLog() {
    var view = $('#view');
    S.logOffset = 0;
    view.innerHTML =
      '<section class="panel flush">' +
        '<div class="panel-head">' +
          '<div><h2>Audit log akses API</h2><p class="hint" id="logHint">Memuat…</p></div>' +
          '<div class="row">' +
            '<select id="logMethod" aria-label="Filter method"><option value="">Semua method</option><option value="GET">GET</option><option value="POST">POST</option><option value="DELETE">DELETE</option></select>' +
            '<input type="text" id="logPath" placeholder="Filter path (/api/...)" aria-label="Filter path">' +
            '<input type="number" id="logStatus" placeholder="Status" min="100" max="599" aria-label="Filter status HTTP">' +
            '<button type="button" class="btn primary" id="logApply">Terapkan</button>' +
            '<button type="button" class="btn danger" id="logClear">Hapus semua</button>' +
          '</div>' +
        '</div>' +
        '<div class="panel-body">' +
          '<div id="logList" class="loading">Memuat audit log…</div>' +
          '<div class="pager" id="logPager"></div>' +
        '</div>' +
      '</section>';

    $('#logApply').addEventListener('click', function () { loadLogs(0); });
    $('#logMethod').addEventListener('change', function () { loadLogs(0); });
    $('#logPath').addEventListener('keydown', function (ev) { if (ev.key === 'Enter') loadLogs(0); });
    $('#logStatus').addEventListener('keydown', function (ev) { if (ev.key === 'Enter') loadLogs(0); });
    $('#logClear').addEventListener('click', function () {
      if (!window.confirm('Hapus semua audit log? Tindakan ini tidak bisa dibatalkan.')) return;
      api('DELETE', '/api/logs').then(function (r) {
        if (!r.ok) return toast(r.error, 'err');
        toast('Audit log dihapus (' + ((r.data && r.data.deleted) || 0) + ' baris)', 'ok');
        loadLogs(0);
      });
    });
    $('#logPager').addEventListener('click', function (ev) {
      var btn = ev.target.closest('[data-log-page]');
      if (!btn) return;
      loadLogs(parseInt(btn.dataset.logPage, 10) || 0);
    });
    loadLogs(0);
  }

  function loadLogs(offset) {
    offset = Math.max(0, offset || 0);
    var params = new URLSearchParams();
    params.set('limit', '30');
    params.set('offset', String(offset));
    var method = $('#logMethod') ? $('#logMethod').value : '';
    var path = ($('#logPath') && $('#logPath').value || '').trim();
    var status = ($('#logStatus') && $('#logStatus').value || '').trim();
    if (method) params.set('method', method);
    if (path) params.set('path', path);
    if (status) params.set('status', status);
    api('GET', '/api/logs?' + params.toString()).then(function (r) {
      var box = $('#logList');
      if (!box) return;
      if (!r.ok) { box.className = ''; box.innerHTML = errHtml(r.error); $('#logPager').innerHTML = ''; return; }
      var items = asArray(r.data, ['items']);
      var total = Number(r.data && r.data.total) || items.length;
      S.logOffset = offset;
      $('#logHint').textContent = total + ' baris tercatat';
      box.className = '';
      if (!items.length) {
        box.innerHTML = '<div class="empty"><strong>Tidak ada log</strong>Belum ada akses API yang cocok dengan filter.</div>';
      } else {
        box.innerHTML = '<div class="table-wrap"><table class="tbl"><thead><tr><th>Waktu</th><th>Method</th><th>Path</th><th>Status</th><th>Key / role</th><th>IP</th><th>Durasi</th></tr></thead><tbody>' +
          items.map(function (l) {
            l = l || {};
            var m = String(l.method || '').toUpperCase();
            var mCls = m === 'GET' ? 'get' : (m === 'POST' ? 'post' : (m === 'DELETE' ? 'del' : ''));
            var st = Number(l.status) || 0;
            var stCls = st >= 200 && st < 300 ? 'ok' : (st >= 400 ? 'bad' : 'warn');
            return '<tr>' +
              '<td class="nowrap" data-label="Waktu">' + esc(fmtTime(l.time)) + '</td>' +
              '<td data-label="Method"><span class="badge ' + mCls + '">' + esc(m || '-') + '</span></td>' +
              '<td class="mono break" data-label="Path">' + esc(l.path || '-') + (l.query ? '?' + esc(l.query) : '') + (l.error ? '<div class="cell-sub break">' + esc(l.error) + '</div>' : '') + '</td>' +
              '<td data-label="Status"><span class="pill ' + stCls + '">' + esc(st || '-') + '</span></td>' +
              '<td data-label="Key / role">' + esc(l.key_name || '-') + ' <span class="muted">· ' + esc(l.role || '-') + '</span></td>' +
              '<td class="mono" data-label="IP">' + esc(l.ip || '-') + '</td>' +
              '<td class="nowrap" data-label="Durasi">' + esc(fmtDuration(l.duration_ms)) + '</td>' +
            '</tr>';
          }).join('') + '</tbody></table></div>';
      }
      var pager = $('#logPager');
      var prevDis = offset <= 0 ? ' disabled' : '';
      var nextDis = offset + 30 >= total ? ' disabled' : '';
      pager.innerHTML = '<span>' + (total ? (offset + 1) + '–' + Math.min(total, offset + items.length) + ' dari ' + total : '0 baris') + '</span>' +
        '<span class="row"><button type="button" class="btn sm" data-log-page="' + Math.max(0, offset - 30) + '"' + prevDis + '>Sebelumnya</button><button type="button" class="btn sm" data-log-page="' + (offset + 30) + '"' + nextDis + '>Berikutnya</button></span>';
    });
  }

  function fmtDuration(ms) {
    ms = Number(ms) || 0;
    if (ms >= 1000) return (ms / 1000).toFixed(2) + ' s';
    return ms + ' ms';
  }

  /* =========================================================
     INISIALISASI
     ========================================================= */
  function bindGlobal() {
    $$('.nav-item[data-page]').forEach(function (btn) {
      btn.addEventListener('click', function () { setPage(btn.dataset.page); });
    });
    $$('.bn-item[data-page]').forEach(function (btn) {
      btn.addEventListener('click', function () { setPage(btn.dataset.page); });
    });
    $('#menuBtn').addEventListener('click', openSidebar);
    $('#bnMenu').addEventListener('click', openSidebar);
    $('#sideClose').addEventListener('click', closeSidebar);
    $('#scrim').addEventListener('click', closeSidebar);
    $('#refreshBtn').addEventListener('click', function () { refreshHeader(); setPage(S.page, true); });
    $('#accountSelect').addEventListener('change', function (ev) {
      S.account = ev.target.value || 'default';
      storageSet(ACCOUNT_KEY, S.account);
      refreshHeader();
      setPage(S.page, true);
    });
    $('#dashLogout').addEventListener('click', function () {
      if (!window.confirm('Keluar dari dashboard?')) return;
      doLogout('Anda telah keluar dari dashboard.');
    });
    $('#loginForm').addEventListener('submit', submitLogin);
    $('#modalClose').addEventListener('click', closeModal);
    $('#modal').addEventListener('click', function (ev) { if (ev.target === $('#modal')) closeModal(); });
    document.addEventListener('keydown', function (ev) {
      if (ev.key === 'Escape') { closeModal(); closeSidebar(); }
    });
  }

  bindGlobal();
  boot();
})();
