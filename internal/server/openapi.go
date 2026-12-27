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
                    "docs": "/docs"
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
        "summary": "Halaman login WhatsApp",
        "description": "Halaman HTML sederhana untuk login WhatsApp: status koneksi, QR live (auto refresh), pairing code, dan logout. Token API dan nama akun diisi di halaman dan disimpan di sessionStorage browser.",
        "security": [],
        "responses": {
          "200": {"description": "Halaman HTML login", "content": {"text/html": {"schema": {"type": "string"}}}}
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
        "description": "Ambil QR terakhir (string + data URL PNG base64).",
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
        "description": "Minta kode pairing 8 digit untuk nomor tertentu (tanpa scan QR).",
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
