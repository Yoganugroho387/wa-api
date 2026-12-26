package server

// docsHTML adalah halaman dokumentasi interaktif sederhana (tanpa dependency eksternal).
const docsHTML = `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>WA API - Dokumentasi</title>
<style>
  :root { color-scheme: dark; }
  body { font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; margin: 0; background: #0f172a; color: #e2e8f0; }
  header { padding: 24px 32px; background: #1e293b; border-bottom: 1px solid #334155; }
  h1 { margin: 0 0 4px; font-size: 22px; }
  .sub { color: #94a3b8; font-size: 14px; }
  main { max-width: 980px; margin: 0 auto; padding: 24px 32px 64px; }
  section { margin-bottom: 32px; }
  h2 { font-size: 16px; text-transform: uppercase; letter-spacing: .08em; color: #38bdf8; border-bottom: 1px solid #334155; padding-bottom: 8px; }
  .ep { background: #1e293b; border: 1px solid #334155; border-radius: 10px; padding: 14px 16px; margin: 12px 0; }
  .ep-head { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .method { font-weight: 700; font-size: 12px; padding: 3px 8px; border-radius: 6px; }
  .get { background: #0ea5e9; color: #00263b; }
  .post { background: #22c55e; color: #00260f; }
  .del { background: #ef4444; color: #fff; }
  code.path { font-size: 14px; font-weight: 600; }
  .desc { color: #94a3b8; font-size: 13px; margin: 6px 0 0; }
  pre { background: #0b1220; border: 1px solid #1e293b; border-radius: 8px; padding: 10px 12px; overflow-x: auto; font-size: 12.5px; color: #cbd5e1; margin: 8px 0 0; }
  .auth { font-size: 12px; color: #f59e0b; margin-top: 4px; }
</style>
</head>
<body>
<header>
  <h1>WA API <span class="sub">(whatsmeow)</span></h1>
  <div class="sub">Base URL: <code>http://localhost:8080</code> &mdash; Format response: <code>{"status": true, "data": ...}</code> / <code>{"status": false, "error": "..."}</code></div>
</header>
<main>

<section>
  <h2>Info</h2>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/</code></div><p class="desc">Info aplikasi dan versi.</p></div>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/health</code></div><p class="desc">Cek apakah server hidup.</p></div>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/docs</code></div><p class="desc">Halaman dokumentasi ini.</p></div>
</section>

<section>
  <h2>Sesi / Login</h2>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/api/status</code></div><p class="desc">Status sesi: logged_in, connected, state, jid, push_name, platform, last_error, uptime_secs.</p></div>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/connect</code></div><p class="desc">Connect ulang ke WhatsApp memakai sesi yang sudah tersimpan.</p></div>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/disconnect</code></div><p class="desc">Putuskan koneksi tanpa logout (sesi tetap tersimpan).</p></div>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/login/qr</code></div><p class="desc">Mulai proses login QR. Setelah ini ambil QR lewat <code>GET /api/qr</code> atau <code>GET /api/qr.png</code>.</p><div class="auth">Butuh API token (jika API_TOKEN diset)</div></div>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/api/qr</code></div><p class="desc">Ambil QR terakhir (string + data URL PNG base64).</p><pre>{"status":true,"data":{"event":"code","code":"2@...","qr_image":"data:image/png;base64,..."}}</pre></div>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/api/qr.png</code></div><p class="desc">Gambar QR dalam format PNG (bisa langsung dibuka di browser / &lt;img src&gt;).</p></div>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/login/pair</code></div><p class="desc">Login dengan kode pairing 8 digit (tanpa scan QR).</p><pre>{"phone": "6281234567890"}</pre></div>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/logout</code></div><p class="desc">Logout / hapus perangkat tertaut dari WhatsApp.</p></div>
</section>

<section>
  <h2>Pesan</h2>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/send/text</code></div><p class="desc">Kirim pesan teks ke nomor atau JID.</p><pre>{"to": "6281234567890", "message": "Halo dari WA API"}</pre></div>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/send/image</code></div><p class="desc">Kirim gambar dari URL dengan caption opsional.</p><pre>{"to": "6281234567890", "image_url": "https://example.com/foto.jpg", "caption": "Foto"}</pre></div>
  <div class="ep"><div class="ep-head"><span class="method post">POST</span><code class="path">/api/check</code></div><p class="desc">Cek apakah nomor-nomor terdaftar di WhatsApp.</p><pre>{"phones": ["6281234567890", "6289876543210"]}</pre></div>
</section>

<section>
  <h2>Kontak &amp; Grup</h2>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/api/groups</code></div><p class="desc">Daftar grup yang diikuti.</p></div>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/api/profile-picture?jid=6281234567890&preview=true</code></div><p class="desc">Ambil URL foto profil user/grup.</p></div>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/api/user-info?jid=6281234567890</code></div><p class="desc">Info user: status, picture_id, lid, jumlah device.</p></div>
</section>

<section>
  <h2>Event</h2>
  <div class="ep"><div class="ep-head"><span class="method get">GET</span><code class="path">/api/events</code></div><p class="desc">Buffer event terbaru (message, qr, logout, dll), maks 200 item.</p></div>
</section>

<section>
  <h2>Autentikasi</h2>
  <div class="ep"><p class="desc">Jika environment <code>API_TOKEN</code> diset, semua endpoint selain <code>/</code>, <code>/health</code>, <code>/docs</code> wajib menyertakan salah satu header:</p><pre>X-API-Key: rahasia-token-anda
# atau
Authorization: Bearer rahasia-token-anda</pre></div>
</section>

</main>
</body>
</html>
`
