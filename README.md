<p align="center">
  <img src="logo.svg" alt="WA API by Yoganugroho387" width="640">
</p>

# WA API

HTTP API WhatsApp berbasis Go dan library [whatsmeow](https://github.com/tulir/whatsmeow).
Semua operasi utama WhatsApp tersedia lewat REST: login QR / pairing code, kirim dan terima pesan, media, stiker, poll, pesan sementara, manajemen grup dan komunitas, privasi dan akun, blocklist, presence, panggilan masuk, history sync, appstate, dan webhook event real-time.

Repository: https://github.com/Yoganugroho387/wa-api

---

## Tampilan Dashboard

Dashboard web mandiri di `/dashboard`: login username & password dari environment, tampilan SaaS, dan tetap mendukung multi akun WhatsApp dalam satu server.

| Ringkasan | Chat |
| --- | --- |
| ![Dashboard - Ringkasan](docs/screenshots/dashboard-ringkasan.png) | ![Dashboard - Chat](docs/screenshots/dashboard-chat.png) |

| Kirim pesan | Akun WhatsApp |
| --- | --- |
| ![Dashboard - Kirim pesan](docs/screenshots/dashboard-kirim.png) | ![Dashboard - Akun WhatsApp](docs/screenshots/dashboard-akun.png) |

<p align="center">
  <img src="docs/screenshots/dashboard-login.png" alt="Dashboard - Login" width="620">
</p>

<p align="center">
  <img src="docs/screenshots/dashboard-mobile.png" alt="Dashboard - tampilan mobile" width="300">
</p>

---

## Daftar Isi

- [Tampilan Dashboard](#tampilan-dashboard)
- [Fitur](#fitur)
- [Menjalankan](#menjalankan)
- [Konfigurasi](#konfigurasi)
- [Cara Login](#cara-login)
- [Format Response](#format-response)
- [Daftar Endpoint](#daftar-endpoint)
  - [Info](#info)
  - [Multi Akun](#multi-akun)
  - [Sesi dan Login](#sesi-dan-login)
  - [Pesan](#pesan)
  - [Aksi Pesan](#aksi-pesan)
  - [Kontak dan Grup](#kontak-dan-grup)
  - [Manajemen Grup](#manajemen-grup)
  - [Grup Lanjutan dan Komunitas](#grup-lanjutan-dan-komunitas)
  - [Akun Lanjutan dan Privasi](#akun-lanjutan-dan-privasi)
  - [Blocklist](#blocklist)
  - [Panggilan dan Presence Masuk](#panggilan-dan-presence-masuk)
  - [Media Masuk dan Inbox](#media-masuk-dan-inbox)
  - [Infrastruktur dan Koneksi](#infrastruktur-dan-koneksi)
  - [Event dan Webhook](#event-dan-webhook)
  - [Antrean dan Riwayat Pesan](#antrean-dan-riwayat-pesan)
  - [Audit Log](#audit-log)
- [Event Masuk](#event-masuk)
- [Webhook Event](#webhook-event)
- [Watermark / Branding](#watermark--branding)
- [Contoh Request](#contoh-request)
- [Contoh Request PowerShell](#contoh-request-powershell)
- [Struktur Project](#struktur-project)
- [Test](#test)
- [Keamanan](#keamanan)

---

## Fitur

**Pesan keluar**
- Teks, gambar, media (image / video / audio / document), stiker WebP, poll dan suara poll
- Reply (quote), kirim massal (bulk), link preview kustom
- Pesan sementara (disappearing message) per chat dan default akun
- Aksi pesan: reaction, hapus (revoke), edit, lokasi, kontak (vCard), read receipt, status mengetik, presence online/offline
- Reaction terenkripsi dan komentar terenkripsi
- Antrean async: pesan pending dilanjutkan otomatis setelah restart, pesan gagal bisa dikirim ulang
- Riwayat pesan keluar di SQLite (status, receipt, filter, pagination)

**Pesan masuk**
- Parsing lengkap pesan masuk: teks, media, stiker, poll, poll vote, reaction, edit, view-once, ephemeral, lokasi, kontak, group invite, dan lainnya
- Inbox tersimpan di tabel `inbox_messages` (protobuf asli + metadata), bisa dicari, difilter, dihapus
- Unduh media masuk kapan saja dari inbox (termasuk ke file di server), unduh via `proto_base64`, unduh thumbnail, unduh via direct path
- Hapus media di server WhatsApp dan kirim ulang media retry receipt
- Semua event whatsmeow diteruskan ke buffer `/api/events` dan webhook (pesan, receipt, panggilan, presence, grup, privasi, blocklist, history sync, newsletter, appstate, connection, dll)

**Akun dan grup**
- Login QR, pairing code (lewat dashboard `/dashboard` atau API)
- Multi akun WhatsApp dengan header `X-Account` atau query `?account=`
- Koneksi via proxy HTTP/HTTPS/SOCKS5 (env `PROXY_URL` atau `POST /api/proxy`)
- Manajemen grup: buat, info, peserta, nama, topik, deskripsi, pengaturan, foto, invite link, join via link / invite, keluar, join request, approval mode, member add mode
- Komunitas / sub-grup: sub-groups, linked participants, link / unlink
- Profil: foto profil, info user, QR kontak, profil bisnis, link bisnis, detail order, daftar perangkat, daftar bot dan profil bot
- Privasi: ambil / ubah pengaturan privasi, privasi status, set status (text / emoji)
- Push notification: konfigurasi server, daftar FCM / web push
- Blocklist: ambil, blokir, buka blokir
- History sync dan appstate sync
- Sticker pack, mode pasif, reset koneksi, versi WhatsApp terbaru

**Operasional**
- Web dashboard mandiri di `/dashboard` (HTML+CSS+JS di-embed ke binary, tanpa build frontend, desain hijau modern dan responsif mobile): login username & password dari env, ringkasan status, login WhatsApp QR/pairing, menu Chat (semua percakapan pribadi & grup seperti WhatsApp, info grup + anggota, kirim pesan), kirim teks/media/poll, inbox, grup, event & webhook, antrean & riwayat, multi akun, audit log
- Webhook event real-time dengan signature HMAC SHA-256, filter event, retry otomatis, riwayat dead-letter, kirim ulang
- Audit log akses API di tabel `audit_logs`
- Dokumentasi interaktif Swagger UI di `/docs` (spec OpenAPI 3.0 di `/openapi.json`, aset di-embed)
- Autentikasi `API_TOKEN` atau multiple API key dengan role (`API_KEYS`: admin / sender / readonly)
- Rate limit per menit dan batas ukuran body
- Graceful shutdown, SQLite tanpa CGO (tidak butuh GCC)
- Dockerfile, docker-compose, GitHub Actions CI

---

## Menjalankan

Butuh Go 1.26 atau lebih baru.

```bash
go mod tidy
go run .
```

Atau build binary terlebih dahulu:

```bash
go build -o wa-api.exe .
./wa-api.exe
```

Server berjalan di `http://localhost:8080`. Salin `.env.example` menjadi `.env` (atau set environment variable langsung) bila perlu mengubah konfigurasi.

### Docker

```bash
docker compose up -d --build
```

Atau manual:

```bash
docker build -t wa-api .
docker run -d --name wa-api -p 8080:8080 -v wa-data:/app/data wa-api
```

Data sesi WhatsApp tersimpan di volume `/app/data` (database `/app/data/wa.db`). Buka `http://localhost:8080/dashboard` untuk login ke dashboard lalu hubungkan WhatsApp.

### CI

Folder `.github/workflows/` berisi:
- `ci.yml`: cek `gofmt`, `go vet`, `go test`, dan `go build` untuk setiap push ke `main` dan pull request.
- `docker.yml`: build image Docker dan cek container start + `/health`.

---

## Konfigurasi

| Variable | Default | Deskripsi |
|----------|---------|------------|
| `PORT` | `8080` | Port HTTP server |
| `DB_PATH` | `data/wa.db` | Lokasi database SQLite |
| `API_TOKEN` | kosong | Jika diisi, endpoint wajib header `X-API-Key` atau `Authorization: Bearer <token>` |
| `API_KEYS` | kosong | Multiple API key dengan role, format `nama:token:role,nama2:token2:role2`. Role: `admin` (semua akses), `sender` (semua akses kirim), `readonly` (hanya GET/HEAD/OPTIONS). Bisa dipakai bersamaan dengan `API_TOKEN` (selalu admin) |
| `MAX_BODY_MB` | `32` | Batas ukuran body request dalam MB (response 413 bila melebihi) |
| `RATE_LIMIT_PER_MIN` | `0` | Batas request per menit per token/IP. `0` / kosong = nonaktif. Response 429 + header `Retry-After` |
| `APP_NAME` | `WA API` | Nama aplikasi untuk branding |
| `APP_AUTHOR` | `Yoganugroho387` | Nama pembuat untuk watermark |
| `REPO_URL` | `https://github.com/Yoganugroho387/wa-api` | Link repository di `/` dan `/docs` |
| `MESSAGE_WATERMARK` | `Dikirim via WA API by Yoganugroho387` | Footer otomatis di akhir pesan WhatsApp. Isi `off`/`none`/`0`/`false` untuk mematikan, atau teks lain untuk kustom |
| `WEBHOOK_URL` | kosong | URL tujuan webhook event. Kosong = webhook nonaktif |
| `WEBHOOK_SECRET` | kosong | Secret untuk signature `X-WA-Signature: sha256=<hex>`. Kosong = tanpa signature |
| `WEBHOOK_EVENTS` | kosong (semua) | Filter tipe event webhook, pisah koma (mis. `message,receipt`). Kosong atau `*` = semua event |
| `AUDIT_LOG` | `true` | Catat akses API ke tabel `audit_logs`. Isi `off`/`false`/`0`/`no` untuk menonaktifkan |
| `AUDIT_MAX_ROWS` | `5000` | Jumlah maksimal baris audit log (baris lama dipangkas otomatis). `0` = tanpa pemangkasan |
| `DASHBOARD_USERNAME` | `admin` | Username login web dashboard `/dashboard` |
| `DASHBOARD_PASSWORD` | kosong | Password login web dashboard `/dashboard`. Wajib diisi agar login dashboard aktif |
| `PROXY_URL` | kosong | Proxy koneksi WhatsApp (`http://`, `https://`, atau `socks5://`). Kosong = tanpa proxy. Bisa diubah runtime lewat `POST /api/proxy` |
| `PROXY_NO_WEBSOCKET` | `false` | Proxy hanya untuk koneksi non-websocket (`1`/`true`/`yes`/`on`) |
| `PROXY_ONLY_LOGIN` | `false` | Proxy hanya dipakai saat login |
| `PROXY_NO_MEDIA` | `false` | Media tidak melewati proxy |

Contoh lengkap ada di `.env.example`. Server juga membaca file `.env` di direktori kerja bila ada (tanpa menimpa environment yang sudah diset).

---

## Cara Login

Cara paling mudah: buka `http://localhost:8080/dashboard` lalu masuk dengan username & password dari env (`DASHBOARD_USERNAME` / `DASHBOARD_PASSWORD`). Semua login WhatsApp (QR / pairing code) dilakukan dari menu **Ringkasan** di dashboard. Alamat lama `/login` tidak lagi menampilkan halaman login publik dan otomatis dialihkan ke `/dashboard`, sehingga tidak ada halaman publik yang bisa memicu QR, pairing, atau logout.

### Web Dashboard (`/dashboard`)

Dashboard web mandiri untuk mengelola WA API tanpa alat tambahan. Aset HTML/CSS/JS di-embed ke binary dan halaman bersifat publik; login memakai **username & password dari environment** (`DASHBOARD_USERNAME`, default `admin`; `DASHBOARD_PASSWORD`, wajib diisi). Jika berhasil, server mengirim cookie sesi HttpOnly `wa_dash_session` (berlaku 12 jam) yang dipakai untuk memanggil API sebagai admin - token API tidak pernah disimpan di browser. Halaman yang tersedia:

- **Ringkasan** - status sesi, aksi connect / disconnect / reset koneksi / logout WhatsApp, dan login QR atau pairing code (QR kedaluwarsa otomatis disegarkan, tombol batalkan, pesan error jelas, nomor lokal `0812...` otomatis dinormalisasi ke `62812...`)
- **Chat** - daftar semua chat pribadi dan grup seperti WhatsApp (pesan terakhir, waktu, belum dibaca, sematan, filter Semua/Grup/Pribadi, pencarian), buka percakapan, kirim pesan, info grup beserta anggota, mulai chat baru dari nomor
- **Kirim pesan** - kirim teks (langsung atau lewat antrean async), media dari URL, dan poll
- **Inbox** - cari, filter tipe, detail pesan masuk, unduh media, hapus
- **Grup** - daftar grup, detail, dan link undangan
- **Event & webhook** - status webhook, event terbaru (auto refresh), riwayat pengiriman, retry dead-letter
- **Antrean & riwayat** - status antrean async, retry pesan gagal, riwayat pesan keluar
- **Akun** - tambah / pilih / hapus akun WhatsApp, connect / disconnect / logout per akun
- **Audit log** - filter akses API, hapus log

Tampilan dashboard memakai nuansa hijau dengan sidebar putih, kartu statistik membulat (satu kartu hijau sebagai sorotan), tipografi tegas, dan layout mobile-first: sidebar menjadi drawer, kartu statistik 2 kolom, tabel berubah menjadi kartu, serta navigasi bawah.

### Login QR

```bash
curl -X POST http://localhost:8080/api/login/qr
```

Ambil QR:
- Buka `http://localhost:8080/api/qr.png` di browser, atau
- `curl http://localhost:8080/api/qr`

Scan dari WhatsApp > Perangkat Tertaut > Tautkan Perangkat.
Cek status dengan `GET /api/status` sampai `state` bernilai `connected`.

### Login Pairing Code

```bash
curl -X POST http://localhost:8080/api/login/pair \
  -H "Content-Type: application/json" \
  -d '{"phone":"6281234567890"}'
```

Kode 8 digit ada di response. Masukkan di WhatsApp > Perangkat Tertaut > Tautkan dengan nomor telepon.

---

## Format Response

Semua endpoint JSON mengikuti format berikut:

```json
{"status": true, "data": {}}
{"status": false, "error": "pesan error"}
```

Kode status HTTP:

| Kode | Arti |
|------|------|
| `200` | Berhasil |
| `400` | Input tidak valid / error dari WhatsApp |
| `401` | Token API salah atau tidak dikirim |
| `403` | Role tidak mengizinkan (mis. `readonly` untuk POST) |
| `404` | Data tidak ditemukan (akun, pesan, inbox, log, webhook delivery) |
| `409` | Belum login ke WhatsApp atau sudah login |
| `413` | Body request melebihi `MAX_BODY_MB` |
| `429` | Melebihi `RATE_LIMIT_PER_MIN` |

---

## Daftar Endpoint

### Info

| Method | Endpoint | Deskripsi |
|--------|----------|------------|
| GET | `/` | Info aplikasi, versi, dan daftar fitur |
| GET | `/health` | Cek server hidup |
| GET | `/docs` | Dokumentasi Swagger UI |
| GET | `/dashboard` | Web dashboard: login username/password dari env, status, kirim pesan, inbox, grup, event/webhook, antrean, akun, audit log |
| GET | `/openapi.json` | Spesifikasi OpenAPI 3.0 (JSON) |
| GET | `/login` | Dialihkan (302) ke `/dashboard`; halaman login WhatsApp publik sudah tidak disediakan |

### Login Dashboard Web

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|-----------|
| GET | `/api/dashboard/session` | - | Cek sesi login dashboard (`authenticated`, `user`, `configured`) |
| POST | `/api/dashboard/login` | `{"username":"admin","password":"..."}` | Login dashboard (kredensial dari env `DASHBOARD_USERNAME` / `DASHBOARD_PASSWORD`), set cookie `wa_dash_session` |
| POST | `/api/dashboard/logout` | - | Logout dashboard, hapus sesi & cookie |

### Multi Akun

Semua endpoint API menerima pilihan akun lewat header `X-Account: <nama>` atau query `?account=<nama>`. Tanpa keduanya, dipakai akun `default`. Akun yang tidak ada dibalas `404`.

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|------------|
| GET | `/api/accounts` | - | Daftar akun WhatsApp yang aktif beserta statusnya |
| POST | `/api/accounts` | `{"name":"cs"}` | Tambah akun baru (huruf kecil, angka, `-`, `_`, maks 32 karakter) |
| DELETE | `/api/accounts/{name}` | - | Tutup dan hapus akun non-default dari daftar aktif (file database di disk tetap ada) |

Database akun `default` ada di `DB_PATH`; akun lain di `accounts/<nama>/` di folder yang sama dengan `DB_PATH` dan ditemukan otomatis saat server start.

### Sesi dan Login

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|------------|
| GET | `/api/status` | - | Status sesi (login, connected, state, jid, lid, push name, platform, proxy, uptime, dll) |
| POST | `/api/connect` | - | Connect ulang dengan sesi tersimpan |
| POST | `/api/disconnect` | - | Putus koneksi tanpa logout |
| POST | `/api/login/qr` | - | Mulai login QR |
| GET | `/api/qr` | - | QR terakhir (string dan PNG base64) |
| GET | `/api/qr.png` | - | Gambar QR format PNG |
| POST | `/api/login/pair` | `{"phone":"6281234567890"}` | Minta kode pairing (format lokal `0812...` otomatis dinormalisasi ke `62812...`) |
| POST | `/api/logout` | - | Logout dan hapus perangkat tertaut |

### Pesan

`to` bisa berupa nomor (`6281234567890`), JID user (`...@s.whatsapp.net`), atau JID grup (`...@g.us`).

Field opsional untuk membalas (reply) pesan di `send/text`, `send/image`, `send/media`, `send/sticker`, `send/poll`:

| Field | Deskripsi |
|-------|-----------|
| `reply_to` | ID pesan yang dikutip (field `id` dari response kirim) |
| `reply_text` | Teks pesan yang dikutip (opsional, untuk tampilan) |
| `reply_participant` | JID pengirim pesan yang dikutip (wajib untuk grup) |

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|-----------|
| POST | `/api/send/text` | `{"to":"6281234567890","message":"Halo"}` | Kirim pesan teks |
| POST | `/api/send/image` | `{"to":"6281234567890","image_url":"https://.../foto.jpg","caption":"Foto"}` atau `image_base64` | Kirim gambar (URL atau base64) |
| POST | `/api/send/media` | `{"to":"6281234567890","type":"document","url":"https://.../laporan.pdf","filename":"laporan.pdf","caption":"Laporan"}` | Kirim media: `type` = `image` / `video` / `audio` / `document`, sumber `url` atau `base64` |
| POST | `/api/send/video` | `{"to":"62812...","url":"https://.../video.mp4","caption":"Video"}` | Alias kirim video (`url`/`video_url` atau `base64`/`video_base64`) |
| POST | `/api/send/audio` | `{"to":"62812...","url":"https://.../suara.mp3"}` | Alias kirim audio (`url`/`audio_url` atau `base64`/`audio_base64`) |
| POST | `/api/send/document` | `{"to":"62812...","url":"https://.../laporan.pdf","filename":"laporan.pdf"}` | Alias kirim dokumen (`url`/`document_url` atau `base64`/`document_base64`) |
| POST | `/api/send/sticker` | `{"to":"62812...","url":"https://.../stiker.webp"}` atau `base64` / `sticker_base64` / `sticker_url` | Kirim stiker WebP. Dimensi dibaca otomatis dari header WebP (VP8/VP8L/VP8X), default 512x512 |
| POST | `/api/send/poll` | `{"to":"62812...","name":"Pilih?","options":["A","B"],"selectable_count":1}` | Kirim poll (min 2 opsi, `question` bisa dipakai sebagai alias `name`) |
| POST | `/api/send/poll-vote` | `{"to":"62812...","poll_id":"3EB0...","options":["A"],"poll_sender":"62812...","timestamp":"2026-12-27T10:00:00+07:00"}` | Kirim suara poll untuk pesan poll tertentu |
| POST | `/api/send/disappearing` | `{"to":"62812...","timer":"7d"}` | Timer pesan sementara satu chat: `0`/`off`, `1d`, `7d`, `90d`, `24h`, `3600s`, kosong = 7 hari |
| POST | `/api/send/disappearing/default` | `{"timer":"1d"}` | Timer pesan sementara default akun |
| POST | `/api/send/link-preview` | `{"to":"62812...","message":"Cek https://example.com","url":"https://example.com","title":"Contoh","description":"Deskripsi"}` | Kirim teks dengan preview tautan kustom |
| POST | `/api/send/bulk` | `{"to":["62812...","62813..."],"message":"Halo","delay_ms":1500}` | Kirim massal, maks 100 tujuan, jeda default 1500 ms. Bisa juga `items` berisi `to`, `message`, `type`, `url`, `base64`, `caption`, `filename`, `mime_type`, `reply_to`, `reply_text`, `reply_participant` per tujuan |
| POST | `/api/check` | `{"phones":["6281234567890"]}` | Cek nomor di WhatsApp |

### Aksi Pesan

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|-----------|
| POST | `/api/send/reaction` | `{"to":"62812...","message_id":"3EB0...","emoji":"👍"}` | Reaction emoji (`emoji:""` = hapus reaksi). `sender` opsional untuk pesan orang lain di grup |
| POST | `/api/send/encrypted-reaction` | `{"chat":"62812...","message_id":"3EB0...","emoji":"👍","sender":"opsional","is_from_me":false}` | Kirim reaction terenkripsi ke pesan root tertentu |
| POST | `/api/send/comment` | `{"chat":"62812...","message_id":"3EB0...","text":"Komentar","sender":"opsional","is_from_me":false}` | Kirim komentar terenkripsi ke pesan root tertentu |
| POST | `/api/send/delete` | `{"to":"62812...","message_id":"3EB0..."}` | Hapus (revoke) pesan sendiri; admin grup bisa isi `sender` untuk hapus pesan orang lain |
| POST | `/api/send/edit` | `{"to":"62812...","message_id":"3EB0...","message":"Isi baru"}` | Edit pesan teks yang sudah dikirim sendiri |
| POST | `/api/send/location` | `{"to":"62812...","latitude":-6.2088,"longitude":106.8456,"name":"Monas","address":"Jakarta"}` | Kirim lokasi |
| POST | `/api/send/contact` | `{"to":"62812...","display_name":"Budi","phone":"6289876543210"}` | Kirim kontak (vCard dibuat otomatis; bisa juga isi `vcard` mentah) |
| POST | `/api/send/read` | `{"to":"62812...","message_ids":["3EB0..."]}` | Kirim read receipt (sudah dibaca); bisa juga `message_id` tunggal |
| POST | `/api/send/typing` | `{"to":"62812...","state":"composing"}` | Status mengetik: `composing` / `composing_audio` / `paused` |
| POST | `/api/send/presence` | `{"online":true}` | Presence perangkat sendiri: `online` true/false atau `state` `available`/`unavailable` |
| POST | `/api/send/receipt` | `{"message_id":"3EB0...","type":"read"}` | Kirim receipt protokol manual: `delivered` / `read` / `played` / `sender` |
| POST | `/api/receipt/force-active` | `{"active":true}` | Aktifkan / nonaktifkan pengiriman delivery receipt aktif |
| POST | `/api/decrypt/event` | `{"chat":"62812...","message_id":"3EB0...","proto_base64":"...","type":"reaction"}` | Dekripsi reaction / comment / secret encrypted dari protobuf `waE2E.Message` base64 |

### Kontak dan Grup

| Method | Endpoint | Query | Deskripsi |
|--------|----------|-------|------------|
| GET | `/api/groups` | - | Daftar grup |
| GET | `/api/groups/info` | `jid=120363...@g.us` | Detail grup + daftar peserta |
| GET | `/api/profile-picture` | `jid=62812...&preview=true` | URL foto profil |
| GET | `/api/user-info` | `jid=62812...` | Info user |
| GET | `/api/devices` | `jid=62812...` | Daftar perangkat (device JID) milik pengguna |

### Manajemen Grup

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|-----------|
| POST | `/api/groups/create` | `{"name":"Grup Baru","participants":["62812...","62813..."]}` | Buat grup baru (nama maks 25 karakter) |
| POST | `/api/groups/participants` | `{"jid":"120363...@g.us","action":"add","participants":["62812..."]}` | Ubah peserta: `action` = `add` / `remove` / `promote` / `demote` |
| POST | `/api/groups/name` | `{"jid":"120363...@g.us","name":"Nama Baru"}` | Ubah nama grup |
| POST | `/api/groups/topic` | `{"jid":"120363...@g.us","topic":"Deskripsi"}` | Ubah topik/deskripsi singkat grup |
| POST | `/api/groups/description` | `{"jid":"120363...@g.us","description":"Deskripsi panjang"}` | Ubah deskripsi grup |
| POST | `/api/groups/settings` | `{"jid":"120363...@g.us","is_locked":true,"is_announce":false}` | Ubah pengaturan grup (is_locked / is_announce) |
| POST | `/api/groups/photo` | `{"jid":"120363...@g.us","url":"https://.../logo.png"}` | Ubah foto grup (`url` atau `base64`; kosongkan keduanya untuk hapus) |
| POST | `/api/groups/invite-link` | `{"jid":"120363...@g.us","reset":false}` | Ambil / reset link undangan grup |
| POST | `/api/groups/join` | `{"link":"https://chat.whatsapp.com/..."}` | Join grup lewat link undangan |
| POST | `/api/groups/leave` | `{"jid":"120363...@g.us"}` | Keluar dari grup |
| GET | `/api/groups/requests` | query `jid=120363...@g.us` | Daftar permintaan join grup yang menunggu persetujuan |
| POST | `/api/groups/requests` | `{"jid":"120363...@g.us","action":"approve","participants":["62812..."]}` | Setujui / tolak permintaan join (`action`: `approve` / `reject`) |
| POST | `/api/groups/approval-mode` | `{"jid":"120363...@g.us","enabled":true}` | Aktifkan / nonaktifkan mode persetujuan join grup |

### Grup Lanjutan dan Komunitas

| Method | Endpoint | Body / Query | Deskripsi |
|--------|----------|---------------|-----------|
| POST | `/api/groups/member-add-mode` | `{"jid":"120363...@g.us","mode":"admin"}` | Siapa yang boleh menambah anggota: `admin` / `all` |
| GET | `/api/groups/info-from-link` | query `link=https://chat.whatsapp.com/...` | Info grup dari link / kode undangan |
| POST | `/api/groups/info-from-invite` | `{"jid":"...@g.us","inviter":"62812...","code":"...","expiration":0}` | Info grup dari pesan undangan grup |
| POST | `/api/groups/join-invite` | `{"jid":"...@g.us","inviter":"62812...","code":"...","expiration":0}` | Join grup memakai pesan undangan grup |
| GET | `/api/groups/sub-groups` | query `jid=<komunitas>@g.us` | Daftar sub-grup dari sebuah komunitas |
| GET | `/api/groups/linked-participants` | query `jid=<komunitas>@g.us` | Daftar peserta seluruh grup yang terhubung ke komunitas |
| POST | `/api/groups/link` | `{"parent":"...@g.us","child":"...@g.us"}` | Tautkan sub-grup ke komunitas induk |
| POST | `/api/groups/unlink` | `{"parent":"...@g.us","child":"...@g.us"}` | Lepas tautan sub-grup dari komunitas induk |

### Akun Lanjutan dan Privasi

| Method | Endpoint | Body / Query | Deskripsi |
|--------|----------|---------------|-----------|
| GET | `/api/privacy` | query `refresh=true` (opsional) | Ambil pengaturan privasi akun (`last_seen`, `profile`, `status`, `read_receipts`, `call_add`, `online`, `messages`, `group_add`, `defense`, `stickers`) |
| POST | `/api/privacy` | `{"name":"last_seen","value":"all"}` | Ubah satu pengaturan privasi. Nilai umum: `all`, `contacts`, `contact_allowlist`, `contact_blacklist`, `match_last_seen`, `known`, `none`, `on_standard`, `off` |
| GET | `/api/status-privacy` | - | Daftar pengaturan privasi status (siapa yang bisa melihat) |
| POST | `/api/status-message` | `{"text":"Halo semua","emoji":"😀","duration":86400}` | Set status WhatsApp (text dan/atau emoji, durasi detik opsional) |
| GET | `/api/contact-qr` | query `revoke=true` (opsional) | Ambil / reset link QR kontak akun ini |
| POST | `/api/contact-qr/resolve` | `{"code":"..."}` atau `{"link":"..."}` | Baca link QR kontak menjadi JID tujuan |
| GET | `/api/business/profile` | query `jid=62812...` | Profil bisnis untuk JID tertentu |
| POST | `/api/business/resolve-link` | `{"code":"..."}` atau `{"link":"..."}` | Baca link bisnis (`wa.me/message/...`) menjadi tujuan |
| POST | `/api/orders/details` | `{"order_id":"...","token":"..."}` | Detail pesanan beserta produk dan harga |
| GET | `/api/bots` | - | Daftar bot WhatsApp (Meta AI / bot) |
| GET | `/api/bots/profiles` | - | Profil detail daftar bot |
| GET | `/api/push/config` | - | Konfigurasi push notification dari server |
| POST | `/api/push/register` | `{"type":"fcm","token":"..."}` atau `{"type":"web","endpoint":"...","auth":"...","p256dh":"..."}` | Daftarkan push notification |
| GET | `/api/status` | - | Status sesi termasuk `proxy` yang terpasang |

### Blocklist

| Method | Endpoint | Body / Query | Deskripsi |
|--------|----------|---------------|-----------|
| GET | `/api/blocklist` | query `dhash` (opsional) | Daftar kontak yang diblokir |
| POST | `/api/blocklist` | `{"jid":"62812...","action":"block","dhash":"opsional"}` | Blokir / buka blokir (`action`: `block` / `unblock`) |

### Panggilan dan Presence Masuk

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|-----------|
| POST | `/api/call/reject` | `{"from":"62812...","call_id":"CALL..."}` | Tolak panggilan masuk |
| POST | `/api/presence/subscribe` | `{"jid":"62812..."}` | Berlangganan update presence (event `presence` / `chat_presence`) |

### Media Masuk dan Inbox

Setiap pesan masuk otomatis disimpan ke tabel `inbox_messages` (metadata + protobuf `waE2E.Message` asli base64) sehingga media bisa diunduh belakangan.

| Method | Endpoint | Body / Query | Deskripsi |
|--------|----------|---------------|-----------|
| GET | `/api/inbox` | query `limit`, `offset`, `chat`, `type`, `q` | Daftar pesan masuk (terbaru dulu) beserta `total` |
| GET | `/api/chats` | query `q`, `limit` | Daftar chat pribadi + grup seperti WhatsApp (pesan terakhir, waktu, unread, pinned, archived) |
| GET | `/api/chats/messages` | query `chat=<JID>`, `limit` | Pesan dalam satu chat urut lama ke baru (gabungan masuk & keluar) |
| GET | `/api/chats/info` | query `chat=<JID>` | Info chat; untuk grup berisi detail grup + daftar anggota |
| POST | `/api/chats/read` | `{"chat":"62812...@s.whatsapp.net"}` | Tandai chat sudah dibaca (`unread` = 0) |
| GET | `/api/inbox/{id}` | `id` = `seq` atau `message_id` | Detail satu pesan masuk termasuk `proto` base64 |
| DELETE | `/api/inbox/{id}` | `id` = `seq` atau `message_id` | Hapus satu pesan masuk dari inbox |
| POST | `/api/inbox/{id}/download` | query `type`, `to_file=true`, `path=...`, `thumbnail=true` | Unduh media pesan masuk (base64 atau simpan ke file di server) |
| POST | `/api/media/download` | `{"id":"seq atau message_id","type":"image","to_file":false,"path":""}` | Unduh media dari inbox (`id`) atau dari `proto_base64` (`{"proto_base64":"...","thumbnail":true}` untuk thumbnail extended text) |
| POST | `/api/media/download-path` | `{"direct_path":"..."}` | Unduh media hanya dengan `direct_path` |
| POST | `/api/media/delete` | `{"media_type":"image","direct_path":"...","file_enc_sha256":"...","enc_handle":"..."}` | Hapus media di server WhatsApp |
| POST | `/api/media/retry` | `{"chat":"62812...","sender":"62812...","message_id":"3EB0...","is_from_me":false,"media_key":"base64..."}` | Kirim ulang media retry receipt |

Tipe media yang dikenali: `image`, `video`, `audio`, `document`, `sticker` (kosong = deteksi otomatis dari protobuf).

### Infrastruktur dan Koneksi

| Method | Endpoint | Body / Query | Deskripsi |
|--------|----------|---------------|-----------|
| POST | `/api/history/sync` | `{"count":50,"chat_jid":"opsional","message_id":"opsional","sender":"opsional","is_from_me":false,"timestamp":"opsional"}` | Minta history sync dari perangkat utama (count maks 100) |
| POST | `/api/appstate/fetch` | `{"name":"regular","full_sync":false,"only_if_not_synced":false}` | Sinkronisasi app state. `name`: `critical_block` / `critical_unblock_low` / `regular_low` / `regular_high` / `regular` |
| POST | `/api/appstate/not-dirty` | `{"clean_type":"regular_low","timestamp":"opsional"}` | Bersihkan flag dirty app state |
| GET | `/api/sticker-pack` | query `pack_id=...` | Ambil paket stiker beserta daftar stikernya |
| GET | `/api/proxy` | - | Alamat proxy yang terpasang |
| POST | `/api/proxy` | `{"proxy":"socks5://127.0.0.1:1080","no_websocket":false,"only_login":false,"no_media":false}` | Ubah proxy saat runtime (kosong = hapus proxy) |
| POST | `/api/passive` | `{"passive":true}` | Mode pasif (tidak menerima pesan, tetap tersambung) |
| POST | `/api/connection/reset` | - | Reset koneksi (putus lalu sambung ulang otomatis) |
| GET | `/api/latest-version` | query `apply=true` (opsional) | Versi WhatsApp Web terbaru; `apply=true` langsung memasangnya |

### Event dan Webhook

| Method | Endpoint | Deskripsi |
|--------|----------|------------|
| GET | `/api/events` | Event terbaru dari buffer, maksimal 200 item (semua tipe event whatsmeow) |
| GET | `/api/webhook` | Status webhook: aktif/nonaktif, URL, signed, filter `events`, antrean, terkirim, gagal, retry, dilewati (`skipped`), dibuang (`dropped`) |
| POST | `/api/webhook/test` | Kirim satu event percobaan (`type: "test"`) ke webhook (melewati filter event) |
| GET | `/api/webhook/deliveries` | Riwayat pengiriman webhook dari SQLite; query `limit`, `offset`, `status` (`pending`/`sent`/`dead`), `type` |
| GET | `/api/webhook/deliveries/{id}` | Detail satu riwayat webhook (berdasarkan `seq` atau `event_id`) |
| POST | `/api/webhook/retry` | Kirim ulang webhook berstatus `dead`; body opsional `{"seq":12}` untuk satu baris, kosong = semua (maks 100) |

### Antrean dan Riwayat Pesan

| Method | Endpoint | Body / Query | Deskripsi |
|--------|----------|---------------|-----------|
| POST | `/api/send/async` | `{"to":"62812...","message":"Halo","reply_to":"opsional"}` | Masukkan pesan teks ke antrean background (jeda default 1500 ms), response langsung `pending` |
| GET | `/api/queue` | - | Status antrean: `stats` (running, buffered, resumed, processed, sent, failed, last_error, started_at) + `pending` |
| POST | `/api/queue/retry` | Body opsional `{"seq":12}` | Kirim ulang pesan `failed`; kosong = semua failed |
| GET | `/api/messages` | `limit=50&offset=0&status=sent&batch_id=...&to=62812...` | Riwayat pesan keluar dari SQLite (terbaru dulu) |
| GET | `/api/messages/{id}` | - | Detail satu pesan berdasarkan ID pesan WhatsApp atau `seq` |

Saat server restart, baris berstatus `pending` di tabel `messages` otomatis dimuat ulang ke antrean (jumlahnya di field `stats.resumed` di `GET /api/queue`).

### Audit Log

| Method | Endpoint | Query / Body | Deskripsi |
|--------|----------|---------------|-----------|
| GET | `/api/logs` | `limit`, `offset`, `method`, `path`, `status`, `key`, `since` | Daftar audit log akses API (terbaru dulu) |
| GET | `/api/logs/{id}` | - | Detail satu baris audit log berdasarkan `seq` |
| DELETE | `/api/logs` | - | Hapus semua audit log |

Audit log aktif secara default (`AUDIT_LOG`), berisi `seq`, `time`, `method`, `path`, `query`, `key_name`, `role`, `status`, `ip`, `duration_ms`, `bytes`, `user_agent`. Token asli tidak pernah disimpan.

Field penting di riwayat pesan keluar (`messages`):

| Field | Deskripsi |
|-------|-----------|
| `seq` | Nomor urut (primary key) |
| `id` | ID pesan WhatsApp (field `id` dari response kirim) |
| `to` / `to_jid` | Tujuan input / JID hasil resolve |
| `type` | `text`, `image`, `video`, `audio`, `document`, `sticker`, `poll`, `reaction`, `edit`, `location`, `contact` |
| `content` | Isi teks/caption/emoji/lokasi |
| `status` | `pending` (antrean) / `sent` / `failed` |
| `error` | Pesan error bila gagal |
| `reply_to` | ID pesan yang dikutip (reply) |
| `batch_id` | ID batch untuk pesan bulk (dikembalikan oleh `/api/send/bulk`) |
| `receipt` | `delivered` / `read` / `played` (diupdate otomatis dari event receipt WhatsApp) |
| `receipt_at` | Waktu receipt terakhir |
| `created_at` / `sent_at` | Waktu dibuat / terkirim (RFC3339) |

---

## Event Masuk

Event disimpan di buffer memori (maks 200 item, `GET /api/events`) dan dikirim ke webhook (bila `WEBHOOK_URL` diisi). Setiap event memiliki bentuk minimal:

```json
{
  "type": "message",
  "text": "6281234567890@s.whatsapp.net: Halo",
  "time": "2026-12-27T03:00:00+07:00",
  "message_type": "text",
  "chat": "6281234567890@s.whatsapp.net",
  "sender": "6281234567890@s.whatsapp.net",
  "push_name": "Budi",
  "message_id": "3EB0...",
  "payload": {}
}
```

Field tambahan (`message_type`, `chat`, `sender`, `sender_alt`, `push_name`, `message_id`, `is_group`, `is_from_me`, `target`, `payload`) bersifat opsional dan hanya muncul bila relevan.

Daftar tipe event utama:

| Kategori | Tipe event |
|----------|-------------|
| Koneksi / sesi | `connected`, `disconnected`, `stream_replaced`, `stream_error`, `connect_failure`, `logged_out`, `client_outdated`, `keep_alive_timeout`, `keep_alive_restored`, `manual_login_reconnect`, `temporary_ban`, `offline_sync_preview`, `offline_sync_completed`, `cat_refresh_error` |
| Login | `qr`, `qr_error`, `qr_<event>`, `pair_code`, `pair_success`, `pair_error`, `logout` |
| Pesan | `message` (dengan `message_type`: `text`, `image`, `video`, `audio`, `document`, `sticker`, `poll`, `poll_vote`, `reaction`, `edit`, `location`, `contact`, `list`, `buttons`, `template`, `protocol`, `secret`, `event`, `comment`, dll), `receipt`, `undecryptable_message`, `media_retry` |
| Panggilan | `call_offer`, `call_accept`, `call_pre_accept`, `call_transport`, `call_offer_notice`, `call_relay_latency`, `call_terminate`, `call_reject`, `unknown_call_event`, `fb_call` |
| Presence / profil | `presence`, `chat_presence`, `picture`, `user_about` |
| Grup | `group_info`, `joined_group` |
| Privasi / akun | `privacy_settings`, `identity_change`, `blocklist`, `blocklist_change` |
| History sync | `history_sync` |
| Newsletter / channel | `newsletter_message`, `newsletter_join`, `newsletter_leave`, `newsletter_mute_change`, `newsletter_milestone`, `newsletter_live_update` |
| App state | `appstate`, `appstate_sync_complete`, `appstate_sync_error`, `appstate_contact`, `appstate_push_name`, `appstate_business_name`, `appstate_pin`, `appstate_star`, `appstate_delete_for_me`, `appstate_mute`, `appstate_archive`, `appstate_mark_chat_as_read`, `appstate_clear_chat`, `appstate_delete_chat`, `appstate_push_name_setting`, `appstate_unarchive_chats_setting`, `appstate_user_status_mute`, `appstate_label_edit`, `appstate_label_association_chat`, `appstate_label_association_message` |

Tipe event `appstate_*` mengikuti aksi patch app state (mis. arsip, pin, mute, label).

---

## Webhook Event

Jika `WEBHOOK_URL` diisi, setiap event WhatsApp dikirim otomatis lewat `POST` JSON ke URL tersebut, tanpa perlu polling `/api/events`.

Body yang dikirim:

```json
{
  "event_id": "20261227030000-1",
  "type": "message",
  "text": "6281234567890@s.whatsapp.net: Halo",
  "time": "2026-12-27T03:00:00+07:00",
  "timestamp": 1798321200,
  "account": "default",
  "data": {
    "message_type": "text",
    "chat": "6281234567890@s.whatsapp.net",
    "sender": "6281234567890@s.whatsapp.net",
    "message_id": "3EB0...",
    "detail": {"type": "text", "text": "Halo"}
  }
}
```

- Header `Content-Type: application/json`.
- Jika `WEBHOOK_SECRET` diisi, setiap request membawa header `X-WA-Signature: sha256=<hmac_sha256_hex>` dari body mentah + secret.
- Pengiriman memakai antrean di memori (maksimal 256 event) dan berjalan di background, jadi tidak memblokir handler WhatsApp.
- Timeout per percobaan 10 detik, retry 3 kali dengan jeda 2s, 5s, 15s untuk respons non-2xx atau error koneksi.
- Bila antrean penuh, event dibuang dan dihitung di field `dropped` (`GET /api/webhook`).
- Filter event lewat `WEBHOOK_EVENTS` (pisah koma, mis. `message,receipt`; kosong atau `*` = semua). Event yang tidak cocok dihitung di `skipped`.
- Semua pengiriman tersimpan di tabel `webhook_logs` (status `pending` / `sent` / `dead`) dan bisa dilihat di `GET /api/webhook/deliveries`. Event yang gagal setelah semua retry berstatus `dead` (dead-letter) dan bisa dikirim ulang lewat `POST /api/webhook/retry`.
- Payload menyertakan field `account` (nama akun WhatsApp saat multi akun) dan `data` (detail event, opsional).

Contoh verifikasi signature di sisi penerima (Node.js):

```js
const crypto = require("crypto");
const expected = "sha256=" + crypto.createHmac("sha256", process.env.WEBHOOK_SECRET).update(rawBody).digest("hex");
const valid = crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(req.headers["x-wa-signature"] || ""));
```

---

## Watermark / Branding

- Response `GET /` menyertakan `author`, `watermark` (`<APP_NAME> by <APP_AUTHOR>`), dan `repo`.
- Setiap response HTTP punya header `X-Powered-By: WA API by Yoganugroho387`.
- Halaman `/docs` memakai Swagger UI (menampilkan watermark dan link repo di header dan footer); klik **Authorize** untuk mengisi API token lalu **Try it out** untuk mencoba endpoint. Spec tersedia di `/openapi.json`.
- Setiap file kode Go punya komentar header pembuat.
- Setiap pesan WhatsApp yang dikirim otomatis ditambah footer `MESSAGE_WATERMARK` pada teks, caption media (gambar/video/audio/dokumen), lokasi, link preview, bulk, dan antrean async:

  ```
  Halo dari WA API

  Dikirim via WA API by Yoganugroho387
  ```

  Matikan dengan `MESSAGE_WATERMARK=off`, atau ganti teksnya lewat env.

---

## Contoh Request

Kirim pesan teks:

```bash
curl -X POST http://localhost:8080/api/send/text \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","message":"Halo dari WA API"}'
```

Kirim teks ke grup:

```bash
curl -X POST http://localhost:8080/api/send/text \
  -H "Content-Type: application/json" \
  -d '{"to":"120363012345678901@g.us","message":"Halo grup"}'
```

Reply pesan:

```bash
curl -X POST http://localhost:8080/api/send/text \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","message":"Siap","reply_to":"3EB0940AF6694E43A1F0BB","reply_text":"Halo dari WA API"}'
```

Kirim media (dokumen):

```bash
curl -X POST http://localhost:8080/api/send/media \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","type":"document","url":"https://example.com/laporan.pdf","filename":"laporan.pdf","caption":"Laporan bulanan"}'
```

Kirim stiker:

```bash
curl -X POST http://localhost:8080/api/send/sticker \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","url":"https://example.com/stiker.webp"}'
```

Kirim poll lalu vote:

```bash
curl -X POST http://localhost:8080/api/send/poll \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","name":"Makan apa?","options":["Bakso","Mie","Sate"]}'

curl -X POST http://localhost:8080/api/send/poll-vote \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","poll_id":"<ID_POLL>","options":["Bakso"]}'
```

Atur pesan sementara 7 hari untuk satu chat:

```bash
curl -X POST http://localhost:8080/api/send/disappearing \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","timer":"7d"}'
```

Lihat inbox dan unduh media masuk ke file:

```bash
curl "http://localhost:8080/api/inbox?limit=20&type=image"
curl -X POST "http://localhost:8080/api/inbox/1/download?to_file=true&path=data/media/foto.jpg"
```

Kirim pesan massal:

```bash
curl -X POST http://localhost:8080/api/send/bulk \
  -H "Content-Type: application/json" \
  -d '{"to":["6281234567890","6289876543210"],"message":"Halo semua","delay_ms":1500}'
```

Cek nomor:

```bash
curl -X POST http://localhost:8080/api/check \
  -H "Content-Type: application/json" \
  -d '{"phones":["6281234567890","6289876543210"]}'
```

Kirim teks async (antrean):

```bash
curl -X POST http://localhost:8080/api/send/async \
  -H "Content-Type: application/json" \
  -d '{"to":"6281234567890","message":"Halo dari antrean"}'
```

Lihat riwayat pesan keluar dan audit log:

```bash
curl "http://localhost:8080/api/messages?limit=10&status=sent"
curl "http://localhost:8080/api/logs?limit=20"
```

Tambah akun WhatsApp baru lalu login memakai akun tersebut:

```bash
curl -X POST http://localhost:8080/api/accounts \
  -H "Content-Type: application/json" \
  -d '{"name":"cs"}'

curl -X POST http://localhost:8080/api/login/qr -H "X-Account: cs"
```

---

## Contoh Request PowerShell

Di PowerShell 5.1, gunakan `curl.exe` atau `Invoke-RestMethod`.

Kirim pesan:

```powershell
$body = '{"to":"6281234567890","message":"Halo dari WA API"}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/send/text -ContentType 'application/json' -Body $body
```

Dengan token API:

```powershell
$headers = @{ "X-API-Key" = "rahasia123" }
Invoke-RestMethod -Uri http://localhost:8080/api/status -Headers $headers
```

Verifikasi signature webhook (body mentah):

```powershell
$body = [System.IO.File]::ReadAllBytes("payload.json")
$h = [System.Security.Cryptography.HMACSHA256]::new([Text.Encoding]::UTF8.GetBytes("rahasia"))
$sig = "sha256=" + ([BitConverter]::ToString($h.ComputeHash($body)) -replace '-', '').ToLower()
```

---

## Struktur Project

```
wa-api/
  main.go                  entrypoint
  logo.svg                 logo aplikasi
  Dockerfile
  docker-compose.yml
  .dockerignore
  .github/workflows/       CI (ci.yml, docker.yml)
  go.mod
  go.sum
  .env.example
  .gitignore
  internal/
    config/
      config.go            konfigurasi env + branding default + proxy
      config_test.go
    wa/
      manager.go           koneksi whatsmeow, state, event handler (+ receipt, inbox, parsed message)
      accounts.go          multi akun (registry sesi, database per akun, discover)
      audit.go             tabel & query audit_logs
      qr.go                QR login, pairing code, logout, parse JID
      messages.go          kirim teks, bulk (media/reply per item), cek nomor, grup, profil
      messages_extra.go   stiker (deteksi dimensi WebP), poll, poll vote, pesan sementara
      media.go             kirim gambar/video/audio/dokumen (URL/base64)
      media_extra.go      unduh media masuk, hapus media, media retry receipt
      message_parser.go   parsing lengkap semua tipe pesan masuk (waE2E.Message)
      inbox.go             tabel inbox_messages: simpan, list, detail, hapus, unduh media
      event_handlers.go   handler seluruh tipe event whatsmeow
      presence.go         read receipt, typing, presence, link preview, reject call, subscribe presence
      reply.go             context info untuk reply pesan
      actions.go           reaction, hapus, edit, lokasi, kontak (vCard)
      groups.go            manajemen grup termasuk join request & approval mode
      groups_extra.go     deskripsi, member add mode, komunitas, sub-grup, link undangan
      privacy.go          privasi, status, QR kontak, bisnis, order, devices, bot, push, blocklist
      infra.go             proxy, history sync, appstate, sticker pack, mode pasif, koneksi, enkripsi khusus
      queue.go             antrean async pesan teks (worker, jeda, resume, retry)
      store.go             tabel messages, webhook_logs, inbox_messages: skema & query
      events.go            buffer event terbaru + tipe Event
      webhook.go           pengiriman webhook event (filter, antrean, HMAC, retry, dead-letter)
      webhook_store.go    riwayat pengiriman webhook & retry manual
      webhook_test.go
      features_test.go
      features2_test.go
      features3_test.go
      events_test.go
      manager_test.go
      media_test.go
      watermark_test.go
    server/
      server.go            setup HTTP server, helper response, pemetaan error ke status HTTP
      middleware.go        CORS, auth (API_TOKEN/API_KEYS + role), rate limit, body limit, logging + audit log
      account_helpers.go  pemilihan akun dari header X-Account / query account
      ratelimit.go        rate limiter fixed-window per token/IP
      routes.go            semua route endpoint, detail akun, redirect /login ke /dashboard
      routes_actions.go   handler aksi pesan, grup, antrean, riwayat, audit log
      routes_extra.go     handler fitur whatsmeow tambahan (stiker, poll, privasi, media, inbox, dll)
      dashboard.go        handler /dashboard + aset embed (dashboard/index.html, app.css, app.js)
      dashboard_auth.go   sesi login dashboard (cookie HttpOnly) + handler login/logout/session
      dashboard/          sumber dashboard web (HTML, CSS, JS) di-embed ke binary
      docs.go              halaman /docs (Swagger UI) + embed aset
      openapi.go          spesifikasi OpenAPI 3.0 (/openapi.json)
      swaggerui/          aset Swagger UI 5.36.0 (swagger-ui-dist, Apache-2.0)
      server_test.go
      features_test.go
      features2_test.go
      features3_test.go
```

---

## Test

```bash
go test ./...
go vet ./...
```

---

## Keamanan

- Isi `API_TOKEN` atau `API_KEYS` jika API diakses dari luar localhost.
- Isi `DASHBOARD_PASSWORD` (dan `DASHBOARD_USERNAME`) untuk mengaktifkan login dashboard `/dashboard`; jangan pakai password default. Sesi dashboard disimpan di cookie HttpOnly dan hilang saat server restart.
- `API_KEYS` mendukung role: `admin`, `sender`, `readonly` (hanya GET/HEAD/OPTIONS).
- `RATE_LIMIT_PER_MIN` membatasi request per menit per token/IP (response 429 + header `Retry-After`).
- `MAX_BODY_MB` membatasi ukuran body request (response 413 bila melebihi).
- `to_file=true` pada `POST /api/media/download` dan `POST /api/inbox/{id}/download` menulis file ke path di server; jaga akses API dan validasi `path`, terutama saat API diakses dari luar localhost.
- Server melakukan graceful shutdown saat menerima sinyal interrupt / SIGTERM.
- whatsmeow bukan library resmi WhatsApp, gunakan dengan bijak.
