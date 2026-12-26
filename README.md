# WA API

REST API WhatsApp berbasis Go dan library whatsmeow.
Bisa login dengan QR atau pairing code, mengirim pesan teks dan gambar, mengecek nomor, melihat grup, foto profil, dan info user.

Repository: https://github.com/Yoganugroho387/wa-api

## Fitur

- Login dengan QR code (PNG atau string)
- Login dengan pairing code 8 digit
- Kirim pesan teks
- Kirim gambar dari URL dengan caption
- Cek nomor terdaftar di WhatsApp
- Daftar grup yang diikuti
- Ambil foto profil dan info user
- Buffer event terbaru (pesan masuk, QR, logout)
- Dokumentasi interaktif di `/docs`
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
| GET | `/docs` | Dokumentasi interaktif |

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

| Method | Endpoint | Body | Deskripsi |
|--------|----------|------|------------|
| POST | `/api/send/text` | `{"to":"6281234567890","message":"Halo"}` | Kirim pesan teks |
| POST | `/api/send/image` | `{"to":"6281234567890","image_url":"https://.../foto.jpg","caption":"Foto"}` | Kirim gambar |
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
| GET | `/api/events` | Event terbaru, maksimal 200 item |

## Konfigurasi

| Variable | Default | Deskripsi |
|----------|---------|------------|
| `PORT` | `8080` | Port HTTP server |
| `DB_PATH` | `data/wa.db` | Lokasi database SQLite |
| `API_TOKEN` | kosong | Jika diisi, endpoint wajib header `X-API-Key` atau `Authorization: Bearer` |

Contoh ada di `.env.example`.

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
      config.go            konfigurasi env
    wa/
      manager.go           koneksi whatsmeow, state, event handler
      qr.go                QR login, pairing code, logout, parse JID
      messages.go          kirim pesan, cek nomor, grup, profil
      events.go            buffer event terbaru
      events_test.go
      manager_test.go
    server/
      server.go            setup HTTP server dan helper response
      middleware.go        CORS, auth, logging
      routes.go            semua route endpoint
      docs.go              halaman /docs
      server_test.go
  data/                    database sesi (tidak di-commit)
```

## Test

```bash
go test ./...
```

## Keamanan

- Jangan commit folder `data/` atau file `.db`, karena berisi kunci sesi WhatsApp.
  `.gitignore` sudah mengecualikannya.
- Isi `API_TOKEN` jika API diakses dari luar localhost.
- whatsmeow bukan library resmi WhatsApp, gunakan dengan bijak.
