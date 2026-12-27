# WA API

REST API WhatsApp berbasis Go dan library whatsmeow.
Bisa login dengan QR atau pairing code, mengirim pesan teks dan gambar, mengecek nomor, melihat grup, foto profil, dan info user.

Repository: https://github.com/Yoganugroho387/wa-api

## Fitur

- Login dengan QR code (PNG atau string)
- Login dengan pairing code 8 digit
- Kirim pesan teks (termasuk ke grup lewat JID grup)
- Kirim gambar dari URL atau base64
- Kirim media lengkap: gambar, video, audio, dokumen (dari URL atau base64)
- Reply (quote) pesan lewat field `reply_to`
- Kirim pesan massal (bulk) dengan jeda
- Cek nomor terdaftar di WhatsApp
- Daftar grup yang diikuti
- Ambil foto profil dan info user
- Buffer event terbaru (pesan masuk, status delivered/read, QR, logout)
- Webhook event real-time (POST JSON ke `WEBHOOK_URL`, signature HMAC SHA-256 opsional, retry otomatis)
- Dokumentasi interaktif dengan Swagger UI di `/docs` (spec OpenAPI di `/openapi.json`, aset di-embed jadi tidak butuh internet)
- Watermark / branding (nama & pembuat di API, docs, header response, dan footer pesan WhatsApp)
- Autentikasi opsional dengan `API_TOKEN`
- Sesi tersimpan di SQLite, tanpa CGO (tidak butuh GCC)

## Daftar Endpoint

Format response:

```json
{"status": true, "data": {}}
{"status": false, "error": "pesan error"}
```

### Info

| Method | Endpoint | Deskripsi |
|--------|----------|------------|
| GET | `/` | Info aplikasi |
| GET | `/health` | Cek server hidup |
| GET | `/docs` | Dokumentasi Swagger UI |
| GET | `/openapi.json` | Spesifikasi OpenAPI 3.0 (JSON) |

### Sesi dan Login

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|------------|
| GET | `/api/status` | - | Status sesi |
| POST | `/api/connect` | - | Connect ulang dengan sesi tersimpan |
| POST | `/api/disconnect` | - | Putus koneksi tanpa logout |
| POST | `/api/login/qr` | - | Mulai login QR |
| GET | `/api/qr` | - | QR terakhir (string dan PNG base64) |
| GET | `/api/qr.png` | - | Gambar QR format PNG |
| POST | `/api/login/pair` | `{"phone":"6281234567890"}` | Minta kode pairing |
| POST | `/api/logout` | - | Logout dan hapus perangkat tertaut |

### Pesan

`to` bisa berupa nomor (`6281234567890`), JID user (`...@s.whatsapp.net`), atau JID grup (`...@g.us`).

Field opsional untuk membalas (reply) pesan di `send/text`, `send/image`, dan `send/media`:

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
| POST | `/api/send/bulk` | `{"to":["62812...","62813..."],"message":"Halo","delay_ms":1500}` | Kirim teks massal, maks 100 tujuan, jeda default 1500 ms. Bisa juga `{"items":[{"to":"...","message":"..."}]}` |
| POST | `/api/check` | `{"phones":["6281234567890"]}` | Cek nomor di WhatsApp |

### Kontak dan Grup

| Method | Endpoint | Query | Deskripsi |
|--------|----------|-------|------------|
| GET | `/api/groups` | - | Daftar grup |
| GET | `/api/profile-picture` | `jid=62812...&preview=true` | URL foto profil |
| GET | `/api/user-info` | `jid=62812...` | Info user |

### Event

| Method | Endpoint | Deskripsi |
|--------|----------|------------|
| GET | `/api/events` | Event terbaru, maksimal 200 item (termasuk `receipt` untuk status delivered/read) |
| GET | `/api/webhook` | Status webhook: aktif/nonaktif, URL, signed, antrean, terkirim, gagal, retry, dibuang |
| POST | `/api/webhook/test` | Kirim satu event percobaan (`type: "test"`) ke webhook |

## Webhook Event

Jika `WEBHOOK_URL` diisi, setiap event WhatsApp (`message`, `receipt`, `qr`, `qr_error`, `pair_success`, `pair_code`, `logout`, `logged_out`, dll) dikirim otomatis lewat `POST` JSON ke URL tersebut, tanpa perlu polling `/api/events`.

Body yang dikirim:

```json
{
  "event_id": "20261227030000-1",
  "type": "message",
  "text": "6281234567890@s.whatsapp.net: Halo",
  "time": "2026-12-27T03:00:00+07:00",
  "timestamp": 1798321200
}
```

- Header `Content-Type: application/json`.
- Jika `WEBHOOK_SECRET` diisi, setiap request membawa header `X-WA-Signature: sha256=<hmac_sha256_hex>` dari body mentah + secret.
- Pengiriman memakai antrean di memori (maksimal 256 event) dan berjalan di background, jadi tidak memblokir handler WhatsApp.
- Timeout per percobaan 10 detik, retry 3 kali dengan jeda 2s, 5s, 15s untuk respons non-2xx atau error koneksi.
- Bila antrean penuh, event dibuang dan dihitung di field `dropped` (`GET /api/webhook`).

Contoh verifikasi signature di sisi penerima (Node.js):

