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
		"{{DESCRIPTION}}", quote("REST API WhatsApp berbasis Go dan library whatsmeow.\n\nWatermark: "+cfg.Watermark()),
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
    {"name": "Kontak & Grup", "description": "Daftar grup, foto profil, info user"},
    {"name": "Event", "description": "Buffer event terbaru (pesan masuk, receipt, QR, logout) dan webhook"}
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
    "/api/send/bulk": {
      "post": {
        "tags": ["Pesan"],
        "summary": "Kirim pesan massal",
        "description": "Kirim teks ke banyak tujuan (maksimal 100) dengan jeda agar tidak diblokir. Format 1: to (array) + message. Format 2: items [{to, message}] untuk pesan berbeda per tujuan. delay_ms opsional (default 1500 ms). Kegagalan satu tujuan tidak menghentikan tujuan lain.",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/SendBulkRequest"},
              "examples": {
                "satu_pesan": {"summary": "Satu pesan ke banyak nomor", "value": {"to": ["6281234567890", "6289876543210"], "message": "Halo semua", "delay_ms": 1500}},
                "items": {"summary": "Pesan berbeda per tujuan", "value": {"items": [{"to": "6281234567890", "message": "Halo A"}, {"to": "6289876543210", "message": "Halo B"}], "delay_ms": 1500}}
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
    }
  },
  "components": {
    "securitySchemes": {
      "ApiKeyAuth": {"type": "apiKey", "in": "header", "name": "X-API-Key", "description": "API token (wajib jika API_TOKEN diset)"},
      "BearerAuth": {"type": "http", "scheme": "bearer", "description": "Authorization: Bearer <token> (wajib jika API_TOKEN diset)"}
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
      "NotFound": {
        "description": "Data tidak ditemukan",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "QR belum tersedia"}}}
      },
      "Conflict": {
        "description": "Sesi belum login / belum terhubung",
        "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ErrorResponse"}, "example": {"status": false, "error": "belum login, scan QR dulu"}}}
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
            "description": "Format 2: pesan berbeda per tujuan",
            "items": {
              "type": "object",
              "properties": {
                "to": {"type": "string"},
                "message": {"type": "string"}
              },
              "required": ["to", "message"]
            }
          },
          "delay_ms": {"type": "integer", "default": 1500, "description": "Jeda antar pesan dalam milidetik"}
        }
      },
      "WebhookPayload": {
        "type": "object",
        "description": "Body JSON yang dikirim ke WEBHOOK_URL (POST, Content-Type: application/json). Header X-WA-Signature: sha256=<hex> berisi HMAC SHA-256 dari body mentah dengan WEBHOOK_SECRET bila secret diisi.",
        "properties": {
          "event_id": {"type": "string", "example": "20261227030000-1"},
          "type": {"type": "string", "description": "Tipe event: message, receipt, qr, pair_success, pair_code, logout, logged_out, test, dll", "example": "message"},
          "text": {"type": "string", "example": "6281234567890@s.whatsapp.net: Halo"},
          "time": {"type": "string", "format": "date-time", "example": "2026-12-27T03:00:00+07:00"},
          "timestamp": {"type": "integer", "description": "Unix timestamp (detik)", "example": 1798321200}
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
