// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

// docsHTML adalah halaman dokumentasi interaktif (seperti Postman mini, tanpa dependency eksternal).
// Semua request dikirim dari browser ke API di origin yang sama.
const docsHTML = `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>WA API - Dokumentasi Interaktif</title>
<style>
  :root { color-scheme: dark; }
  * { box-sizing: border-box; }
  body { font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; margin: 0; background: #0f172a; color: #e2e8f0; }
  header { padding: 24px 32px; background: #1e293b; border-bottom: 1px solid #334155; }
  h1 { margin: 0 0 4px; font-size: 22px; }
  .sub { color: #94a3b8; font-size: 14px; }
  main { max-width: 1040px; margin: 0 auto; padding: 24px 32px 64px; }
  section { margin-bottom: 36px; }
  h2 { font-size: 16px; text-transform: uppercase; letter-spacing: .08em; color: #38bdf8; border-bottom: 1px solid #334155; padding-bottom: 8px; }
  .panel { background: #1e293b; border: 1px solid #334155; border-radius: 10px; padding: 16px; margin: 12px 0; }
  .ep { background: #1e293b; border: 1px solid #334155; border-radius: 10px; padding: 14px 16px; margin: 12px 0; }
  .ep-head { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .method { font-weight: 700; font-size: 12px; padding: 3px 8px; border-radius: 6px; }
  .get { background: #0ea5e9; color: #00263b; }
  .post { background: #22c55e; color: #00260f; }
  .del { background: #ef4444; color: #fff; }
  code.path { font-size: 14px; font-weight: 600; }
  .desc { color: #94a3b8; font-size: 13px; margin: 6px 0 0; }
  pre { background: #0b1220; border: 1px solid #1e293b; border-radius: 8px; padding: 10px 12px; overflow-x: auto; font-size: 12.5px; color: #cbd5e1; margin: 8px 0 0; white-space: pre-wrap; word-break: break-word; }
  .auth { font-size: 12px; color: #f59e0b; margin-top: 4px; }
  .muted { color: #94a3b8; font-size: 13px; }
  label.lbl { display: block; font-size: 12px; color: #94a3b8; margin: 10px 0 4px; }
  input[type=text], input[type=password], textarea { width: 100%; background: #0b1220; border: 1px solid #334155; color: #e2e8f0; border-radius: 8px; padding: 8px 10px; font-family: ui-monospace, Consolas, monospace; font-size: 13px; }
  textarea { resize: vertical; }
  .btn { border: 1px solid #475569; background: #334155; color: #e2e8f0; padding: 8px 14px; border-radius: 8px; font-size: 13px; font-weight: 600; cursor: pointer; margin-top: 10px; }
  .btn:hover { background: #475569; }
  .btn.primary { background: #0ea5e9; border-color: #0ea5e9; color: #00263b; }
  .btn.primary:hover { background: #38bdf8; }
  .btn:disabled { opacity: .5; cursor: default; }
  .row { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; margin-top: 10px; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(190px, 1fr)); gap: 8px; margin-top: 12px; }
  .cell { background: #0b1220; border: 1px solid #1e293b; border-radius: 8px; padding: 8px 10px; }
  .cell .k { font-size: 11px; text-transform: uppercase; letter-spacing: .06em; color: #94a3b8; }
  .cell .v { font-size: 13px; font-family: ui-monospace, Consolas, monospace; word-break: break-all; margin-top: 2px; }
  details.try { margin-top: 10px; }
  details.try summary { cursor: pointer; color: #38bdf8; font-size: 13px; font-weight: 600; user-select: none; }
  .res-head { font-size: 12px; font-weight: 700; margin-top: 10px; }
  .res-head.ok { color: #22c55e; }
  .res-head.bad { color: #ef4444; }
  #qrImg { display: none; background: #fff; padding: 10px; border-radius: 10px; width: 256px; height: 256px; margin-top: 12px; }
  a.link { color: #38bdf8; }
  footer { max-width: 1040px; margin: 0 auto; padding: 18px 32px 40px; color: #94a3b8; font-size: 12px; border-top: 1px solid #1e293b; }
</style>
</head>
<body>
<header>
  <h1>{{APP_NAME}} <span class="sub">(whatsmeow)</span></h1>
  <div class="sub">Base URL: <code id="baseUrl"></code> &mdash; Format response: <code>{"status": true, "data": ...}</code> / <code>{"status": false, "error": "..."}</code></div>
  <div class="sub" id="watermark" style="margin-top:6px">{{WATERMARK}} &mdash; <a class="link" href="{{REPO_URL}}" target="_blank" rel="noopener">{{REPO_URL}}</a></div>
</header>
<main>

<section>
  <h2>Koneksi &amp; Status</h2>
  <div class="panel">
    <label class="lbl" for="apiToken">API Token (opsional, isi jika server memakai API_TOKEN)</label>
    <input type="password" id="apiToken" placeholder="X-API-Key" oninput="saveToken()" autocomplete="off">
    <div class="row">
      <button class="btn primary" onclick="checkStatus()">Cek Status</button>
      <button class="btn" onclick="connectSession()">Connect Sesi Tersimpan</button>
      <button class="btn" onclick="disconnectSession()">Disconnect</button>
      <span class="muted" id="statusLine">belum dicek</span>
    </div>
    <div id="statusBox"></div>
  </div>
</section>

<section>
  <h2>Login QR</h2>
  <div class="panel">
    <p class="desc" style="margin-top:0">Klik tombol di bawah untuk membuat QR, lalu scan dengan WhatsApp di HP (Perangkat Tertaut &gt; Tautkan perangkat). Gambar QR diperbarui otomatis setiap 3 detik sampai berhasil tertaut.</p>
    <div class="row">
      <button class="btn primary" id="qrStartBtn" onclick="startQR()">Mulai Login QR</button>
      <button class="btn" onclick="stopQR()">Berhenti Refresh</button>
      <span class="muted" id="qrMsg">belum dimulai</span>
    </div>
    <img id="qrImg" alt="QR WhatsApp">
  </div>
</section>

<section>
  <h2>Kirim Pesan</h2>
  <div class="panel">
    <label class="lbl" for="quickTo">Nomor tujuan (format 628... atau JID)</label>
    <input type="text" id="quickTo" value="6281234567890" placeholder="6281234567890">
    <label class="lbl" for="quickMsg">Pesan</label>
    <textarea id="quickMsg" rows="3">Halo dari WA API</textarea>
    <div class="row">
      <button class="btn primary" id="quickBtn" onclick="sendQuick()">Kirim Pesan</button>
      <span class="muted">Pastikan status sudah logged_in dan connected.</span>
    </div>
    <div id="quickResult"></div>
  </div>
</section>

<section>
  <h2>Daftar Endpoint</h2>
  <p class="desc">Buka "Coba" di setiap endpoint untuk mengirim request langsung dari halaman ini.</p>

  <h3 style="font-size:14px;color:#cbd5e1;margin:18px 0 0">Info</h3>
  <div class="ep" data-method="GET" data-path="/">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/</code></div>
    <p class="desc">Info aplikasi dan versi.</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="GET" data-path="/health">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/health</code></div>
    <p class="desc">Cek apakah server hidup.</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="GET" data-path="/docs">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/docs</code></div>
    <p class="desc">Halaman dokumentasi interaktif ini (response berupa HTML).</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>

  <h3 style="font-size:14px;color:#cbd5e1;margin:18px 0 0">Sesi / Login</h3>
  <div class="ep" data-method="GET" data-path="/api/status">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/api/status</code></div>
    <p class="desc">Status sesi: logged_in, connected, state, jid, push_name, platform, last_error, uptime_secs.</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/connect">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/connect</code></div>
    <p class="desc">Connect ulang ke WhatsApp memakai sesi yang sudah tersimpan.</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/disconnect">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/disconnect</code></div>
    <p class="desc">Putuskan koneksi tanpa logout (sesi tetap tersimpan).</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/login/qr">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/login/qr</code></div>
    <p class="desc">Mulai proses login QR. Setelah ini ambil QR lewat <code>GET /api/qr</code> atau <code>GET /api/qr.png</code>, atau pakai panel Login QR di atas.</p>
    <div class="auth">Butuh API token (jika API_TOKEN diset)</div>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="GET" data-path="/api/qr">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/api/qr</code></div>
    <p class="desc">Ambil QR terakhir (string + data URL PNG base64).</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/api/qr.png</code></div>
    <p class="desc">Gambar QR dalam format PNG. <a class="link" href="/api/qr.png" target="_blank">Buka gambar QR</a></p>
  </div>
  <div class="ep" data-method="POST" data-path="/api/login/pair">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/login/pair</code></div>
    <p class="desc">Login dengan kode pairing 8 digit (tanpa scan QR).</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Body JSON</label>
      <textarea class="body" rows="2">{"phone": "6281234567890"}</textarea>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/logout">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/logout</code></div>
    <p class="desc">Logout / hapus perangkat tertaut dari WhatsApp.</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>

  <h3 style="font-size:14px;color:#cbd5e1;margin:18px 0 0">Pesan</h3>
  <div class="ep" data-method="POST" data-path="/api/send/text">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/send/text</code></div>
    <p class="desc">Kirim pesan teks ke nomor, JID user, atau JID grup (<code>...@g.us</code>). Field opsional reply: <code>reply_to</code> (ID pesan), <code>reply_text</code>, <code>reply_participant</code>.</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Body JSON</label>
      <textarea class="body" rows="3">{"to": "6281234567890", "message": "Halo dari WA API"}</textarea>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/send/image">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/send/image</code></div>
    <p class="desc">Kirim gambar dari URL (<code>image_url</code>) atau base64 (<code>image_base64</code>, boleh data URL <code>data:image/png;base64,...</code>) dengan caption opsional. Field reply opsional sama seperti send/text.</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Body JSON</label>
      <textarea class="body" rows="3">{"to": "6281234567890", "image_url": "https://example.com/foto.jpg", "caption": "Foto"}</textarea>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/send/media">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/send/media</code></div>
    <p class="desc">Kirim media apa saja: <code>type</code> = image / video / audio / document. Sumber: <code>url</code> atau <code>base64</code> (pilih salah satu). Opsional: <code>caption</code>, <code>filename</code>, <code>mime_type</code>, dan field reply.</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Body JSON</label>
      <textarea class="body" rows="4">{"to": "6281234567890", "type": "document", "url": "https://example.com/laporan.pdf", "filename": "laporan.pdf", "caption": "Laporan bulanan"}</textarea>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/send/bulk">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/send/bulk</code></div>
    <p class="desc">Kirim pesan teks ke banyak tujuan (maks 100) dengan jeda agar tidak diblokir. Format 1: <code>{"to": ["62812...","62813..."], "message": "..."}</code>. Format 2: <code>{"items": [{"to":"62812...","message":"A"},{"to":"62813...","message":"B"}]}</code>. Opsional <code>delay_ms</code> (default 1500).</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Body JSON</label>
      <textarea class="body" rows="3">{"to": ["6281234567890", "6289876543210"], "message": "Halo semua", "delay_ms": 1500}</textarea>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="POST" data-path="/api/check">
    <div class="ep-head"><span class="method post">POST</span><code class="path">/api/check</code></div>
    <p class="desc">Cek apakah nomor-nomor terdaftar di WhatsApp.</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Body JSON</label>
      <textarea class="body" rows="2">{"phones": ["6281234567890", "6289876543210"]}</textarea>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>

  <h3 style="font-size:14px;color:#cbd5e1;margin:18px 0 0">Kontak &amp; Grup</h3>
  <div class="ep" data-method="GET" data-path="/api/groups">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/api/groups</code></div>
    <p class="desc">Daftar grup yang diikuti.</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="GET" data-path="/api/profile-picture">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/api/profile-picture</code></div>
    <p class="desc">Ambil URL foto profil user/grup.</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Query string</label>
      <input type="text" class="query" value="jid=6281234567890&amp;preview=true">
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
  <div class="ep" data-method="GET" data-path="/api/user-info">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/api/user-info</code></div>
    <p class="desc">Info user: status, picture_id, lid, jumlah device.</p>
    <details class="try"><summary>Coba</summary>
      <label class="lbl">Query string</label>
      <input type="text" class="query" value="jid=6281234567890">
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>

  <h3 style="font-size:14px;color:#cbd5e1;margin:18px 0 0">Event</h3>
  <div class="ep" data-method="GET" data-path="/api/events">
    <div class="ep-head"><span class="method get">GET</span><code class="path">/api/events</code></div>
    <p class="desc">Buffer event terbaru (message, receipt/delivered/read, qr, logout, dll), maks 200 item.</p>
    <details class="try"><summary>Coba</summary>
      <button class="btn primary" onclick="runEndpoint(this)">Kirim</button>
      <div class="result"></div>
    </details>
  </div>
</section>

<section>
  <h2>Autentikasi</h2>
  <div class="panel">
    <p class="desc" style="margin-top:0">Jika environment <code>API_TOKEN</code> diset, semua endpoint selain <code>/</code>, <code>/health</code>, <code>/docs</code> wajib menyertakan salah satu header:</p>
    <pre>X-API-Key: rahasia-token-anda
# atau
Authorization: Bearer rahasia-token-anda</pre>
    <p class="desc">Token yang diisi di kolom atas disimpan di localStorage browser ini dan otomatis dikirim sebagai header <code>X-API-Key</code>.</p>
  </div>
</section>

</main>

<footer>
  <div>{{WATERMARK}} &mdash; dibuat oleh {{APP_AUTHOR}} dengan Go + whatsmeow &mdash; <a class="link" href="{{REPO_URL}}" target="_blank" rel="noopener">{{REPO_URL}}</a></div>
</footer>

<script>
var base = window.location.origin;
document.getElementById('baseUrl').textContent = base;

function escapeHtml(s) {
  return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

function getToken() {
  return localStorage.getItem('wa_api_token') || '';
}

function saveToken() {
  localStorage.setItem('wa_api_token', document.getElementById('apiToken').value.trim());
}

document.getElementById('apiToken').value = getToken();

async function api(method, path, body) {
  var headers = {};
  var token = getToken();
  if (token) headers['X-API-Key'] = token;
  var opts = { method: method, headers: headers };
  if (body !== undefined && body !== null && body !== '') {
    headers['Content-Type'] = 'application/json';
    opts.body = body;
  }
  var t0 = performance.now();
  var res;
  try {
    res = await fetch(base + path, opts);
  } catch (e) {
    return { ok: false, status: 0, ms: Math.round(performance.now() - t0), text: 'Gagal terhubung: ' + e.message, json: null };
  }
  var ms = Math.round(performance.now() - t0);
  var text = await res.text();
  var json = null;
  try { json = JSON.parse(text); } catch (e) {}
  return { ok: res.ok, status: res.status, ms: ms, text: text, json: json };
}

function renderResult(r) {
  var body = r.text;
  if (r.json) body = JSON.stringify(r.json, null, 2);
  if (body.length > 4000) body = body.slice(0, 4000) + '\n... (dipotong)';
  return '<div class="res-head ' + (r.ok ? 'ok' : 'bad') + '">HTTP ' + (r.status || 'ERR') + ' - ' + r.ms + ' ms</div><pre>' + escapeHtml(body) + '</pre>';
}

async function checkStatus() {
  var line = document.getElementById('statusLine');
  var box = document.getElementById('statusBox');
  var r = await api('GET', '/api/status');
  if (!r.json || r.json.status !== true) {
    line.textContent = 'Error: ' + (r.json && r.json.error ? r.json.error : r.text);
    box.innerHTML = '';
    return null;
  }
  var d = r.json.data;
  line.textContent = 'HTTP ' + r.status + ' (' + r.ms + ' ms)';
  var items = [
    ['logged_in', d.logged_in],
    ['connected', d.connected],
    ['state', d.state],
    ['jid', d.jid || '-'],
    ['push_name', d.push_name || '-'],
    ['platform', d.platform || '-'],
    ['last_error', d.last_error || '-'],
    ['uptime_secs', d.uptime_secs]
  ];
  box.innerHTML = '<div class="grid">' + items.map(function(it) {
    return '<div class="cell"><div class="k">' + it[0] + '</div><div class="v">' + escapeHtml(it[1]) + '</div></div>';
  }).join('') + '</div>';
  return d;
}

async function connectSession() {
  var r = await api('POST', '/api/connect');
  document.getElementById('statusLine').textContent = (r.json && r.json.error) ? ('Error: ' + r.json.error) : 'Connect dikirim';
  await checkStatus();
}

async function disconnectSession() {
  await api('POST', '/api/disconnect');
  await checkStatus();
}

var qrTimer = null;

async function startQR() {
  var msg = document.getElementById('qrMsg');
  var img = document.getElementById('qrImg');
  msg.textContent = 'memulai login QR...';
  img.style.display = 'none';
  var r = await api('POST', '/api/login/qr');
  if (!r.ok) {
    msg.textContent = 'Gagal: ' + (r.json && r.json.error ? r.json.error : r.text);
    return;
  }
  msg.textContent = 'QR login dimulai, memuat QR...';
  if (qrTimer) clearInterval(qrTimer);
  qrTimer = setInterval(loadQR, 3000);
  loadQR();
}

function stopQR() {
  if (qrTimer) { clearInterval(qrTimer); qrTimer = null; }
  document.getElementById('qrMsg').textContent = 'refresh QR dihentikan';
}

async function loadQR() {
  var img = document.getElementById('qrImg');
  var msg = document.getElementById('qrMsg');
  var headers = {};
  var token = getToken();
  if (token) headers['X-API-Key'] = token;
  var res;
  try {
    res = await fetch(base + '/api/qr.png?t=' + Date.now(), { headers: headers, cache: 'no-store' });
  } catch (e) {
    msg.textContent = 'Gagal terhubung: ' + e.message;
    return;
  }
  if (res.ok) {
    var blob = await res.blob();
    var url = URL.createObjectURL(blob);
    if (img.dataset.url) URL.revokeObjectURL(img.dataset.url);
    img.dataset.url = url;
    img.src = url;
    img.style.display = 'block';
    msg.textContent = 'Scan QR ini dari WhatsApp > Perangkat Tertaut > Tautkan perangkat.';
  } else {
    var text = await res.text();
    var err = text;
    try { err = JSON.parse(text).error; } catch (e) {}
    msg.textContent = 'QR belum tersedia: ' + err;
  }
  await checkStatus();
  var st;
  try {
    var sr = await fetch(base + '/api/status', { headers: token ? { 'X-API-Key': token } : {} });
    var sj = await sr.json();
    st = sj && sj.status ? sj.data : null;
  } catch (e) {}
  if (st && st.logged_in && st.connected) {
    msg.textContent = 'Perangkat berhasil tertaut. Status: connected.';
    if (qrTimer) { clearInterval(qrTimer); qrTimer = null; }
  }
}

async function sendQuick() {
  var btn = document.getElementById('quickBtn');
  var out = document.getElementById('quickResult');
  var to = document.getElementById('quickTo').value.trim();
  var message = document.getElementById('quickMsg').value;
  if (!to) { out.innerHTML = '<div class="res-head bad">Nomor tujuan wajib diisi</div>'; return; }
  if (!message) { out.innerHTML = '<div class="res-head bad">Pesan wajib diisi</div>'; return; }
  btn.disabled = true;
  var r = await api('POST', '/api/send/text', JSON.stringify({ to: to, message: message }));
  btn.disabled = false;
  out.innerHTML = renderResult(r);
}

async function runEndpoint(btn) {
  var ep = btn.closest('.ep');
  var method = ep.dataset.method;
  var path = ep.dataset.path;
  var ta = ep.querySelector('textarea.body');
  var q = ep.querySelector('input.query');
  if (q) path += '?' + q.value.trim();
  var body = null;
  if (ta) {
    body = ta.value.trim();
    if (body !== '') {
      try { JSON.parse(body); } catch (e) {
        ep.querySelector('.result').innerHTML = '<div class="res-head bad">JSON tidak valid</div><pre>' + escapeHtml(e.message) + '</pre>';
        return;
      }
    } else {
      body = null;
    }
  }
  btn.disabled = true;
  var r = await api(method, path, body);
  btn.disabled = false;
  ep.querySelector('.result').innerHTML = renderResult(r);
}

checkStatus();
</script>
</body>
</html>
`