```js
const crypto = require("crypto");
const expected = "sha256=" + crypto.createHmac("sha256", process.env.WEBHOOK_SECRET).update(rawBody).digest("hex");
const valid = crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(req.headers["x-wa-signature"] || ""));
```

Contoh verifikasi dengan curl di PowerShell (butuh file body mentah):

```powershell
$body = [System.IO.File]::ReadAllBytes("payload.json")
$h = [System.Security.Cryptography.HMACSHA256]::new([Text.Encoding]::UTF8.GetBytes("rahasia"))
$sig = "sha256=" + ([BitConverter]::ToString($h.ComputeHash($body)) -replace '-', '').ToLower()
```

## Konfigurasi

| Variable | Default | Deskripsi |
|----------|---------|------------|
| `PORT` | `8080` | Port HTTP server |
| `DB_PATH` | `data/wa.db` | Lokasi database SQLite |
| `API_TOKEN` | kosong | Jika diisi, endpoint wajib header `X-API-Key` atau `Authorization: Bearer` |
| `APP_NAME` | `WA API` | Nama aplikasi untuk branding |
| `APP_AUTHOR` | `Yoganugroho387` | Nama pembuat untuk watermark |
| `REPO_URL` | `https://github.com/Yoganugroho387/wa-api` | Link repository di `/` dan `/docs` |
| `MESSAGE_WATERMARK` | `Dikirim via WA API by Yoganugroho387` | Watermark di akhir pesan WhatsApp. Isi `off`/`none`/`0`/`false` untuk mematikan, atau teks lain untuk kustom |
| `WEBHOOK_URL` | kosong | URL tujuan webhook event. Kosong = webhook nonaktif |
| `WEBHOOK_SECRET` | kosong | Secret untuk signature `X-WA-Signature: sha256=<hex>`. Kosong = tanpa signature |

Contoh ada di `.env.example`.

## Watermark / Branding

- Response `GET /` menyertakan `author`, `watermark` (`<APP_NAME> by <APP_AUTHOR>`), dan `repo`.
- Setiap response HTTP punya header `X-Powered-By: WA API by Yoganugroho387`.
- Halaman `/docs` memakai Swagger UI (menampilkan watermark dan link repo di header dan footer); klik **Authorize** untuk mengisi API token lalu **Try it out** untuk mencoba endpoint. Spec tersedia di `/openapi.json`.
- Setiap file kode Go punya komentar header pembuat.
- Setiap pesan WhatsApp yang dikirim via `/api/send/text`, `/api/send/image`, `/api/send/media` (caption), dan `/api/send/bulk` otomatis ditambah footer `MESSAGE_WATERMARK`:

  ```
  Halo dari WA API

  Dikirim via WA API by Yoganugroho387
  ```

  Matikan dengan `MESSAGE_WATERMARK=off`, atau ganti teksnya lewat env.

## Menjalankan

Butuh Go 1.26 atau lebih baru.

```bash
go mod tidy
go run .
```

Atau build dulu:

```bash
go build -o wa-api.exe .
./wa-api.exe
```

Server berjalan di http://localhost:8080

## Cara Login

### Login QR

```bash
curl -X POST http://localhost:8080/api/login/qr
```

Ambil QR:

- Buka http://localhost:8080/api/qr.png di browser, atau
- `curl http://localhost:8080/api/qr`

Scan dari WhatsApp > Perangkat Tertaut > Tautkan Perangkat.
Cek status dengan `GET /api/status` sampai `state` bernilai `connected`.

### Login Pairing Code

```bash
curl -X POST http://localhost:8080/api/login/pair \
  -H "Content-Type: application/json" \
  -d '{"phone":"6281234567890"}'
```

Kode 8 digit ada di response.
Masukkan di WhatsApp > Perangkat Tertaut > Tautkan dengan nomor telepon.

## Contoh Request

Kirim pesan:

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

Kirim massal:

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

## Struktur Project

```
wa-api/
  main.go                  entrypoint
  go.mod
  go.sum
  .env.example
  .gitignore
  internal/
    config/
      config.go            konfigurasi env + branding default
      config_test.go
    wa/
      manager.go           koneksi whatsmeow, state, event handler (+ receipt)
      qr.go                QR login, pairing code, logout, parse JID
      messages.go          kirim teks, bulk, cek nomor, grup, profil
      media.go             kirim gambar/video/audio/dokumen (URL/base64)
      reply.go             context info untuk reply pesan
      events.go            buffer event terbaru
      webhook.go           pengiriman webhook event (antrean, HMAC, retry)
      webhook_test.go
      events_test.go
      manager_test.go
      media_test.go
      watermark_test.go
    server/
      server.go            setup HTTP server dan helper response
      middleware.go        CORS, auth, logging
      routes.go            semua route endpoint, Swagger UI, spec OpenAPI
      docs.go              halaman /docs (Swagger UI) + embed aset
      openapi.go           spesifikasi OpenAPI 3.0 (/openapi.json)
      swaggerui/           aset Swagger UI 5.36.0 (swagger-ui-dist, Apache-2.0)
      server_test.go
```

## Test

```bash
go test ./...
```

## Keamanan

- Isi `API_TOKEN` jika API diakses dari luar localhost.
- whatsmeow bukan library resmi WhatsApp, gunakan dengan bijak.
