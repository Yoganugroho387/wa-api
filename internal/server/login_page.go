// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

// loginHTML adalah halaman login WhatsApp sederhana di /login.
// Halaman ini statis (tanpa token embedded); token API diisi user di form
// dan disimpan di sessionStorage browser untuk memanggil endpoint API.
const loginHTML = `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{APP_NAME}} - Login WhatsApp</title>
<style>
  :root { color-scheme: light; }
  * { box-sizing: border-box; }
  body { margin: 0; font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif; background: #f3f5f8; color: #1f2933; }
  .wrap { max-width: 720px; margin: 0 auto; padding: 24px 16px 48px; }
  header { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; margin-bottom: 16px; }
  h1 { font-size: 22px; margin: 0; }
  .sub { color: #52606d; font-size: 13px; }
  .card { background: #fff; border: 1px solid #d9e2ec; border-radius: 10px; padding: 16px; margin-bottom: 16px; }
  .card h2 { font-size: 16px; margin: 0 0 12px; }
  .row { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
  input[type=text], input[type=password] { flex: 1 1 200px; padding: 9px 10px; border: 1px solid #bcccdc; border-radius: 6px; font-size: 14px; }
  button { padding: 9px 14px; border: 0; border-radius: 6px; background: #1f6feb; color: #fff; font-size: 14px; cursor: pointer; }
  button.secondary { background: #e4e7eb; color: #1f2933; }
  button.danger { background: #d64545; }
  button:disabled { opacity: .55; cursor: not-allowed; }
  .status { display: inline-block; padding: 3px 9px; border-radius: 999px; font-size: 12px; background: #e4e7eb; }
  .status.ok { background: #d5f5e3; color: #1e6b3a; }
  .status.warn { background: #fdebd0; color: #8a5a00; }
  .status.bad { background: #fadbd8; color: #8a1c1c; }
  .kv { display: grid; grid-template-columns: 140px 1fr; gap: 4px 12px; font-size: 14px; }
  .kv .k { color: #52606d; }
  .qrbox { display: flex; flex-direction: column; align-items: center; gap: 10px; padding: 12px; }
  .qrbox img { width: 260px; height: 260px; image-rendering: pixelated; border: 1px solid #d9e2ec; border-radius: 8px; background: #fff; }
  .qrbox .placeholder { width: 260px; height: 260px; display: flex; align-items: center; justify-content: center; border: 1px dashed #bcccdc; border-radius: 8px; color: #7b8794; font-size: 13px; text-align: center; padding: 12px; }
  .code { font-size: 28px; letter-spacing: 4px; font-weight: 700; font-family: ui-monospace, Consolas, monospace; }
  .msg { font-size: 13px; margin-top: 10px; min-height: 18px; }
  .msg.err { color: #b42318; }
  .msg.sent { color: #1e6b3a; }
  footer { color: #7b8794; font-size: 12px; text-align: center; margin-top: 24px; }
  a { color: #1f6feb; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1>{{APP_NAME}}</h1>
      <div class="sub">Halaman login WhatsApp - QR / pairing code</div>
    </div>
    <div>
      <span id="badge" class="status">memeriksa status...</span>
    </div>
  </header>

  <div class="card">
    <h2>Token API (opsional bila server tanpa API_TOKEN)</h2>
    <div class="row">
      <input id="token" type="password" placeholder="API token (X-API-Key / Bearer)" autocomplete="off">
      <input id="account" type="text" placeholder="akun (default)" value="default">
      <button class="secondary" id="btnSaveToken" type="button">Simpan</button>
    </div>
    <div class="msg sub" id="tokenMsg"></div>
  </div>

  <div class="card">
    <h2>Status koneksi</h2>
    <div class="kv">
      <div class="k">Akun</div><div id="stAccount">-</div>
      <div class="k">State</div><div id="stState">-</div>
      <div class="k">Logged in</div><div id="stLoggedIn">-</div>
      <div class="k">Connected</div><div id="stConnected">-</div>
      <div class="k">JID</div><div id="stJID">-</div>
      <div class="k">Nama</div><div id="stName">-</div>
      <div class="k">Last error</div><div id="stError">-</div>
    </div>
    <div class="row" style="margin-top:12px">
      <button class="secondary" id="btnRefresh" type="button">Refresh status</button>
      <button class="danger" id="btnLogout" type="button">Logout</button>
    </div>
    <div class="msg" id="statusMsg"></div>
  </div>

  <div class="card">
    <h2>Login lewat QR</h2>
    <div class="row">
      <button id="btnQR" type="button">Minta QR baru</button>
    </div>
    <div class="qrbox">
      <div id="qrPlaceholder" class="placeholder">QR belum tersedia. Klik "Minta QR baru", lalu scan dengan WhatsApp &gt; Perangkat Tertaut &gt; Tautkan perangkat.</div>
      <img id="qrImg" alt="QR login WhatsApp" style="display:none">
    </div>
    <div class="msg" id="qrMsg"></div>
  </div>

  <div class="card">
    <h2>Login lewat pairing code</h2>
    <div class="row">
      <input id="phone" type="text" placeholder="Nomor WhatsApp, contoh 6281234567890">
      <button id="btnPair" type="button">Minta kode</button>
    </div>
    <div class="msg" id="pairMsg"></div>
    <div id="pairBox" style="display:none;margin-top:10px">
      <div class="k sub">Masukkan kode ini di WhatsApp &gt; Perangkat Tertaut &gt; Tautkan dengan nomor telepon:</div>
      <div class="code" id="pairCode">-</div>
    </div>
  </div>

  <footer>{{APP_NAME}} by {{APP_AUTHOR}} - <a href="{{REPO_URL}}" target="_blank" rel="noopener">{{REPO_URL}}</a><br>{{WATERMARK}}</footer>
</div>

<script>
(function () {
  var tokenInput = document.getElementById('token');
  var accountInput = document.getElementById('account');
  var badge = document.getElementById('badge');
  var qrImg = document.getElementById('qrImg');
  var qrPlaceholder = document.getElementById('qrPlaceholder');
  var pollTimer = null;
  var qrTimer = null;
  var connected = false;

  try {
    tokenInput.value = sessionStorage.getItem('wa_api_token') || '';
    var savedAcc = sessionStorage.getItem('wa_api_account');
    if (savedAcc) accountInput.value = savedAcc;
  } catch (e) {}

  function token() { return (tokenInput.value || '').trim(); }
  function account() { return (accountInput.value || 'default').trim() || 'default'; }

  function headers(extra) {
    var h = extra || {};
    if (token()) h['X-API-Key'] = token();
    if (account() && account() !== 'default') h['X-Account'] = account();
    return h;
  }

  function api(method, path, body) {
    var opts = { method: method, headers: headers({}) };
    if (body !== undefined) {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }
    return fetch(path, opts).then(function (res) {
      return res.json().catch(function () { return { status: false, error: 'HTTP ' + res.status }; })
        .then(function (data) { return { http: res.status, data: data }; });
    });
  }

  function setMsg(id, text, cls) {
    var el = document.getElementById(id);
    el.textContent = text || '';
    el.className = 'msg' + (cls ? ' ' + cls : '');
  }

  function refreshStatus() {
    return api('GET', '/api/status').then(function (r) {
      var d = (r.data && r.data.data) || {};
      if (!r.data || !r.data.status) {
        badge.textContent = r.http === 401 ? 'token diperlukan' : 'gagal';
        badge.className = 'status bad';
        document.getElementById('stAccount').textContent = account();
        document.getElementById('stState').textContent = '-';
        document.getElementById('stLoggedIn').textContent = '-';
        document.getElementById('stConnected').textContent = '-';
        document.getElementById('stJID').textContent = '-';
        document.getElementById('stName').textContent = '-';
        document.getElementById('stError').textContent = (r.data && r.data.error) || ('HTTP ' + r.http);
        return;
      }
      document.getElementById('stAccount').textContent = d.account || account();
      document.getElementById('stState').textContent = d.state || '-';
      document.getElementById('stLoggedIn').textContent = d.logged_in ? 'ya' : 'belum';
      document.getElementById('stConnected').textContent = d.connected ? 'ya' : 'tidak';
      document.getElementById('stJID').textContent = d.jid || '-';
      document.getElementById('stName').textContent = d.push_name || '-';
      document.getElementById('stError').textContent = d.last_error || '-';
      connected = !!d.connected;
      if (d.connected) {
        badge.textContent = 'terhubung';
        badge.className = 'status ok';
        qrImg.style.display = 'none';
        qrPlaceholder.style.display = 'flex';
        qrPlaceholder.textContent = 'Sudah terhubung ke WhatsApp.';
        setMsg('qrMsg', '');
        if (qrTimer) { clearInterval(qrTimer); qrTimer = null; }
      } else if (d.logged_in) {
        badge.textContent = 'terputus - mencoba connect';
        badge.className = 'status warn';
      } else {
        badge.textContent = 'belum login';
        badge.className = 'status warn';
      }
    }).catch(function (e) {
      badge.textContent = 'server tidak terjangkau';
      badge.className = 'status bad';
    });
  }

  function loadQR() {
    // Saat sudah terhubung tidak perlu meminta QR (menghindari 404 di console).
    if (connected) return;
    fetch('/api/qr.png', { headers: headers({}) }).then(function (res) {
      if (res && res.ok) {
        return res.blob().then(function (blob) {
          var url = URL.createObjectURL(blob);
          if (qrImg.dataset.url) URL.revokeObjectURL(qrImg.dataset.url);
          qrImg.dataset.url = url;
          qrImg.src = url;
          qrImg.style.display = 'block';
          qrPlaceholder.style.display = 'none';
          setMsg('qrMsg', 'QR diperbarui ' + new Date().toLocaleTimeString());
        });
      }
      qrImg.style.display = 'none';
      qrPlaceholder.style.display = 'flex';
      qrPlaceholder.textContent = 'QR belum tersedia. Klik "Minta QR baru".';
    }).catch(function (e) {
      setMsg('qrMsg', 'Gagal memuat QR: ' + e, 'err');
    });
  }

  document.getElementById('btnSaveToken').addEventListener('click', function () {
    try {
      sessionStorage.setItem('wa_api_token', token());
      sessionStorage.setItem('wa_api_account', account());
    } catch (e) {}
    setMsg('tokenMsg', 'Token & akun disimpan di tab ini.', 'sent');
    refreshStatus();
  });

  document.getElementById('btnRefresh').addEventListener('click', function () {
    setMsg('statusMsg', '');
    refreshStatus();
  });

  document.getElementById('btnQR').addEventListener('click', function () {
    setMsg('qrMsg', 'Meminta QR...');
    api('POST', '/api/login/qr').then(function (r) {
      if (!r.data || !r.data.status) {
        setMsg('qrMsg', (r.data && r.data.error) || ('HTTP ' + r.http), 'err');
        return;
      }
      setMsg('qrMsg', 'Menunggu QR dari WhatsApp...', 'sent');
      setTimeout(loadQR, 1000);
      if (qrTimer) clearInterval(qrTimer);
      qrTimer = setInterval(loadQR, 4000);
    });
  });

  document.getElementById('btnPair').addEventListener('click', function () {
    var phone = document.getElementById('phone').value.trim();
    if (!phone) { setMsg('pairMsg', 'Nomor wajib diisi', 'err'); return; }
    setMsg('pairMsg', 'Meminta kode pairing...');
    api('POST', '/api/login/pair', { phone: phone }).then(function (r) {
      if (!r.data || !r.data.status) {
        setMsg('pairMsg', (r.data && r.data.error) || ('HTTP ' + r.http), 'err');
        return;
      }
      document.getElementById('pairBox').style.display = 'block';
      document.getElementById('pairCode').textContent = r.data.data.pair_code || '-';
      setMsg('pairMsg', 'Masukkan kode di WhatsApp > Perangkat Tertaut > Tautkan dengan nomor telepon.', 'sent');
    });
  });

  document.getElementById('btnLogout').addEventListener('click', function () {
    if (!confirm('Logout perangkat WhatsApp ini?')) return;
    setMsg('statusMsg', 'Memproses logout...');
    api('POST', '/api/logout').then(function (r) {
      if (!r.data || !r.data.status) {
        setMsg('statusMsg', (r.data && r.data.error) || ('HTTP ' + r.http), 'err');
        return;
      }
      setMsg('statusMsg', 'Berhasil logout.', 'sent');
      refreshStatus();
    });
  });

  accountInput.addEventListener('change', refreshStatus);
  refreshStatus().then(loadQR);
  pollTimer = setInterval(refreshStatus, 5000);
})();
</script>
</body>
</html>
`
