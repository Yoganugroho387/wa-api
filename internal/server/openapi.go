// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"encoding/json"
	"strings"

	"wa-api/internal/config"
)

// openapiSpec menghasilkan spesifikasi OpenAPI 3.0 (JSON) untuk Swagger UI.
// Nilai branding di-escape lewat json.Marshal agar aman dimasukkan ke template.
func openapiSpec(cfg config.Config) []byte {
	cfg = config.ApplyDefaults(cfg)
	quote := func(s string) string {
		b, _ := json.Marshal(s)
		return string(b)
	}
	spec := strings.NewReplacer(
		"{{APP_NAME}}", quote(cfg.AppName+" (whatsmeow)"),
		"{{APP_AUTHOR}}", quote(cfg.AppAuthor),
		"{{REPO_URL}}", quote(cfg.RepoURL),
		"{{DESCRIPTION}}", quote("REST API WhatsApp berbasis Go dan library whatsmeow.\n\nWatermark: "+cfg.Watermark()+"\n\nCatatan error global:\n- 401: API token tidak valid / tidak dikirim (API_TOKEN / API_KEYS)\n- 403: token valid tetapi role readonly mencoba method selain GET\n- 413: ukuran body melebihi MAX_BODY_MB (default 32 MB)\n- 429: rate limit tercapai (RATE_LIMIT_PER_MIN), lihat header Retry-After\n- 409: sesi WhatsApp belum login / belum terhubung\n\nWebhook event: jika WEBHOOK_URL diisi, event (message, receipt, qr, logout, dll) dikirim otomatis via POST JSON dengan header X-WA-Signature (HMAC SHA-256 bila WEBHOOK_SECRET diisi)."),
	).Replace(openapiTemplate)
	return []byte(spec)
}

const openapiTemplate = `{
  "openapi": "3.0.3",
  "info": {
    "title": {{APP_NAME}},
    "version": "1.0.0",
    "description": {{DESCRIPTION}},
    "contact": {
      "name": {{APP_AUTHOR}},
      "url": {{REPO_URL}}
    }
  },
  "tags": [
    {"name": "Info", "description": "Info aplikasi dan kesehatan server"},
    {"name": "Sesi", "description": "Status sesi, connect/disconnect, login QR/pairing, logout"},
    {"name": "Pesan", "description": "Kirim teks, gambar, media, bulk, cek nomor"},
    {"name": "Aksi Pesan", "description": "Reaction, hapus, edit, lokasi, kontak"},
    {"name": "Kontak & Grup", "description": "Daftar grup, manajemen grup, foto profil, info user"},
    {"name": "Event", "description": "Buffer event terbaru (pesan masuk, receipt, QR, logout), webhook, dan riwayat pengiriman webhook"},
    {"name": "Antrean & Riwayat", "description": "Kirim async lewat antrean, resume setelah restart, retry, dan riwayat pesan di SQLite"},
    {"name": "Multi Akun", "description": "Kelola beberapa sesi WhatsApp sekaligus (header X-Account atau query account)"},
    {"name": "Audit Log", "description": "Catatan akses API (method, path, key, role, status, IP, durasi)"}
  ],
  "security": [
    {"ApiKeyAuth": []},
    {"BearerAuth": []}
  ],
  "paths": {
    "/": {
      "get": {
        "tags": ["Info"],
        "summary": "Info aplikasi",
        "description": "Mengembalikan nama aplikasi, versi, pembuat, watermark, link repo, dan lokasi dokumentasi.",
        "security": [],
        "responses": {
          "200": {
            "description": "Info aplikasi",
            "content": {
              "application/json": {
                "example": {
                  "status": true,
                  "data": {
                    "name": "WA API (whatsmeow)",
                    "author": "Yoganugroho387",
                    "watermark": "WA API by Yoganugroho387",
                    "repo": "https://github.com/Yoganugroho387/wa-api",
                    "version": "1.0.0",
                    "docs": "/docs",
                    "dashboard": "/dashboard"
                  }
                }
              }
            }
          }
        }
      }
    },
    "/health": {
      "get": {
        "tags": ["Info"],
        "summary": "Cek server hidup",
        "security": [],
        "responses": {
          "200": {
            "description": "Server hidup",
            "content": {
              "application/json": {
                "example": {"status": true, "data": {"status": "up", "time": "2026-12-27T03:00:00+07:00"}}
              }
            }
          }
        }
      }
    },
    "/docs": {
      "get": {
        "tags": ["Info"],
        "summary": "Dokumentasi Swagger UI",
        "description": "Halaman dokumentasi interaktif Swagger UI. Memuat spec dari /openapi.json.",
        "security": [],
        "responses": {
          "200": {
            "description": "Halaman HTML Swagger UI",
            "content": {"text/html": {"schema": {"type": "string"}}}
          }
        }
      }
    },
    "/openapi.json": {
      "get": {
        "tags": ["Info"],
        "summary": "Spesifikasi OpenAPI",
        "description": "Spesifikasi OpenAPI 3.0 dalam format JSON yang dipakai Swagger UI.",
        "security": [],
        "responses": {
          "200": {
            "description": "Spesifikasi OpenAPI",
            "content": {"application/json": {"schema": {"type": "object"}}}
          }
        }
      }
    },
    "/login": {
      "get": {
        "tags": ["Info"],
        "summary": "Redirect ke dashboard",
        "description": "Halaman login WhatsApp terpisah sudah tidak disediakan. Semua login (dashboard maupun WhatsApp QR/pairing) dilakukan lewat /dashboard, dan /login dialihkan (302) ke /dashboard.",
        "security": [],
        "responses": {
          "302": {"description": "Redirect ke /dashboard", "headers": {"Location": {"schema": {"type": "string", "example": "/dashboard"}}}}
        }
      }
    },
    "/dashboard": {
      "get": {
        "tags": ["Info"],
        "summary": "Dashboard web",
        "description": "Dashboard web mandiri (HTML+CSS+JS di-embed ke binary) dengan desain hijau dan responsif mobile. Login memakai username & password dari env DASHBOARD_USERNAME / DASHBOARD_PASSWORD; sesi disimpan di cookie HttpOnly (wa_dash_session). Berisi ringkasan status, login WhatsApp QR/pairing, kirim pesan, inbox, grup, event & webhook, antrean & riwayat, multi akun, dan audit log.",
        "security": [],
        "responses": {
          "200": {"description": "Halaman dashboard", "content": {"text/html": {"schema": {"type": "string"}}}}
        }
      }
    },
    "/api/dashboard/login": {
      "post": {
        "tags": ["Info"],
        "summary": "Login dashboard web",
        "description": "Login dashboard memakai username & password dari environment (DASHBOARD_USERNAME, DASHBOARD_PASSWORD). Jika berhasil, server mengirim cookie sesi HttpOnly wa_dash_session yang berlaku sebagai admin untuk endpoint API.",
        "security": [],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "username": {"type": "string"},
                  "password": {"type": "string"}
                }
              },
              "example": {"username": "admin", "password": "rahasia"}
            }
          }
        },
        "responses": {
          "200": {"description": "Login berhasil + Set-Cookie sesi"},
          "401": {"description": "Username atau password salah"},
          "503": {"description": "DASHBOARD_PASSWORD belum diatur di environment"}
        }
      }
    },
    "/api/dashboard/logout": {
      "post": {
        "tags": ["Info"],
        "summary": "Logout dashboard web",
        "description": "Menghapus sesi dashboard di server dan cookie wa_dash_session.",
        "security": [],
        "responses": {
          "200": {"description": "Berhasil logout"}
        }
      }
    },
    "/api/dashboard/session": {
      "get": {
        "tags": ["Info"],
        "summary": "Cek sesi dashboard web",
        "description": "Mengembalikan status login dashboard: authenticated, user (bila login), dan configured (apakah DASHBOARD_PASSWORD sudah diatur).",
        "security": [],
        "responses": {
          "200": {
            "description": "Status sesi dashboard",
            "content": {
              "application/json": {
                "example": {"status": true, "data": {"authenticated": true, "user": "admin", "configured": true}}
              }
            }
          }
        }
      }
    },
    "/api/status": {
      "get": {
        "tags": ["Sesi"],
        "summary": "Status sesi",
        "description": "Status sesi WhatsApp: logged_in, connected, state, jid, lid, push_name, platform, last_error, uptime_secs.",
        "responses": {
          "200": {
            "description": "Status sesi",
            "content": {
              "application/json": {
                "example": {
                  "status": true,
                  "data": {
                    "logged_in": true,
                    "connected": true,
                    "state": "connected",
                    "jid": "6285161122953:1@s.whatsapp.net",
                    "lid": "29094829891648:1@lid",
                    "push_name": "Yohost",
                    "platform": "smba",
                    "last_error": "",
                    "uptime_secs": 42
                  }
                }
              }
            }
          },
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/connect": {
      "post": {
        "tags": ["Sesi"],
        "summary": "Connect ulang",
        "description": "Connect ulang ke WhatsApp memakai sesi yang sudah tersimpan.",
        "responses": {
          "200": {"description": "Status sesi setelah connect", "content": {"application/json": {"example": {"status": true, "data": {"logged_in": true, "connected": true, "state": "connected"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/disconnect": {
      "post": {
        "tags": ["Sesi"],
        "summary": "Disconnect",
        "description": "Putuskan koneksi tanpa logout (sesi tetap tersimpan).",
        "responses": {
          "200": {"description": "Terputus", "content": {"application/json": {"example": {"status": true, "data": {"message": "terputus"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/login/qr": {
      "post": {
        "tags": ["Sesi"],
        "summary": "Mulai login QR",
        "description": "Memulai proses login QR. Setelah ini ambil QR lewat GET /api/qr atau gambar di GET /api/qr.png.",
        "responses": {
          "200": {"description": "Login QR dimulai", "content": {"application/json": {"example": {"status": true, "data": {"message": "QR login dimulai, ambil QR lewat GET /api/qr atau gambar di GET /api/qr.png"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/qr": {
      "get": {
        "tags": ["Sesi"],
        "summary": "QR terakhir",
        "description": "Ambil QR terakhir (string + data URL PNG base64) beserta status alur: event=code (QR siap), waiting (menyiapkan), timeout (kedaluwarsa), stopped, error, atau none (404). Saat timeout/error gambar QR lama sudah dikosongkan.",
        "responses": {
          "200": {"description": "QR tersedia", "content": {"application/json": {"example": {"status": true, "data": {"event": "code", "qr": "2@abc...", "qr_png": "data:image/png;base64,..."}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/qr.png": {
      "get": {
        "tags": ["Sesi"],
        "summary": "Gambar QR (PNG)",
        "description": "QR terakhir dalam format PNG (Cache-Control: no-store).",
        "responses": {
          "200": {"description": "Gambar QR", "content": {"image/png": {"schema": {"type": "string", "format": "binary"}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/login/pair": {
      "post": {
        "tags": ["Sesi"],
        "summary": "Login pairing code",
        "description": "Minta kode pairing 8 digit untuk nomor tertentu (tanpa scan QR). Nomor format lokal Indonesia (0812...) otomatis dinormalisasi ke 62812....",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/PairRequest"},
              "example": {"phone": "6281234567890"}
            }
          }
        },
        "responses": {
          "200": {"description": "Kode pairing", "content": {"application/json": {"example": {"status": true, "data": {"pair_code": "ABCD1234", "instruction": "Buka WhatsApp > Perangkat Tertaut > Tautkan dengan nomor telepon, lalu masukkan kode tersebut."}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/logout": {
      "post": {
        "tags": ["Sesi"],
        "summary": "Logout",
        "description": "Logout dan hapus perangkat tertaut dari WhatsApp.",
        "responses": {
          "200": {"description": "Berhasil logout", "content": {"application/json": {"example": {"status": true, "data": {"message": "berhasil logout"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/accounts": {
      "get": {
        "tags": ["Multi Akun"],
        "summary": "Daftar akun WhatsApp",
        "description": "Menampilkan semua akun WhatsApp yang aktif di server (default selalu ada). Setiap akun punya sesi dan database SQLite sendiri di folder data/accounts/<nama>/.",
        "responses": {
          "200": {"description": "Daftar akun", "content": {"application/json": {"example": {"status": true, "data": {"total": 2, "accounts": [{"name": "default", "db_path": "data/wa.db", "logged_in": true, "connected": true, "state": "connected", "jid": "6281234567890:1@s.whatsapp.net", "push_name": "Yohost", "default": true}, {"name": "cs", "db_path": "data/accounts/cs/wa.db", "logged_in": false, "connected": false, "state": "disconnected"}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      },
      "post": {
        "tags": ["Multi Akun"],
        "summary": "Tambah akun WhatsApp",
        "description": "Mendaftarkan akun WhatsApp baru (sesi baru, belum login). Nama akun: huruf kecil, angka, '-' dan '_' (maks 32 karakter). Login akun tersebut dengan header X-Account: <nama> (atau query ?account=<nama>) ke endpoint /api/login/qr atau /api/login/pair.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"name": {"type": "string", "example": "cs"}}, "required": ["name"]},
              "example": {"name": "cs"}
            }
          }
        },
        "responses": {
          "200": {"description": "Akun siap", "content": {"application/json": {"example": {"status": true, "data": {"name": "cs", "created": true, "status": {"account": "cs", "logged_in": false, "connected": false, "state": "disconnected"}, "message": "akun siap; login lewat /api/login/qr atau /api/login/pair dengan header X-Account: cs"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/accounts/{name}": {
      "delete": {
        "tags": ["Multi Akun"],
        "summary": "Hapus akun WhatsApp",
        "description": "Menutup dan menghapus akun non-default dari daftar aktif. File database di disk tidak dihapus.",
        "parameters": [
          {"name": "name", "in": "path", "required": true, "description": "Nama akun", "schema": {"type": "string"}, "example": "cs"}
        ],
        "responses": {
          "200": {"description": "Akun dihapus", "content": {"application/json": {"example": {"status": true, "data": {"name": "cs", "deleted": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/send/text": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim pesan teks",
        "description": "Kirim teks ke nomor (628...), JID user (...@s.whatsapp.net), atau JID grup (...@g.us). Watermark otomatis ditambahkan di akhir pesan bila MESSAGE_WATERMARK aktif. Field reply opsional: reply_to, reply_text, reply_participant.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/SendTextRequest"},
              "examples": {
                "biasa": {"summary": "Pesan biasa", "value": {"to": "6281234567890", "message": "Halo dari WA API"}},
                "grup": {"summary": "Ke grup", "value": {"to": "120363012345678901@g.us", "message": "Halo grup"}},
                "reply": {"summary": "Reply pesan", "value": {"to": "6281234567890", "message": "Siap", "reply_to": "3EB0940AF6694E43A1F0BB", "reply_text": "Halo dari WA API"}}
              }
            }
          }
        },
        "responses": {
          "200": {"description": "Pesan terkirim", "content": {"application/json": {"example": {"status": true, "data": {"id": "3EB0940AF6694E43A1F0BB", "timestamp": "2026-12-27T03:00:00+07:00", "to": "6281234567890@s.whatsapp.net"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/image": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim gambar",
        "description": "Kirim gambar dari image_url atau image_base64 (boleh data URL data:image/png;base64,...). Pilih salah satu sumber. Caption opsional, field reply opsional.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/SendImageRequest"},
              "examples": {
                "url": {"summary": "Dari URL", "value": {"to": "6281234567890", "image_url": "https://example.com/foto.jpg", "caption": "Foto"}},
                "base64": {"summary": "Dari base64", "value": {"to": "6281234567890", "image_base64": "data:image/png;base64,iVBORw0KGgo...", "caption": "Foto"}}
              }
            }
          }
        },
        "responses": {
          "200": {"description": "Gambar terkirim", "content": {"application/json": {"example": {"status": true, "data": {"id": "3EB0A4121C132FC75B085C", "timestamp": "2026-12-27T03:00:00+07:00", "to": "6281234567890@s.whatsapp.net", "type": "image"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/media": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim media lengkap",
        "description": "Kirim media: type = image / video / audio / document. Sumber url atau base64 (pilih salah satu; base64 boleh data URL). Opsional caption, filename, mime_type, dan field reply. Watermark ditambahkan ke caption bila aktif.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/SendMediaRequest"},
              "examples": {
                "dokumen_url": {"summary": "Dokumen dari URL", "value": {"to": "6281234567890", "type": "document", "url": "https://example.com/laporan.pdf", "filename": "laporan.pdf", "caption": "Laporan bulanan"}},
                "audio_base64": {"summary": "Audio dari base64", "value": {"to": "6281234567890", "type": "audio", "base64": "aGVsbG8=", "mime_type": "audio/mpeg", "filename": "sapaan.mp3"}}
              }
            }
          }
        },
        "responses": {
          "200": {"description": "Media terkirim", "content": {"application/json": {"example": {"status": true, "data": {"id": "3EB0AA9A073B33CD0FE1D8", "timestamp": "2026-12-27T03:00:00+07:00", "to": "6281234567890@s.whatsapp.net", "type": "document", "filename": "laporan.pdf"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/video": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim video (alias)",
        "description": "Alias /api/send/media dengan type=video. Field url/video_url atau base64/video_base64. Caption dan field reply opsional.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "url": {"type": "string"}, "video_url": {"type": "string"}, "base64": {"type": "string"}, "video_base64": {"type": "string"}, "caption": {"type": "string"}, "mime_type": {"type": "string"}, "reply_to": {"type": "string"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "url": "https://example.com/video.mp4", "caption": "Video"}
            }
          }
        },
        "responses": {
          "200": {"description": "Video terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "type": "video", "id": "3EB0...", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/audio": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim audio (alias)",
        "description": "Alias /api/send/media dengan type=audio. Field url/audio_url atau base64/audio_base64.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "url": {"type": "string"}, "audio_url": {"type": "string"}, "base64": {"type": "string"}, "audio_base64": {"type": "string"}, "mime_type": {"type": "string"}, "reply_to": {"type": "string"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "url": "https://example.com/suara.mp3"}
            }
          }
        },
        "responses": {
          "200": {"description": "Audio terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "type": "audio", "id": "3EB0...", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/document": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim dokumen (alias)",
        "description": "Alias /api/send/media dengan type=document. Field url/document_url atau base64/document_base64, plus filename, caption, mime_type.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "url": {"type": "string"}, "document_url": {"type": "string"}, "base64": {"type": "string"}, "document_base64": {"type": "string"}, "filename": {"type": "string"}, "caption": {"type": "string"}, "mime_type": {"type": "string"}, "reply_to": {"type": "string"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "url": "https://example.com/laporan.pdf", "filename": "laporan.pdf", "caption": "Laporan"}
            }
          }
        },
        "responses": {
          "200": {"description": "Dokumen terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "type": "document", "id": "3EB0...", "timestamp": "2026-12-27T03:00:00+07:00", "filename": "laporan.pdf"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/link-preview": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim teks dengan link preview",
        "description": "Mengirim pesan teks (ExtendedTextMessage) dengan preview tautan kustom: title, description, url/matched_text. Bila message kosong, dipakai url/matched_text.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "message": {"type": "string", "example": "Cek website ini https://example.com"}, "url": {"type": "string", "example": "https://example.com"}, "title": {"type": "string", "example": "Contoh Website"}, "description": {"type": "string", "example": "Deskripsi tautan"}, "matched_text": {"type": "string"}, "reply_to": {"type": "string"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "message": "Cek https://example.com", "url": "https://example.com", "title": "Contoh Website", "description": "Deskripsi tautan"}
            }
          }
        },
        "responses": {
          "200": {"description": "Terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "id": "3EB0...", "timestamp": "2026-12-27T03:00:00+07:00", "preview": {"title": "Contoh Website", "description": "Deskripsi tautan", "matched_text": "https://example.com", "url": "https://example.com"}}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/bulk": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim pesan massal",
        "description": "Kirim ke banyak tujuan (maksimal 100) dengan jeda agar tidak diblokir. Format 1: to (array) + message. Format 2: items [{to, message, type, url, base64, caption, filename, mime_type, reply_to, reply_text, reply_participant}] untuk pesan berbeda / media / reply per tujuan. delay_ms opsional (default 1500 ms). Kegagalan satu tujuan tidak menghentikan tujuan lain.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/SendBulkRequest"},
              "examples": {
                "satu_pesan": {"summary": "Satu pesan ke banyak nomor", "value": {"to": ["6281234567890", "6289876543210"], "message": "Halo semua", "delay_ms": 1500}},
                "items": {"summary": "Pesan berbeda per tujuan", "value": {"items": [{"to": "6281234567890", "message": "Halo A"}, {"to": "6289876543210", "message": "Halo B"}], "delay_ms": 1500}},
                "media": {"summary": "Media + reply per item", "value": {"items": [{"to": "6281234567890", "type": "image", "url": "https://example.com/a.jpg", "caption": "Foto A"}, {"to": "6289876543210", "message": "Balasan", "reply_to": "3EB0..."}], "delay_ms": 1500}}
              }
            }
          }
        },
        "responses": {
          "200": {"description": "Hasil per tujuan", "content": {"application/json": {"example": {"status": true, "data": {"total": 2, "sent": 1, "failed": 1, "results": [{"to": "6281234567890", "ok": true, "jid": "6281234567890@s.whatsapp.net", "id": "3EB0E5DD92B874171D3C61"}, {"to": "6289876543210", "ok": false, "error": "pesan (message) wajib diisi"}]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/check": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Cek nomor WhatsApp",
        "description": "Cek apakah nomor-nomor terdaftar di WhatsApp.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/CheckRequest"},
              "example": {"phones": ["6281234567890", "6289876543210"]}
            }
          }
        },
        "responses": {
          "200": {"description": "Hasil cek nomor", "content": {"application/json": {"example": {"status": true, "data": [{"query": "6281234567890", "jid": "6281234567890@s.whatsapp.net", "is_on_whatsapp": true}]}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Daftar grup",
        "description": "Daftar grup WhatsApp yang diikuti.",
        "responses": {
          "200": {"description": "Daftar grup", "content": {"application/json": {"example": {"status": true, "data": [{"jid": "120363012345678901@g.us", "name": "Grup Contoh", "topic": "", "participant_count": 10, "is_locked": false, "is_announce": false}]}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/create": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Buat grup",
        "description": "Membuat grup baru dengan daftar peserta (nomor 628... atau JID). Nama maksimal 25 karakter.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/CreateGroupRequest"},
              "example": {"name": "Grup Baru", "participants": ["6281234567890", "6289876543210"]}
            }
          }
        },
        "responses": {
          "200": {"description": "Grup dibuat", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "name": "Grup Baru", "topic": "", "owner": "6285161122953@s.whatsapp.net", "participant_count": 3, "participants": [], "is_locked": false, "is_announce": false, "is_community": false}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/info": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Info grup",
        "description": "Detail satu grup beserta daftar peserta (JID, phone_number, lid, is_admin, is_super_admin).",
        "parameters": [
          {"name": "jid", "in": "query", "required": true, "description": "JID grup (...@g.us)", "schema": {"type": "string"}, "example": "120363012345678901@g.us"}
        ],
        "responses": {
          "200": {"description": "Info grup", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "name": "Grup Contoh", "topic": "", "owner": "6281234567890@s.whatsapp.net", "participant_count": 3, "participants": [{"jid": "6281234567890@s.whatsapp.net", "phone_number": "6281234567890@s.whatsapp.net", "lid": "", "is_admin": true, "is_super_admin": true}], "is_locked": false, "is_announce": false, "is_community": false}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/participants": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Ubah peserta grup",
        "description": "Menambah, mengeluarkan, mempromosikan, atau menurunkan peserta grup. action: add | remove | promote | demote.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/GroupParticipantsRequest"},
              "example": {"jid": "120363012345678901@g.us", "action": "add", "participants": ["6281234567890"]}
            }
          }
        },
        "responses": {
          "200": {"description": "Hasil perubahan peserta", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "action": "add", "updated": [{"jid": "6281234567890@s.whatsapp.net", "error": 0}]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/name": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Ubah nama grup",
        "description": "Mengubah nama grup.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "name": {"type": "string"}}, "required": ["jid", "name"]}, "example": {"jid": "120363012345678901@g.us", "name": "Nama Baru"}}}
        },
        "responses": {
          "200": {"description": "Nama diubah", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "name": "Nama Baru", "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/topic": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Ubah deskripsi grup",
        "description": "Mengubah topik/deskripsi grup.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "topic": {"type": "string"}}, "required": ["jid"]}, "example": {"jid": "120363012345678901@g.us", "topic": "Topik grup"}}}
        },
        "responses": {
          "200": {"description": "Topik diubah", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "topic": "Topik grup", "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/settings": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Pengaturan grup",
        "description": "Mengubah pengaturan grup: is_locked (hanya admin bisa edit info) dan/atau is_announce (hanya admin bisa kirim pesan).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "is_locked": {"type": "boolean"}, "is_announce": {"type": "boolean"}}, "required": ["jid"]}, "example": {"jid": "120363012345678901@g.us", "is_locked": true, "is_announce": false}}}
        },
        "responses": {
          "200": {"description": "Pengaturan diubah", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "is_locked": true, "is_announce": false}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/photo": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Foto profil grup",
        "description": "Mengubah foto profil grup dari url atau base64. Kosongkan url dan base64 untuk menghapus foto.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "url": {"type": "string"}, "base64": {"type": "string"}}, "required": ["jid"]}, "example": {"jid": "120363012345678901@g.us", "url": "https://example.com/logo.png"}}}
        },
        "responses": {
          "200": {"description": "Foto diubah", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "picture_id": "123456", "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/invite-link": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Link undangan grup",
        "description": "Mengambil link undangan grup. Isi reset: true untuk mereset link lama.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "reset": {"type": "boolean", "default": false}}, "required": ["jid"]}, "example": {"jid": "120363012345678901@g.us", "reset": false}}}
        },
        "responses": {
          "200": {"description": "Link undangan", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "invite_link": "https://chat.whatsapp.com/abc", "reset": false}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/join": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Join grup via link",
        "description": "Bergabung ke grup memakai link undangan (https://chat.whatsapp.com/...).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"link": {"type": "string"}}, "required": ["link"]}, "example": {"link": "https://chat.whatsapp.com/abc"}}}
        },
        "responses": {
          "200": {"description": "Berhasil join", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "joined": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/leave": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Keluar grup",
        "description": "Keluar dari grup WhatsApp.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}}, "required": ["jid"]}, "example": {"jid": "120363012345678901@g.us"}}}
        },
        "responses": {
          "200": {"description": "Berhasil keluar", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "left": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/profile-picture": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Foto profil",
        "description": "Ambil URL foto profil user atau grup.",
        "parameters": [
          {"name": "jid", "in": "query", "required": true, "description": "JID user/grup, mis. 6281234567890 atau 120363...@g.us", "schema": {"type": "string"}, "example": "6281234567890"},
          {"name": "preview", "in": "query", "required": false, "description": "Minta preview (default true, isi false untuk mematikan)", "schema": {"type": "boolean", "default": true}}
        ],
        "responses": {
          "200": {"description": "URL foto profil", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "url": "https://pps.whatsapp.net/...", "id": "123456"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/user-info": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Info user",
        "description": "Info user: status, picture_id, lid, jumlah device.",
        "parameters": [
          {"name": "jid", "in": "query", "required": true, "description": "JID user, mis. 6281234567890", "schema": {"type": "string"}, "example": "6281234567890"}
        ],
        "responses": {
          "200": {"description": "Info user", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "found": true, "status": "Halo saya pakai WhatsApp", "picture_id": "123456", "lid": "123456789@lid", "device_count": 2}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/events": {
      "get": {
        "tags": ["Event"],
        "summary": "Event terbaru",
        "description": "Buffer event terbaru (message, receipt/delivered/read, qr, logout, dll), maksimal 200 item. Event yang sama juga dikirim ke WEBHOOK_URL bila dikonfigurasi.",
        "responses": {
          "200": {"description": "Daftar event", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "events": [{"type": "receipt", "text": "77219368038461@lid: 3EB0E50A24EB8EE14EA95D (delivered)", "time": "2026-12-27T03:00:00+07:00"}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/webhook": {
      "get": {
        "tags": ["Event"],
        "summary": "Status webhook",
        "description": "Status konfigurasi webhook event: aktif/nonaktif, URL tujuan, status signature, antrean, jumlah terkirim/gagal/retry/dibuang, dan status terakhir. Secret tidak pernah ditampilkan.",
        "responses": {
          "200": {"description": "Status webhook", "content": {"application/json": {"example": {"status": true, "data": {"enabled": true, "url": "https://example.com/webhook", "signed": true, "queued": 0, "sent": 3, "failed": 0, "retried": 0, "dropped": 0, "last_status": 200, "last_error": "", "last_success_at": "2026-12-27T03:00:00+07:00", "last_attempt_at": "2026-12-27T03:00:00+07:00"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/webhook/test": {
      "post": {
        "tags": ["Event"],
        "summary": "Kirim event percobaan ke webhook",
        "description": "Membuat event bertipe test dan memasukkannya ke antrean webhook. Body request tidak diperlukan. Mengembalikan 400 bila WEBHOOK_URL belum diisi.",
        "responses": {
          "200": {"description": "Event percobaan masuk antrean", "content": {"application/json": {"example": {"status": true, "data": {"message": "event percobaan dikirim ke antrean webhook", "event": {"type": "test", "text": "Event percobaan webhook dari WA API", "time": "2026-12-27T03:00:00+07:00"}, "stats": {"enabled": true, "url": "https://example.com/webhook", "signed": true, "queued": 1, "sent": 0, "failed": 0, "retried": 0, "dropped": 0}}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/send/reaction": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Kirim reaction",
        "description": "Memberi reaksi emoji pada pesan tertentu. Isi emoji kosong (\"\") untuk menghapus reaksi. sender = JID pengirim pesan target (opsional; wajib bila target bukan pesan sendiri di grup).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/ReactionRequest"},
              "example": {"to": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB", "emoji": "👍"}
            }
          }
        },
        "responses": {
          "200": {"description": "Reaction terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "message_id": "3EB0940AF6694E43A1F0BB", "reaction": "👍", "id": "3EB0B1...", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/delete": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Hapus pesan",
        "description": "Menghapus (revoke) pesan yang dikirim sendiri, atau pesan orang lain di grup bila bot adalah admin (isi sender dengan JID pengirim pesan).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/TargetMessageRequest"},
              "example": {"to": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB"}
            }
          }
        },
        "responses": {
          "200": {"description": "Pesan dihapus", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "message_id": "3EB0940AF6694E43A1F0BB", "deleted": true, "id": "3EB0C2...", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/edit": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Edit pesan",
        "description": "Mengubah isi pesan teks yang sudah dikirim sendiri. Watermark otomatis ditambahkan bila MESSAGE_WATERMARK aktif.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "message_id": {"type": "string", "example": "3EB0940AF6694E43A1F0BB"}, "message": {"type": "string", "example": "Isi yang diperbarui"}}, "required": ["to", "message_id", "message"]},
              "example": {"to": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB", "message": "Isi yang diperbarui"}
            }
          }
        },
        "responses": {
          "200": {"description": "Pesan diedit", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "message_id": "3EB0940AF6694E43A1F0BB", "id": "3EB0D3...", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/location": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Kirim lokasi",
        "description": "Mengirim pesan lokasi (latitude -90..90, longitude -180..180) dengan nama, alamat, URL, dan komentar opsional.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "latitude": {"type": "number", "example": -6.2088}, "longitude": {"type": "number", "example": 106.8456}, "name": {"type": "string"}, "address": {"type": "string"}, "url": {"type": "string"}, "comment": {"type": "string"}, "reply_to": {"type": "string"}}, "required": ["to", "latitude", "longitude"]},
              "example": {"to": "6281234567890", "latitude": -6.2088, "longitude": 106.8456, "name": "Monas", "address": "Jakarta Pusat"}
            }
          }
        },
        "responses": {
          "200": {"description": "Lokasi terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "type": "location", "id": "3EB0E4...", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/contact": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Kirim kontak (vCard)",
        "description": "Mengirim kartu kontak. Isi display_name + phone (vCard dibuat otomatis), atau isi vcard mentah.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "display_name": {"type": "string", "example": "Budi"}, "phone": {"type": "string", "example": "6289876543210"}, "vcard": {"type": "string"}, "reply_to": {"type": "string"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "display_name": "Budi", "phone": "6289876543210"}
            }
          }
        },
        "responses": {
          "200": {"description": "Kontak terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "type": "contact", "display_name": "Budi", "phone": "6289876543210", "id": "3EB0F5...", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/read": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Kirim read receipt (sudah dibaca)",
        "description": "Menandai satu atau beberapa pesan di chat sebagai sudah dibaca (mengirim read receipt ke pengirim). message_id (satu) atau message_ids (array).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "message_id": {"type": "string"}, "message_ids": {"type": "array", "items": {"type": "string"}}, "sender": {"type": "string"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "message_ids": ["3EB0940AF6694E43A1F0BB"]}
            }
          }
        },
        "responses": {
          "200": {"description": "Read receipt terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "message_ids": ["3EB0940AF6694E43A1F0BB"], "count": 1, "read": true, "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/typing": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Status mengetik",
        "description": "Mengirim status sedang mengetik ke chat. state: composing (default), composing_audio (rekam suara), paused (berhenti mengetik).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "state": {"type": "string", "enum": ["composing", "composing_audio", "paused"], "default": "composing"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "state": "composing"}
            }
          }
        },
        "responses": {
          "200": {"description": "Status terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "state": "composing", "media": "", "sent": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/presence": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Presence online/offline",
        "description": "Mengirim presence available/unavailable untuk perangkat sendiri. Body: {\"online\": true/false} atau {\"state\": \"available\"|\"unavailable\"}. Default online=true.",
        "requestBody": {
          "required": false,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"online": {"type": "boolean", "default": true}, "state": {"type": "string", "enum": ["available", "unavailable"]}}},
              "example": {"online": true}
            }
          }
        },
        "responses": {
          "200": {"description": "Presence terkirim", "content": {"application/json": {"example": {"status": true, "data": {"online": true, "state": "available"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/requests": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Daftar permintaan join grup",
        "description": "Melihat daftar permintaan bergabung ke grup yang menunggu persetujuan admin.",
        "parameters": [
          {"name": "jid", "in": "query", "required": true, "description": "JID grup (...@g.us)", "schema": {"type": "string"}, "example": "120363012345678901@g.us"}
        ],
        "responses": {
          "200": {"description": "Daftar permintaan", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "count": 1, "requests": [{"jid": "6281234567890@s.whatsapp.net", "requested_at": "2026-12-27T03:00:00+07:00"}]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      },
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Setujui / tolak permintaan join grup",
        "description": "Menyetujui (approve) atau menolak (reject) permintaan bergabung ke grup.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"jid": {"type": "string", "example": "120363012345678901@g.us"}, "action": {"type": "string", "enum": ["approve", "reject"]}, "participants": {"type": "array", "items": {"type": "string"}, "example": ["6281234567890"]}}, "required": ["jid", "action", "participants"]},
              "example": {"jid": "120363012345678901@g.us", "action": "approve", "participants": ["6281234567890"]}
            }
          }
        },
        "responses": {
          "200": {"description": "Permintaan diproses", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "action": "approve", "updated": [{"jid": "6281234567890@s.whatsapp.net", "error": ""}]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/approval-mode": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Mode persetujuan join grup",
        "description": "Mengaktifkan / menonaktifkan mode persetujuan saat bergabung ke grup.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"jid": {"type": "string", "example": "120363012345678901@g.us"}, "enabled": {"type": "boolean", "example": true}}, "required": ["jid", "enabled"]},
              "example": {"jid": "120363012345678901@g.us", "enabled": true}
            }
          }
        },
        "responses": {
          "200": {"description": "Mode diubah", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "join_approval_required": true, "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/webhook/deliveries": {
      "get": {
        "tags": ["Event"],
        "summary": "Riwayat pengiriman webhook",
        "description": "Daftar riwayat pengiriman webhook (termasuk dead-letter) yang tersimpan di SQLite. status: pending | sent | dead; type: tipe event.",
        "parameters": [
          {"name": "limit", "in": "query", "schema": {"type": "integer", "default": 50}},
          {"name": "offset", "in": "query", "schema": {"type": "integer", "default": 0}},
          {"name": "status", "in": "query", "schema": {"type": "string"}, "example": "dead"},
          {"name": "type", "in": "query", "schema": {"type": "string"}, "example": "message"}
        ],
        "responses": {
          "200": {"description": "Daftar riwayat webhook", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "limit": 50, "offset": 0, "items": [{"seq": 1, "event_id": "20261227030000-1", "type": "message", "text": "628123: halo", "url": "https://example.com/webhook", "status": "dead", "attempts": 4, "http_status": 500, "error": "webhook membalas HTTP 500", "created_at": "2026-12-27T03:00:00+07:00", "updated_at": "2026-12-27T03:00:22+07:00"}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/webhook/deliveries/{id}": {
      "get": {
        "tags": ["Event"],
        "summary": "Detail riwayat webhook",
        "description": "Detail satu riwayat pengiriman webhook berdasarkan seq atau event_id.",
        "parameters": [
          {"name": "id", "in": "path", "required": true, "description": "seq atau event_id", "schema": {"type": "string"}, "example": "1"}
        ],
        "responses": {
          "200": {"description": "Detail riwayat webhook", "content": {"application/json": {"example": {"status": true, "data": {"seq": 1, "event_id": "20261227030000-1", "type": "message", "text": "628123: halo", "status": "sent", "attempts": 1, "http_status": 200, "payload": "{\"event_id\":\"20261227030000-1\",\"type\":\"message\",\"text\":\"628123: halo\"}", "created_at": "2026-12-27T03:00:00+07:00", "updated_at": "2026-12-27T03:00:01+07:00"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/webhook/retry": {
      "post": {
        "tags": ["Event"],
        "summary": "Kirim ulang webhook dead-letter",
        "description": "Memasukkan ulang riwayat webhook berstatus dead ke antrean pengiriman. Body opsional: {\"seq\": 12} untuk satu baris, atau kosong untuk semua (maks 100).",
        "requestBody": {
          "required": false,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"seq": {"type": "integer"}, "id": {"type": "string"}}},
              "example": {"seq": 12}
            }
          }
        },
        "responses": {
          "200": {"description": "Masuk antrean ulang", "content": {"application/json": {"example": {"status": true, "data": {"requeued": 1, "seq": 12, "stats": {"enabled": true, "queued": 1, "sent": 3, "failed": 1}}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/queue/retry": {
      "post": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Kirim ulang pesan gagal",
        "description": "Mengembalikan pesan berstatus failed menjadi pending lalu memasukkannya kembali ke antrean. Body opsional: {\"seq\": 12} untuk satu pesan, atau kosong untuk semua failed.",
        "requestBody": {
          "required": false,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"seq": {"type": "integer", "example": 12}}},
              "example": {"seq": 12}
            }
          }
        },
        "responses": {
          "200": {"description": "Masuk antrean ulang", "content": {"application/json": {"example": {"status": true, "data": {"requeued": 1, "seq": 12, "stats": {"running": false, "buffered": 1, "resumed": 0, "processed": 1, "sent": 0, "failed": 1}}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/logs": {
      "get": {
        "tags": ["Audit Log"],
        "summary": "Daftar audit log",
        "description": "Audit log akses API (terbaru dulu): waktu, method, path, query, nama key (bukan token), role, status, IP, durasi, ukuran response, user agent.",
        "parameters": [
          {"name": "limit", "in": "query", "schema": {"type": "integer", "default": 50}},
          {"name": "offset", "in": "query", "schema": {"type": "integer", "default": 0}},
          {"name": "method", "in": "query", "schema": {"type": "string"}, "example": "POST"},
          {"name": "path", "in": "query", "schema": {"type": "string"}, "example": "/api/send"},
          {"name": "status", "in": "query", "schema": {"type": "integer"}, "example": 200},
          {"name": "key", "in": "query", "schema": {"type": "string"}, "example": "admin1"},
          {"name": "since", "in": "query", "schema": {"type": "string"}, "example": "2026-12-27"}
        ],
        "responses": {
          "200": {"description": "Daftar audit log", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "limit": 50, "offset": 0, "items": [{"seq": 1, "time": "2026-12-27T03:00:00+07:00", "method": "POST", "path": "/api/send/text", "key_name": "admin1", "role": "admin", "status": 409, "ip": "127.0.0.1", "duration_ms": 2}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      },
      "delete": {
        "tags": ["Audit Log"],
        "summary": "Hapus semua audit log",
        "description": "Menghapus seluruh baris audit log.",
        "responses": {
          "200": {"description": "Berhasil dihapus", "content": {"application/json": {"example": {"status": true, "data": {"deleted": 10}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/logs/{id}": {
      "get": {
        "tags": ["Audit Log"],
        "summary": "Detail audit log",
        "description": "Detail satu baris audit log berdasarkan seq.",
        "parameters": [
          {"name": "id", "in": "path", "required": true, "description": "seq audit log", "schema": {"type": "integer"}, "example": 1}
        ],
        "responses": {
          "200": {"description": "Detail audit log", "content": {"application/json": {"example": {"status": true, "data": {"seq": 1, "time": "2026-12-27T03:00:00+07:00", "method": "POST", "path": "/api/send/text", "key_name": "admin1", "role": "admin", "status": 409, "ip": "127.0.0.1", "duration_ms": 2}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/send/async": {
      "post": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Kirim teks async (antrean)",
        "description": "Memasukkan pesan teks ke antrean background dengan jeda antar pesan (default 1500 ms). Response langsung kembali dengan status pending; status akhir tersimpan di riwayat (GET /api/messages atau GET /api/messages/{id}). Baris pending otomatis dilanjutkan (resume) saat server restart.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "message": {"type": "string", "example": "Halo async"}, "reply_to": {"type": "string"}}, "required": ["to", "message"]},
              "example": {"to": "6281234567890", "message": "Halo async"}
            }
          }
        },
        "responses": {
          "200": {"description": "Masuk antrean", "content": {"application/json": {"example": {"status": true, "data": {"queued": true, "seq": 1, "id": "1", "to": "6281234567890", "status": "pending", "stats": {"running": false, "buffered": 1, "processed": 0, "sent": 0, "failed": 0}}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/queue": {
      "get": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Status antrean",
        "description": "Status antrean async: statistik (running, buffered, processed, sent, failed, last_error, started_at) dan daftar item pending di memori.",
        "responses": {
          "200": {"description": "Status antrean", "content": {"application/json": {"example": {"status": true, "data": {"stats": {"running": true, "buffered": 1, "processed": 5, "sent": 4, "failed": 1, "last_error": "", "started_at": "2026-12-27T03:00:00+07:00"}, "pending": [{"seq": 7, "to": "6281234567890", "message": "Halo"}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/messages": {
      "get": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Riwayat pesan",
        "description": "Daftar riwayat pesan keluar yang tersimpan di SQLite (terbaru dulu). Kolom: seq, id, to, to_jid, type, content, status, error, reply_to, batch_id, receipt, receipt_at, created_at, sent_at.",
        "parameters": [
          {"name": "limit", "in": "query", "description": "Jumlah item (default 50, maks 500)", "schema": {"type": "integer", "default": 50}, "example": 50},
          {"name": "offset", "in": "query", "description": "Offset", "schema": {"type": "integer", "default": 0}, "example": 0},
          {"name": "status", "in": "query", "description": "Filter status: pending / sent / failed", "schema": {"type": "string"}, "example": "sent"},
          {"name": "batch_id", "in": "query", "description": "Filter berdasarkan batch_id (dari /api/send/bulk)", "schema": {"type": "string"}},
          {"name": "to", "in": "query", "description": "Filter berdasarkan tujuan (nomor input atau JID)", "schema": {"type": "string"}, "example": "6281234567890"}
        ],
        "responses": {
          "200": {"description": "Daftar riwayat pesan", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "limit": 50, "offset": 0, "items": [{"seq": 1, "id": "3EB0940AF6694E43A1F0BB", "to": "6281234567890", "to_jid": "6281234567890@s.whatsapp.net", "type": "text", "content": "Halo", "status": "sent", "error": "", "reply_to": "", "batch_id": "", "receipt": "read", "receipt_at": "2026-12-27T03:00:05+07:00", "created_at": "2026-12-27T03:00:00+07:00", "sent_at": "2026-12-27T03:00:00+07:00"}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/messages/{id}": {
      "get": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Detail pesan",
        "description": "Mencari satu pesan di riwayat berdasarkan ID pesan WhatsApp (field id dari response kirim) atau seq (angka).",
        "parameters": [
          {"name": "id", "in": "path", "required": true, "description": "ID pesan WhatsApp atau seq", "schema": {"type": "string"}, "example": "3EB0940AF6694E43A1F0BB"}
        ],
        "responses": {
          "200": {"description": "Detail pesan", "content": {"application/json": {"example": {"status": true, "data": {"seq": 1, "id": "3EB0940AF6694E43A1F0BB", "to": "6281234567890", "to_jid": "6281234567890@s.whatsapp.net", "type": "text", "content": "Halo", "status": "sent", "receipt": "delivered", "receipt_at": "2026-12-27T03:00:05+07:00", "created_at": "2026-12-27T03:00:00+07:00", "sent_at": "2026-12-27T03:00:00+07:00"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/send/sticker": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim stiker",
        "description": "Mengirim stiker WebP dari URL atau base64. Dimensi dibaca otomatis dari header WebP (fallback 512x512).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "url": {"type": "string"}, "base64": {"type": "string", "description": "Stiker WebP base64 atau data URL"}, "mime_type": {"type": "string", "example": "image/webp"}, "reply_to": {"type": "string"}, "reply_text": {"type": "string"}, "reply_participant": {"type": "string"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "url": "https://example.com/sticker.webp"}
            }
          }
        },
        "responses": {
          "200": {"description": "Stiker terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "type": "sticker", "width": 512, "height": 512, "id": "3EB0940AF6694E43A1F0BB", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/poll": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim poll",
        "description": "Membuat dan mengirim pesan poll. Minimal 2 opsi; selectable_count = jumlah opsi yang bisa dipilih (default 1).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "name": {"type": "string", "description": "Pertanyaan poll (alias: question)", "example": "Makan siang apa?"}, "options": {"type": "array", "items": {"type": "string"}, "example": ["Nasi goreng", "Mie ayam"]}, "selectable_count": {"type": "integer", "default": 1}, "reply_to": {"type": "string"}, "reply_text": {"type": "string"}, "reply_participant": {"type": "string"}}, "required": ["to", "name", "options"]},
              "example": {"to": "6281234567890", "name": "Makan siang apa?", "options": ["Nasi goreng", "Mie ayam"], "selectable_count": 1}
            }
          }
        },
        "responses": {
          "200": {"description": "Poll terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "type": "poll", "name": "Makan siang apa?", "options": ["Nasi goreng", "Mie ayam"], "selectable_count": 1, "id": "3EB0940AF6694E43A1F0BB", "timestamp": "2026-12-27T03:00:00+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/poll-vote": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim suara poll",
        "description": "Mengirim suara untuk pesan poll tertentu. poll_sender default = chat tujuan. timestamp opsional (RFC3339 atau unix detik).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "poll_id": {"type": "string", "example": "3EB0940AF6694E43A1F0BB"}, "poll_sender": {"type": "string"}, "options": {"type": "array", "items": {"type": "string"}, "example": ["Nasi goreng"]}, "option": {"type": "string", "description": "Satu opsi (alternatif options)"}, "timestamp": {"type": "string"}}, "required": ["to", "poll_id", "options"]},
              "example": {"to": "6281234567890", "poll_id": "3EB0940AF6694E43A1F0BB", "options": ["Nasi goreng"]}
            }
          }
        },
        "responses": {
          "200": {"description": "Suara terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "poll_id": "3EB0940AF6694E43A1F0BB", "options": ["Nasi goreng"], "id": "3EB0940AF6694E43A1F0BC", "timestamp": "2026-12-27T03:00:05+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/disappearing": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Atur pesan sementara satu chat",
        "description": "Mengatur timer disappearing message untuk satu chat. timer: 0/off, 1d, 7d, 90d, 24h, 3600s (kosong = 7 hari).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"to": {"type": "string", "example": "6281234567890"}, "timer": {"type": "string", "example": "7d"}}, "required": ["to"]},
              "example": {"to": "6281234567890", "timer": "7d"}
            }
          }
        },
        "responses": {
          "200": {"description": "Timer diatur", "content": {"application/json": {"example": {"status": true, "data": {"chat": "6281234567890@s.whatsapp.net", "timer": "7d", "seconds": 604800, "enabled": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/disappearing/default": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Atur pesan sementara default",
        "description": "Mengatur timer disappearing message default akun.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"timer": {"type": "string", "example": "7d"}}},
              "example": {"timer": "7d"}
            }
          }
        },
        "responses": {
          "200": {"description": "Timer default diatur", "content": {"application/json": {"example": {"status": true, "data": {"timer": "7d", "seconds": 604800, "enabled": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/call/reject": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Tolak panggilan masuk",
        "description": "Menolak panggilan WhatsApp masuk. Gunakan call_from/from (JID penerima panggilan) dan call_id dari event panggilan.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"from": {"type": "string", "example": "6281234567890"}, "call_id": {"type": "string", "example": "ABC123"}}, "required": ["from", "call_id"]},
              "example": {"from": "6281234567890", "call_id": "ABC123"}
            }
          }
        },
        "responses": {
          "200": {"description": "Panggilan ditolak", "content": {"application/json": {"example": {"status": true, "data": {"from": "6281234567890@s.whatsapp.net", "call_id": "ABC123", "rejected": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/presence/subscribe": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Berlangganan presence pengguna",
        "description": "Berlangganan update presence (online/offline/last seen) untuk satu JID. Event masuk bertipe presence / chat_presence.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"jid": {"type": "string", "example": "6281234567890"}}, "required": ["jid"]},
              "example": {"jid": "6281234567890"}
            }
          }
        },
        "responses": {
          "200": {"description": "Berhasil berlangganan", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "subscribed": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/privacy": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Lihat pengaturan privasi",
        "description": "Mengambil pengaturan privasi akun (group_add, last_seen, status, profile, read_receipts, call_add, online, messages, defense, stickers). Query refresh=true untuk memaksa ambil ulang dari server.",
        "parameters": [
          {"name": "refresh", "in": "query", "schema": {"type": "boolean"}, "description": "true = abaikan cache"}
        ],
        "responses": {
          "200": {"description": "Pengaturan privasi", "content": {"application/json": {"example": {"status": true, "data": {"group_add": "all", "last_seen": "contacts", "status": "contacts", "profile": "all", "read_receipts": "all", "call_add": "all", "online": "all", "messages": "all", "defense": "off", "stickers": "all"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      },
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Ubah pengaturan privasi",
        "description": "Mengubah satu pengaturan privasi. name: group_add, last_seen, status, profile, read_receipts, call_add, online, messages, defense, stickers. value: all, contacts, contact_allowlist, contact_blacklist, match_last_seen, known, none, on_standard, off.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"name": {"type": "string", "example": "read_receipts"}, "value": {"type": "string", "example": "all"}}, "required": ["name", "value"]},
              "example": {"name": "read_receipts", "value": "all"}
            }
          }
        },
        "responses": {
          "200": {"description": "Pengaturan privasi diperbarui", "content": {"application/json": {"example": {"status": true, "data": {"read_receipts": "all", "name": "read_receipts", "value": "all", "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/status-privacy": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Privasi status",
        "description": "Daftar pengaturan siapa yang bisa melihat status WhatsApp (contacts/blacklist/whitelist).",
        "responses": {
          "200": {"description": "Privasi status", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "items": [{"type": "contacts", "is_default": true, "count": 0}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/status-message": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Buat status (story) WhatsApp",
        "description": "Membuat status WhatsApp terbaru berupa teks dan/atau emoji. duration dalam detik (opsional, 0 = default 24 jam).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"text": {"type": "string", "example": "Halo semua"}, "emoji": {"type": "string", "example": "😀"}, "duration": {"type": "integer", "example": 86400}}},
              "example": {"text": "Halo semua"}
            }
          }
        },
        "responses": {
          "200": {"description": "Status dibuat", "content": {"application/json": {"example": {"status": true, "data": {"text": "Halo semua", "emoji": "", "duration": 0, "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/contact-qr": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Link QR kontak akun",
        "description": "Mengambil link QR kontak akun ini. Query revoke=true untuk mereset link.",
        "parameters": [{"name": "revoke", "in": "query", "schema": {"type": "boolean"}}],
        "responses": {
          "200": {"description": "Link QR kontak", "content": {"application/json": {"example": {"status": true, "data": {"link": "https://wa.me/qr/XXXX", "revoke": false}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/contact-qr/resolve": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Baca link QR kontak",
        "description": "Mengubah kode/link QR kontak menjadi JID tujuan.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"code": {"type": "string", "example": "XXXX"}}, "required": ["code"]},
              "example": {"code": "XXXX"}
            }
          }
        },
        "responses": {
          "200": {"description": "Tujuan QR kontak", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "type": "contact", "push_name": "Budi"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/business/profile": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Profil bisnis",
        "description": "Mengambil profil bisnis WhatsApp untuk JID/nomor tertentu.",
        "parameters": [{"name": "jid", "in": "query", "required": true, "schema": {"type": "string"}, "example": "6281234567890"}],
        "responses": {
          "200": {"description": "Profil bisnis", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "found": true, "address": "Jakarta", "email": "info@example.com", "categories": ["Toko"], "profile_options": {}, "business_hours_tz": "Asia/Jakarta", "business_hours_count": 0}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/business/resolve-link": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Baca link bisnis wa.me/message",
        "description": "Mengubah kode link wa.me/message menjadi tujuan bisnis.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"code": {"type": "string", "example": "XXXX"}}, "required": ["code"]},
              "example": {"code": "XXXX"}
            }
          }
        },
        "responses": {
          "200": {"description": "Tujuan link bisnis", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "push_name": "Toko", "verified_name": "Toko Resmi", "is_signed": true, "verified_level": "high", "message": "Halo"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/orders/details": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Detail pesanan",
        "description": "Mengambil detail pesanan dari order_id dan token pesanan WhatsApp.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"order_id": {"type": "string"}, "token": {"type": "string"}}, "required": ["order_id", "token"]},
              "example": {"order_id": "123", "token": "abc"}
            }
          }
        },
        "responses": {
          "200": {"description": "Detail pesanan", "content": {"application/json": {"example": {"status": true, "data": {"id": "123", "created_at": "2026-12-27T03:00:00Z", "catalog_id": "1", "price": {"subtotal": 10000, "total": 10000, "currency": "IDR", "price_status": "default"}, "products": []}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/devices": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Daftar perangkat pengguna",
        "description": "Mengambil daftar device JID milik pengguna WhatsApp tertentu.",
        "parameters": [{"name": "jid", "in": "query", "required": true, "schema": {"type": "string"}, "example": "6281234567890"}],
        "responses": {
          "200": {"description": "Daftar perangkat", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "count": 1, "devices": ["6281234567890:0@s.whatsapp.net"]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/bots": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Daftar bot WhatsApp",
        "description": "Daftar bot Meta AI / bot WhatsApp yang tersedia (GetBotListV2).",
        "responses": {
          "200": {"description": "Daftar bot", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "items": [{"jid": "123@bot", "persona_id": "meta_ai"}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/bots/profiles": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Profil bot WhatsApp",
        "description": "Profil detail daftar bot WhatsApp yang tersedia.",
        "responses": {
          "200": {"description": "Profil bot", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "items": [{"jid": "123@bot", "name": "Meta AI", "description": "Asisten AI", "is_default": true}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/push/config": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Konfigurasi push notification server",
        "description": "Mengambil konfigurasi push notification dari server WhatsApp.",
        "responses": {
          "200": {"description": "Konfigurasi push", "content": {"application/json": {"example": {"status": true, "data": {"found": true, "tag": "config", "attrs": {}, "content": ""}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/push/register": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Daftarkan push notification",
        "description": "Mendaftarkan token FCM (type=fcm, token) atau web push (type=web, endpoint, auth, p256dh).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"type": {"type": "string", "enum": ["fcm", "web"]}, "token": {"type": "string"}, "endpoint": {"type": "string"}, "auth": {"type": "string"}, "p256dh": {"type": "string"}}, "required": ["type"]},
              "example": {"type": "fcm", "token": "token-fcm"}
            }
          }
        },
        "responses": {
          "200": {"description": "Terdaftar", "content": {"application/json": {"example": {"status": true, "data": {"type": "fcm", "registered": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/receipt/force-active": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Paksa delivery receipt aktif",
        "description": "Mengaktifkan/menonaktifkan pengiriman delivery receipt aktif (SetForceActiveDeliveryReceipts).",
        "requestBody": {
          "required": false,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"active": {"type": "boolean", "default": true}}},
              "example": {"active": true}
            }
          }
        },
        "responses": {
          "200": {"description": "Diatur", "content": {"application/json": {"example": {"status": true, "data": {"force_active_delivery_receipts": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/send/receipt": {
      "post": {
        "tags": ["Aksi Pesan"],
        "summary": "Kirim receipt manual",
        "description": "Mengirim receipt protokol untuk satu message_id (type: delivered/read/played/sender).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"message_id": {"type": "string"}, "type": {"type": "string", "enum": ["delivered", "read", "played", "sender"], "default": "delivered"}}, "required": ["message_id"]},
              "example": {"message_id": "3EB0940AF6694E43A1F0BB", "type": "read"}
            }
          }
        },
        "responses": {
          "200": {"description": "Receipt terkirim", "content": {"application/json": {"example": {"status": true, "data": {"message_id": "3EB0940AF6694E43A1F0BB", "type": "read", "sent": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/blocklist": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Daftar kontak diblokir",
        "description": "Mengambil daftar kontak yang diblokir. Query dhash opsional untuk sinkronisasi.",
        "parameters": [{"name": "dhash", "in": "query", "schema": {"type": "string"}}],
        "responses": {
          "200": {"description": "Daftar blokir", "content": {"application/json": {"example": {"status": true, "data": {"addressing_mode": "pn", "dhash": "123", "count": 1, "items": [{"jid": "6281234567890@s.whatsapp.net", "lid": "", "phone": "6281234567890@s.whatsapp.net", "active": true}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      },
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Blokir / buka blokir kontak",
        "description": "Menambah atau menghapus kontak dari daftar blokir. action: block | unblock.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"jid": {"type": "string"}, "action": {"type": "string", "enum": ["block", "unblock"]}, "dhash": {"type": "string"}}, "required": ["jid", "action"]},
              "example": {"jid": "6281234567890", "action": "block"}
            }
          }
        },
        "responses": {
          "200": {"description": "Daftar blokir diperbarui", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "action": "block", "updated": true, "dhash": "123", "count": 1}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/member-add-mode": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Atur mode tambah anggota grup",
        "description": "Mengatur siapa yang boleh menambah anggota: admin (admin_add) atau semua anggota (all_member_add).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "mode": {"type": "string", "enum": ["admin", "all"]}}, "required": ["jid", "mode"]}, "example": {"jid": "120363012345678901@g.us", "mode": "all"}}}
        },
        "responses": {
          "200": {"description": "Diatur", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "member_add_mode": "all_member_add", "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/description": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Ubah deskripsi grup",
        "description": "Mengubah deskripsi grup.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "description": {"type": "string"}}, "required": ["jid", "description"]}, "example": {"jid": "120363012345678901@g.us", "description": "Grup komunitas"}}}
        },
        "responses": {
          "200": {"description": "Diubah", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "description": "Grup komunitas", "updated": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/info-from-link": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Info grup dari link undangan",
        "description": "Mengambil info grup dari link undangan (https://chat.whatsapp.com/XXXX) tanpa bergabung.",
        "parameters": [{"name": "link", "in": "query", "required": true, "schema": {"type": "string"}, "example": "https://chat.whatsapp.com/XXXX"}],
        "responses": {
          "200": {"description": "Info grup", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "name": "Grup"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/info-from-invite": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Info grup dari data undangan",
        "description": "Mengambil info grup memakai data undangan (group invite message): jid, inviter, code, expiration.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "inviter": {"type": "string"}, "code": {"type": "string"}, "expiration": {"type": "integer"}}, "required": ["jid", "inviter", "code"]}, "example": {"jid": "120363012345678901@g.us", "inviter": "6281234567890", "code": "ABCDEF", "expiration": 0}}}
        },
        "responses": {
          "200": {"description": "Info grup", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "name": "Grup"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/join-invite": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Gabung grup dengan data undangan",
        "description": "Bergabung ke grup memakai data undangan (group invite message): jid, inviter, code, expiration.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"jid": {"type": "string"}, "inviter": {"type": "string"}, "code": {"type": "string"}, "expiration": {"type": "integer"}}, "required": ["jid", "inviter", "code"]}, "example": {"jid": "120363012345678901@g.us", "inviter": "6281234567890", "code": "ABCDEF", "expiration": 0}}}
        },
        "responses": {
          "200": {"description": "Bergabung", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "joined": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/sub-groups": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Daftar sub-grup komunitas",
        "description": "Mengambil daftar sub-grup dari JID komunitas.",
        "parameters": [{"name": "jid", "in": "query", "required": true, "schema": {"type": "string"}, "example": "120363012345678901@g.us"}],
        "responses": {
          "200": {"description": "Daftar sub-grup", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "count": 1, "groups": [{"jid": "123@g.us", "name": "Sub", "is_default_sub": true}]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/linked-participants": {
      "get": {
        "tags": ["Kontak & Grup"],
        "summary": "Peserta semua grup terhubung",
        "description": "Mengambil daftar peserta dari semua grup yang terhubung ke komunitas.",
        "parameters": [{"name": "jid", "in": "query", "required": true, "schema": {"type": "string"}, "example": "120363012345678901@g.us"}],
        "responses": {
          "200": {"description": "Daftar peserta", "content": {"application/json": {"example": {"status": true, "data": {"jid": "120363012345678901@g.us", "count": 1, "participants": ["6281234567890@s.whatsapp.net"]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/link": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Tautkan sub-grup ke komunitas",
        "description": "Menautkan sub-grup (child) ke komunitas induk (parent).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"parent": {"type": "string"}, "child": {"type": "string"}}, "required": ["parent", "child"]}, "example": {"parent": "120363012345678901@g.us", "child": "120363012345678902@g.us"}}}
        },
        "responses": {
          "200": {"description": "Tertaut", "content": {"application/json": {"example": {"status": true, "data": {"parent": "120363012345678901@g.us", "child": "120363012345678902@g.us", "linked": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/groups/unlink": {
      "post": {
        "tags": ["Kontak & Grup"],
        "summary": "Lepas sub-grup dari komunitas",
        "description": "Melepas tautan sub-grup (child) dari komunitas induk (parent).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"parent": {"type": "string"}, "child": {"type": "string"}}, "required": ["parent", "child"]}, "example": {"parent": "120363012345678901@g.us", "child": "120363012345678902@g.us"}}}
        },
        "responses": {
          "200": {"description": "Tautan dilepas", "content": {"application/json": {"example": {"status": true, "data": {"parent": "120363012345678901@g.us", "child": "120363012345678902@g.us", "unlinked": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/media/download": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Unduh media dari pesan masuk",
        "description": "Mengunduh media dari pesan masuk yang tersimpan di inbox (id/seq/message_id) atau dari protobuf waE2E.Message base64 (proto_base64). Set to_file=true + path untuk menyimpan ke file di server. Bila type kosong, tipe media dideteksi otomatis.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"type": "object", "properties": {"id": {"type": "string", "description": "seq atau message_id pesan inbox"}, "message_id": {"type": "string"}, "proto_base64": {"type": "string", "description": "Protobuf waE2E.Message base64"}, "type": {"type": "string", "enum": ["image", "video", "audio", "document", "sticker"]}, "thumbnail": {"type": "boolean", "default": false}, "to_file": {"type": "boolean", "default": false}, "path": {"type": "string", "description": "Path file di server bila to_file=true"}}, "required": []},
              "example": {"id": "1", "type": "image"}
            }
          }
        },
        "responses": {
          "200": {"description": "Media berhasil diunduh", "content": {"application/json": {"example": {"status": true, "data": {"id": "3EB0940AF6694E43A1F0BB", "seq": 1, "media_type": "image", "mimetype": "image/jpeg", "size": 12345, "base64": "..."}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/media/download-path": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Unduh media hanya dengan direct_path",
        "description": "Mengunduh media dengan direct_path tanpa media key lengkap (DownloadMediaWithOnlyPath).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"direct_path": {"type": "string"}}, "required": ["direct_path"]}, "example": {"direct_path": "/v/t62.7118-24/xxx"}}}
        },
        "responses": {
          "200": {"description": "Media diunduh", "content": {"application/json": {"example": {"status": true, "data": {"direct_path": "/v/t62.7118-24/xxx", "size": 12345, "base64": "..."}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/media/delete": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Hapus media di server WhatsApp",
        "description": "Menghapus media yang sudah diunggah (DeleteMedia). media_type: image/video/audio/document; file_enc_sha256 base64; enc_handle opsional.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"media_type": {"type": "string", "enum": ["image", "video", "audio", "document"]}, "direct_path": {"type": "string"}, "file_enc_sha256": {"type": "string"}, "enc_handle": {"type": "string"}}, "required": ["media_type", "direct_path", "file_enc_sha256"]}, "example": {"media_type": "image", "direct_path": "/v/t62.7118-24/xxx", "file_enc_sha256": "AAAA"}}}
        },
        "responses": {
          "200": {"description": "Media dihapus", "content": {"application/json": {"example": {"status": true, "data": {"media_type": "image", "direct_path": "/v/t62.7118-24/xxx", "deleted": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/media/retry": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim media retry receipt",
        "description": "Meminta server mengirim ulang media untuk pesan tertentu (SendMediaRetryReceipt). Media key base64 dari proto pesan.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"chat": {"type": "string"}, "sender": {"type": "string"}, "message_id": {"type": "string"}, "is_from_me": {"type": "boolean"}, "media_key": {"type": "string"}}, "required": ["chat", "message_id", "media_key"]}, "example": {"chat": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB", "media_key": "AAAA"}}}
        },
        "responses": {
          "200": {"description": "Retry terkirim", "content": {"application/json": {"example": {"status": true, "data": {"chat": "6281234567890@s.whatsapp.net", "sender": "6281234567890@s.whatsapp.net", "message_id": "3EB0940AF6694E43A1F0BB", "sent": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/chats": {
      "get": {
        "tags": ["Chat"],
        "summary": "Daftar chat WhatsApp",
        "description": "Daftar chat pribadi dan grup (gaya WhatsApp) beserta pesan terakhir, unread, pinned. Sumber: inbox_messages, riwayat keluar, sinkronisasi riwayat, dan daftar grup yang diikuti. Query: q (cari nama/pesan), limit.",
        "parameters": [
          {"name": "q", "in": "query", "schema": {"type": "string"}, "description": "Pencarian nama, JID, atau pesan terakhir"},
          {"name": "limit", "in": "query", "schema": {"type": "integer", "default": 100}, "example": 100}
        ],
        "responses": {
          "200": {"description": "Daftar chat", "content": {"application/json": {"example": {"status": true, "data": {"total": 2, "connected": true, "chats": [{"jid": "6281234567890@s.whatsapp.net", "name": "Budi", "is_group": false, "last_message": "Halo", "last_message_type": "text", "last_message_at": "2026-12-27T03:00:00Z", "last_from_me": false, "unread": 1, "pinned": false, "archived": false}, {"jid": "120363012345678901@g.us", "name": "Grup Contoh", "is_group": true, "last_message": "Rapat jam 3", "last_from_me": true, "unread": 0, "pinned": false, "archived": false}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/chats/messages": {
      "get": {
        "tags": ["Chat"],
        "summary": "Pesan dalam chat",
        "description": "Pesan pada satu chat (pribadi atau grup) urut lama ke baru, gabungan pesan masuk dan keluar.",
        "parameters": [
          {"name": "chat", "in": "query", "required": true, "schema": {"type": "string"}, "example": "6281234567890@s.whatsapp.net"},
          {"name": "limit", "in": "query", "schema": {"type": "integer", "default": 50}, "example": 50}
        ],
        "responses": {
          "200": {"description": "Pesan chat", "content": {"application/json": {"example": {"status": true, "data": {"chat": "6281234567890@s.whatsapp.net", "total": 2, "connected": true, "messages": [{"seq": 1, "id": "3EB0940AF6694E43A1F0BB", "chat": "6281234567890@s.whatsapp.net", "sender": "6281234567890@s.whatsapp.net", "sender_name": "Budi", "from_me": false, "is_group": false, "type": "text", "text": "Halo", "timestamp": "2026-12-27T03:00:00Z"}]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/chats/info": {
      "get": {
        "tags": ["Chat"],
        "summary": "Info chat / grup",
        "description": "Detail satu chat. Untuk grup menyertakan info grup dan daftar anggota (nama, JID, admin).",
        "parameters": [
          {"name": "chat", "in": "query", "required": true, "schema": {"type": "string"}, "example": "120363012345678901@g.us"}
        ],
        "responses": {
          "200": {"description": "Info chat", "content": {"application/json": {"example": {"status": true, "data": {"jid": "6281234567890@s.whatsapp.net", "name": "Budi", "is_group": false, "phone": "6281234567890", "push_name": "Budi"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/chats/read": {
      "post": {
        "tags": ["Chat"],
        "summary": "Tandai chat dibaca",
        "description": "Mengosongkan hitungan belum dibaca (unread) untuk satu chat.",
        "requestBody": {"required": true, "content": {"application/json": {"example": {"chat": "6281234567890@s.whatsapp.net"}}}},
        "responses": {
          "200": {"description": "Chat ditandai dibaca", "content": {"application/json": {"example": {"status": true, "data": {"chat": "6281234567890@s.whatsapp.net", "unread": 0}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/inbox": {
      "get": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Daftar pesan masuk",
        "description": "Daftar pesan masuk yang tersimpan di tabel inbox_messages (terbaru dulu). Filter query: chat, type, q, limit, offset.",
        "parameters": [
          {"name": "limit", "in": "query", "schema": {"type": "integer", "default": 50}, "example": 50},
          {"name": "offset", "in": "query", "schema": {"type": "integer", "default": 0}, "example": 0},
          {"name": "chat", "in": "query", "schema": {"type": "string"}, "description": "Filter nomor/JID chat atau pengirim"},
          {"name": "type", "in": "query", "schema": {"type": "string"}, "description": "Filter message_type (text, image, poll, reaction, dll)"},
          {"name": "q", "in": "query", "schema": {"type": "string"}, "description": "Pencarian teks/caption/filename/push_name"}
        ],
        "responses": {
          "200": {"description": "Daftar pesan masuk", "content": {"application/json": {"example": {"status": true, "data": {"total": 1, "limit": 50, "offset": 0, "items": [{"seq": 1, "message_id": "3EB0940AF6694E43A1F0BB", "chat": "6281234567890@s.whatsapp.net", "sender": "6281234567890@s.whatsapp.net", "push_name": "Budi", "timestamp": "2026-12-27T03:00:00+07:00", "is_group": false, "is_from_me": false, "message_type": "text", "text": "Halo", "created_at": "2026-12-27T03:00:00+07:00"}]}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/inbox/{id}": {
      "get": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Detail pesan masuk",
        "description": "Detail satu pesan masuk berdasarkan message_id atau seq (termasuk proto base64).",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string"}, "example": "1"}],
        "responses": {
          "200": {"description": "Detail pesan masuk", "content": {"application/json": {"example": {"status": true, "data": {"seq": 1, "message_id": "3EB0940AF6694E43A1F0BB", "chat": "6281234567890@s.whatsapp.net", "sender": "6281234567890@s.whatsapp.net", "message_type": "text", "text": "Halo", "created_at": "2026-12-27T03:00:00+07:00", "proto": "CgVIYWxv"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      },
      "delete": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Hapus pesan masuk",
        "description": "Menghapus satu pesan masuk dari inbox berdasarkan message_id atau seq.",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string"}, "example": "1"}],
        "responses": {
          "200": {"description": "Pesan masuk dihapus", "content": {"application/json": {"example": {"status": true, "data": {"id": "1", "deleted": true}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"}
        }
      }
    },
    "/api/inbox/{id}/download": {
      "post": {
        "tags": ["Antrean & Riwayat"],
        "summary": "Unduh media pesan masuk",
        "description": "Mengunduh media (image/video/audio/document/sticker) dari satu pesan masuk di inbox. Query opsional: type, thumbnail, to_file, path.",
        "parameters": [
          {"name": "id", "in": "path", "required": true, "schema": {"type": "string"}, "example": "1"},
          {"name": "type", "in": "query", "schema": {"type": "string"}, "description": "Override tipe media"},
          {"name": "to_file", "in": "query", "schema": {"type": "boolean"}, "description": "true = simpan ke file"},
          {"name": "path", "in": "query", "schema": {"type": "string"}, "description": "Path file di server bila to_file=true"}
        ],
        "responses": {
          "200": {"description": "Media berhasil diunduh", "content": {"application/json": {"example": {"status": true, "data": {"id": "3EB0940AF6694E43A1F0BB", "seq": 1, "media_type": "image", "mimetype": "image/jpeg", "size": 12345, "base64": "..."}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "404": {"$ref": "#/components/responses/NotFound"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/history/sync": {
      "post": {
        "tags": ["Event"],
        "summary": "Minta sinkronisasi riwayat pesan",
        "description": "Meminta riwayat pesan dari perangkat utama (BuildHistorySyncRequest + SendPeerMessage). count default 50, maks 100. Hasil masuk sebagai event history_sync.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"chat": {"type": "string"}, "message_id": {"type": "string"}, "sender": {"type": "string"}, "is_from_me": {"type": "boolean"}, "timestamp": {"type": "string"}, "count": {"type": "integer", "default": 50}}, "required": ["chat", "message_id"]}, "example": {"chat": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB", "count": 50}}}
        },
        "responses": {
          "200": {"description": "Permintaan terkirim", "content": {"application/json": {"example": {"status": true, "data": {"requested": true, "count": 50, "id": "3EB0940AF6694E43A1F0BC", "timestamp": "2026-12-27T03:00:05+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/appstate/fetch": {
      "post": {
        "tags": ["Event"],
        "summary": "Sinkronisasi app state",
        "description": "Meminta sinkronisasi app state WhatsApp (status chat, kontak, label, dll.). name: critical_block | critical_unblock_low | regular_low | regular_high | regular (default).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"name": {"type": "string", "default": "regular"}, "full_sync": {"type": "boolean", "default": false}, "only_if_not_synced": {"type": "boolean", "default": false}}, "required": []}, "example": {"name": "regular_high", "full_sync": false}}}
        },
        "responses": {
          "200": {"description": "App state disinkronkan", "content": {"application/json": {"example": {"status": true, "data": {"name": "regular_high", "full_sync": false, "only_if_not_synced": false, "fetched": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/appstate/not-dirty": {
      "post": {
        "tags": ["Event"],
        "summary": "Bersihkan flag dirty app state",
        "description": "Memanggil MarkNotDirty untuk tipe app state tertentu.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"clean_type": {"type": "string"}, "timestamp": {"type": "string"}}, "required": ["clean_type"]}, "example": {"clean_type": "regular_high"}}}
        },
        "responses": {
          "200": {"description": "Selesai", "content": {"application/json": {"example": {"status": true, "data": {"clean_type": "regular_high", "done": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/sticker-pack": {
      "get": {
        "tags": ["Pesan"],
        "summary": "Info paket stiker",
        "description": "Mengambil metadata paket stiker beserta daftar stiker di dalamnya (FetchStickerPack).",
        "parameters": [{"name": "pack_id", "in": "query", "required": true, "schema": {"type": "string"}, "example": "abc123"}],
        "responses": {
          "200": {"description": "Info paket stiker", "content": {"application/json": {"example": {"status": true, "data": {"pack_id": "abc123", "name": "Paket", "publisher": "Budi", "sticker_count": 1, "stickers": [{"mimetype": "image/webp", "width": 512, "height": 512, "file_size": 1000, "emojis": ["😀"]}]}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/proxy": {
      "get": {
        "tags": ["Sesi"],
        "summary": "Lihat proxy aktif",
        "description": "Menampilkan alamat proxy yang terpasang pada sesi ini.",
        "responses": {
          "200": {"description": "Proxy aktif", "content": {"application/json": {"example": {"status": true, "data": {"proxy": "socks5://127.0.0.1:1080"}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      },
      "post": {
        "tags": ["Sesi"],
        "summary": "Atur proxy",
        "description": "Mengatur alamat proxy untuk koneksi WhatsApp (http/https/socks5). Wajib diatur sebelum connect untuk akun baru. Kosong = hapus proxy.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"proxy": {"type": "string", "example": "socks5://127.0.0.1:1080"}, "no_websocket": {"type": "boolean"}, "only_login": {"type": "boolean"}, "no_media": {"type": "boolean"}}, "required": ["proxy"]}, "example": {"proxy": "socks5://127.0.0.1:1080"}}}
        },
        "responses": {
          "200": {"description": "Proxy diatur", "content": {"application/json": {"example": {"status": true, "data": {"proxy": "socks5://127.0.0.1:1080", "options": {"no_websocket": false, "only_login": false, "no_media": false}, "applied": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/passive": {
      "post": {
        "tags": ["Sesi"],
        "summary": "Mode pasif",
        "description": "Mengatur mode pasif (tidak menerima pesan, tetap tersambung).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"passive": {"type": "boolean", "default": true}}, "required": ["passive"]}, "example": {"passive": true}}}
        },
        "responses": {
          "200": {"description": "Mode pasif diatur", "content": {"application/json": {"example": {"status": true, "data": {"passive": true, "done": true}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/connection/reset": {
      "post": {
        "tags": ["Sesi"],
        "summary": "Reset koneksi",
        "description": "Mereset koneksi WhatsApp (memutus lalu menyambung ulang otomatis).",
        "responses": {
          "200": {"description": "Koneksi direset", "content": {"application/json": {"example": {"status": true, "data": {"reset": true}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/latest-version": {
      "get": {
        "tags": ["Info"],
        "summary": "Versi WhatsApp Web terbaru",
        "description": "Mengambil versi WhatsApp Web terbaru dari server whatsmeow. Query apply=true untuk langsung memasangnya ke store.",
        "parameters": [{"name": "apply", "in": "query", "schema": {"type": "boolean"}, "description": "true = langsung pasang ke store"}],
        "responses": {
          "200": {"description": "Versi terbaru", "content": {"application/json": {"example": {"status": true, "data": {"found": true, "version": "2.3000.1030000000", "major": 2, "minor": 3000, "patch": 1030000000}}}}},
          "401": {"$ref": "#/components/responses/Unauthorized"}
        }
      }
    },
    "/api/decrypt/event": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Dekripsi pesan khusus",
        "description": "Mendekripsi EncReactionMessage / EncCommentMessage / SecretEncryptedMessage dari protobuf waE2E.Message base64. type: reaction (default) | comment | secret.",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"chat": {"type": "string"}, "sender": {"type": "string"}, "message_id": {"type": "string"}, "is_from_me": {"type": "boolean"}, "proto_base64": {"type": "string"}, "type": {"type": "string", "enum": ["reaction", "comment", "secret"]}}, "required": ["chat", "message_id", "proto_base64"]}, "example": {"chat": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB", "proto_base64": "AAAA", "type": "reaction"}}}
        },
        "responses": {
          "200": {"description": "Hasil dekripsi", "content": {"application/json": {"example": {"status": true, "data": {"type": "reaction", "text": "👍", "target_id": "3EB0940AF6694E43A1F0BB", "target_sender": "6281234567890@s.whatsapp.net", "timestamp_ms": 1798321200000}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/comment": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim komentar terenkripsi",
        "description": "Mengenkripsi dan mengirim komentar untuk pesan root (EncryptComment).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"chat": {"type": "string"}, "sender": {"type": "string"}, "message_id": {"type": "string"}, "text": {"type": "string"}, "is_from_me": {"type": "boolean"}}, "required": ["chat", "message_id", "text"]}, "example": {"chat": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB", "text": "Komentar"}}}
        },
        "responses": {
          "200": {"description": "Komentar terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "target_id": "3EB0940AF6694E43A1F0BB", "text": "Komentar", "id": "3EB0940AF6694E43A1F0BC", "timestamp": "2026-12-27T03:00:05+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    },
    "/api/send/encrypted-reaction": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim reaksi terenkripsi",
        "description": "Mengenkripsi dan mengirim reaksi (EncReactionMessage) ke pesan root (EncryptReaction).",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {"type": "object", "properties": {"chat": {"type": "string"}, "sender": {"type": "string"}, "message_id": {"type": "string"}, "emoji": {"type": "string"}, "is_from_me": {"type": "boolean"}}, "required": ["chat", "message_id", "emoji"]}, "example": {"chat": "6281234567890", "message_id": "3EB0940AF6694E43A1F0BB", "emoji": "👍"}}}
        },
        "responses": {
          "200": {"description": "Reaksi terkirim", "content": {"application/json": {"example": {"status": true, "data": {"to": "6281234567890@s.whatsapp.net", "target_id": "3EB0940AF6694E43A1F0BB", "emoji": "👍", "id": "3EB0940AF6694E43A1F0BC", "timestamp": "2026-12-27T03:00:05+07:00"}}}}},
          "400": {"$ref": "#/components/responses/BadRequest"},
          "401": {"$ref": "#/components/responses/Unauthorized"},
          "409": {"$ref": "#/components/responses/Conflict"}
        }
      }
    }
  },
  "components": {
    "securitySchemes": {
      "ApiKeyAuth": {"type": "apiKey", "in": "header", "name": "X-API-Key", "description": "API token (wajib jika API_TOKEN diset)"},
      "BearerAuth": {"type": "http", "scheme": "bearer", "description": "Authorization: Bearer <token> (wajib jika API_TOKEN diset)"},
      "AccountHeader": {"type": "apiKey", "in": "header", "name": "X-Account", "description": "Nama akun WhatsApp untuk multi akun (default: default; alternatif query ?account=<nama>)"}
    },
    "responses": {
      "BadRequest": {
        "description": "Request tidak valid",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "JSON tidak valid"}}}
      },
      "Unauthorized": {
        "description": "API token tidak valid / tidak dikirim",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "API token tidak valid (kirim header X-API-Key atau Authorization: Bearer <token>)"}}}
      },
      "Forbidden": {
        "description": "Token valid tetapi role tidak diizinkan untuk method ini (mis. readonly mencoba POST)",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "token dengan role readonly tidak boleh mengakses POST /api/send/text"}}}
      },
      "NotFound": {
        "description": "Data tidak ditemukan",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "QR belum tersedia"}}}
      },
      "Conflict": {
        "description": "Sesi belum login / belum terhubung",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "belum login, scan QR dulu"}}}
      },
      "TooManyRequests": {
        "description": "Rate limit tercapai (RATE_LIMIT_PER_MIN)",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "rate limit tercapai, coba lagi dalam 12 detik"}}}
      },
      "PayloadTooLarge": {
        "description": "Ukuran body melebihi MAX_BODY_MB",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "ukuran body melebihi batas 32 MB"}}}
      }
    },
    "schemas": {
      "ErrorResponse": {
        "type": "object",
        "properties": {
          "status": {"type": "boolean", "example": false},
          "error": {"type": "string"}
        },
        "required": ["status", "error"]
      },
      "ReplyFields": {
        "type": "object",
        "description": "Field opsional untuk membalas (quote) pesan",
        "properties": {
          "reply_to": {"type": "string", "description": "ID pesan yang dikutip (field id dari response kirim)", "example": "3EB0940AF6694E43A1F0BB"},
          "reply_text": {"type": "string", "description": "Teks pesan yang dikutip (opsional, untuk tampilan)"},
          "reply_participant": {"type": "string", "description": "JID pengirim pesan yang dikutip (wajib untuk grup)"}
        }
      },
      "PairRequest": {
        "type": "object",
        "properties": {
          "phone": {"type": "string", "description": "Nomor WhatsApp format internasional tanpa +", "example": "6281234567890"}
        },
        "required": ["phone"]
      },
      "SendTextRequest": {
        "allOf": [
          {"$ref": "#/components/schemas/ReplyFields"},
          {
            "type": "object",
            "properties": {
              "to": {"type": "string", "description": "Nomor (628...), JID user (...@s.whatsapp.net), atau JID grup (...@g.us)", "example": "6281234567890"},
              "message": {"type": "string", "description": "Isi pesan teks", "example": "Halo dari WA API"}
            },
            "required": ["to", "message"]
          }
        ]
      },
      "SendImageRequest": {
        "allOf": [
          {"$ref": "#/components/schemas/ReplyFields"},
          {
            "type": "object",
            "properties": {
              "to": {"type": "string", "example": "6281234567890"},
              "image_url": {"type": "string", "description": "URL gambar (pilih salah satu dengan image_base64)", "example": "https://example.com/foto.jpg"},
              "image_base64": {"type": "string", "description": "Gambar base64, boleh data URL data:image/png;base64,...", "example": "data:image/png;base64,iVBORw0KGgo..."},
              "caption": {"type": "string", "example": "Foto"}
            },
            "required": ["to"]
          }
        ]
      },
      "SendMediaRequest": {
        "allOf": [
          {"$ref": "#/components/schemas/ReplyFields"},
          {
            "type": "object",
            "properties": {
              "to": {"type": "string", "example": "6281234567890"},
              "type": {"type": "string", "enum": ["image", "video", "audio", "document"], "description": "Jenis media"},
              "url": {"type": "string", "description": "URL media (pilih salah satu dengan base64)"},
              "base64": {"type": "string", "description": "Media base64, boleh data URL"},
              "caption": {"type": "string", "description": "Caption (berlaku untuk image/video/document)"},
              "filename": {"type": "string", "description": "Nama file (opsional, ada default)"},
              "mime_type": {"type": "string", "description": "MIME type (opsional, dideteksi otomatis)"}
            },
            "required": ["to", "type"]
          }
        ]
      },
      "SendBulkRequest": {
        "type": "object",
        "properties": {
          "to": {"type": "array", "items": {"type": "string"}, "maxItems": 100, "description": "Daftar tujuan untuk format 1 (dipakai bersama message)", "example": ["6281234567890", "6289876543210"]},
          "message": {"type": "string", "description": "Pesan untuk semua tujuan pada format 1"},
          "items": {
            "type": "array",
            "maxItems": 100,
            "description": "Format 2: pesan berbeda per tujuan. Bila type diisi (image/video/audio/document) item dikirim sebagai media memakai url/base64/caption/filename/mime_type. Field reply opsional per item.",
            "items": {
              "type": "object",
              "properties": {
                "to": {"type": "string"},
                "message": {"type": "string"},
                "type": {"type": "string", "enum": ["image", "video", "audio", "document"]},
                "url": {"type": "string"},
                "base64": {"type": "string"},
                "caption": {"type": "string"},
                "filename": {"type": "string"},
                "mime_type": {"type": "string"},
                "reply_to": {"type": "string"},
                "reply_text": {"type": "string"},
                "reply_participant": {"type": "string"}
              },
              "required": ["to"]
            }
          },
          "delay_ms": {"type": "integer", "default": 1500, "description": "Jeda antar pesan dalam milidetik"}
        }
      },
      "ReactionRequest": {
        "type": "object",
        "properties": {
          "to": {"type": "string", "description": "Nomor/JID chat", "example": "6281234567890"},
          "message_id": {"type": "string", "description": "ID pesan target", "example": "3EB0940AF6694E43A1F0BB"},
          "emoji": {"type": "string", "description": "Emoji reaksi (kosong = hapus reaksi)", "example": "👍"},
          "sender": {"type": "string", "description": "JID pengirim pesan target (opsional, perlu untuk pesan orang lain di grup)"}
        },
        "required": ["to", "message_id"]
      },
      "TargetMessageRequest": {
        "type": "object",
        "properties": {
          "to": {"type": "string", "description": "Nomor/JID chat", "example": "6281234567890"},
          "message_id": {"type": "string", "description": "ID pesan target", "example": "3EB0940AF6694E43A1F0BB"},
          "sender": {"type": "string", "description": "JID pengirim pesan target (opsional; untuk admin grup menghapus pesan orang lain)"}
        },
        "required": ["to", "message_id"]
      },
      "CreateGroupRequest": {
        "type": "object",
        "properties": {
          "name": {"type": "string", "description": "Nama grup (maks 25 karakter)", "example": "Grup Baru"},
          "participants": {"type": "array", "items": {"type": "string"}, "description": "Daftar peserta (nomor 628... atau JID)", "example": ["6281234567890", "6289876543210"]}
        },
        "required": ["name", "participants"]
      },
      "GroupParticipantsRequest": {
        "type": "object",
        "properties": {
          "jid": {"type": "string", "description": "JID grup (...@g.us)", "example": "120363012345678901@g.us"},
          "action": {"type": "string", "enum": ["add", "remove", "promote", "demote"], "description": "Aksi perubahan peserta"},
          "participants": {"type": "array", "items": {"type": "string"}, "description": "Daftar peserta (nomor atau JID)"}
        },
        "required": ["jid", "action", "participants"]
      },
      "WebhookPayload": {
        "type": "object",
        "description": "Body JSON yang dikirim ke WEBHOOK_URL (POST, Content-Type: application/json). Header X-WA-Signature: sha256=<hex> berisi HMAC SHA-256 dari body mentah dengan WEBHOOK_SECRET bila secret diisi.",
        "properties": {
          "event_id": {"type": "string", "example": "20261227030000-1"},
          "type": {"type": "string", "description": "Tipe event: message, receipt, qr, pair_success, pair_code, logout, logged_out, test, dll", "example": "message"},
          "text": {"type": "string", "example": "6281234567890@s.whatsapp.net: Halo"},
          "time": {"type": "string", "format": "date-time", "example": "2026-12-27T03:00:00+07:00"},
          "timestamp": {"type": "integer", "description": "Unix timestamp (detik)", "example": 1798321200},
          "account": {"type": "string", "description": "Nama akun WhatsApp (multi akun)", "example": "default"}
        },
        "required": ["event_id", "type", "text", "time", "timestamp"]
      },
      "CheckRequest": {
        "type": "object",
        "properties": {
          "phones": {"type": "array", "items": {"type": "string"}, "description": "Daftar nomor yang dicek"}
        },
        "required": ["phones"]
      }
    }
  }
}
`
