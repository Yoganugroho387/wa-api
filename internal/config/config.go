// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package config

import (
	"os"
	"strings"
)

const (
	// AppNameDefault adalah nama aplikasi default.
	AppNameDefault = "WA API"
	// AuthorDefault adalah nama pembuat default (watermark).
	AuthorDefault = "Yoganugroho387"
	// RepoURLDefault adalah alamat repository default.
	RepoURLDefault = "https://github.com/Yoganugroho387/wa-api"
	// WatermarkDefault adalah teks penutup otomatis untuk pesan WhatsApp.
	WatermarkDefault = "Dikirim via WA API by Yoganugroho387"
)

// Config berisi konfigurasi aplikasi dari environment variable.
type Config struct {
	Port     string
	DBPath   string
	APIToken string

	AppName          string // APP_NAME
	AppAuthor        string // APP_AUTHOR
	RepoURL          string // REPO_URL
	MessageWatermark string // MESSAGE_WATERMARK (kosong = tanpa watermark di pesan)

	WebhookURL    string // WEBHOOK_URL (kosong = webhook nonaktif)
	WebhookSecret string // WEBHOOK_SECRET (opsional, untuk signature HMAC SHA-256)
	WebhookEvents string // WEBHOOK_EVENTS (opsional filter tipe event, pisah koma; "*" = semua)

	MaxBodyBytes    int64  // MAX_BODY_MB (default 32 MB)
	RateLimitPerMin int    // RATE_LIMIT_PER_MIN (default 0 = nonaktif)
	APIKeys         string // API_KEYS (opsional, format "nama:token:role,nama:token:role")
	AuditLog        bool   // AUDIT_LOG (default true; "off"/"false"/"0" = nonaktif)
	AuditMaxRows    int    // AUDIT_MAX_ROWS (default 5000, 0 = tanpa pemangkasan)

	DashboardUsername string // DASHBOARD_USERNAME (default "admin")
	DashboardPassword string // DASHBOARD_PASSWORD (wajib diisi agar login dashboard aktif)

	ProxyURL       string // PROXY_URL (opsional, http/https/socks5; kosong = tanpa proxy)
	ProxyNoWS      bool   // PROXY_NO_WEBSOCKET (opsional, hanya proxy koneksi non-websocket)
	ProxyOnlyLogin bool   // PROXY_ONLY_LOGIN (opsional, proxy hanya untuk login)
	ProxyNoMedia   bool   // PROXY_NO_MEDIA (opsional, proxy tidak dipakai untuk media)
}

// loadDotEnv membaca file .env di direktori kerja (KEY=VALUE) tanpa menimpa
// environment yang sudah ada. File yang tidak ada diabaikan.
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		val = strings.TrimSpace(val)
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		_ = os.Setenv(key, val)
	}
}

// Load membaca konfigurasi dari environment dengan default yang aman untuk lokal.
func Load() Config {
	loadDotEnv(".env")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/wa.db"
	}

	appName := strings.TrimSpace(os.Getenv("APP_NAME"))
	if appName == "" {
		appName = AppNameDefault
	}
	author := strings.TrimSpace(os.Getenv("APP_AUTHOR"))
	if author == "" {
		author = AuthorDefault
	}
	repo := strings.TrimSpace(os.Getenv("REPO_URL"))
	if repo == "" {
		repo = RepoURLDefault
	}

	return ApplyDefaults(Config{
		Port:              port,
		DBPath:            dbPath,
		APIToken:          os.Getenv("API_TOKEN"),
		AppName:           appName,
		AppAuthor:         author,
		RepoURL:           repo,
		MessageWatermark:  messageWatermarkFromEnv(),
		WebhookURL:        strings.TrimSpace(os.Getenv("WEBHOOK_URL")),
		WebhookSecret:     strings.TrimSpace(os.Getenv("WEBHOOK_SECRET")),
		WebhookEvents:     strings.TrimSpace(os.Getenv("WEBHOOK_EVENTS")),
		MaxBodyBytes:      maxBodyBytesFromEnv(),
		RateLimitPerMin:   rateLimitFromEnv(),
		APIKeys:           strings.TrimSpace(os.Getenv("API_KEYS")),
		AuditLog:          auditLogFromEnv(),
		AuditMaxRows:      auditMaxRowsFromEnv(),
		DashboardUsername: strings.TrimSpace(os.Getenv("DASHBOARD_USERNAME")),
		DashboardPassword: os.Getenv("DASHBOARD_PASSWORD"),
		ProxyURL:          strings.TrimSpace(os.Getenv("PROXY_URL")),
		ProxyNoWS:         boolFromEnv("PROXY_NO_WEBSOCKET"),
		ProxyOnlyLogin:    boolFromEnv("PROXY_ONLY_LOGIN"),
		ProxyNoMedia:      boolFromEnv("PROXY_NO_MEDIA"),
	})
}

// boolFromEnv membaca env boolean ("1"/"true"/"yes"/"on" = true).
func boolFromEnv(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// DefaultAuditMaxRows adalah jumlah maksimal baris audit log default.
const DefaultAuditMaxRows = 5000

// auditLogFromEnv membaca AUDIT_LOG. Kosong = aktif; off/false/0/no = nonaktif.
func auditLogFromEnv() bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("AUDIT_LOG")))
	switch raw {
	case "off", "false", "0", "no":
		return false
	default:
		return true
	}
}

// auditMaxRowsFromEnv membaca AUDIT_MAX_ROWS. Kosong/tidak valid = default.
func auditMaxRowsFromEnv() int {
	raw := strings.TrimSpace(os.Getenv("AUDIT_MAX_ROWS"))
	if raw == "" {
		return DefaultAuditMaxRows
	}
	n := 0
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return DefaultAuditMaxRows
		}
		n = n*10 + int(ch-'0')
	}
	if n <= 0 {
		return 0
	}
	return n
}

// messageWatermarkFromEnv membaca MESSAGE_WATERMARK.
// Kosong / tidak diset = teks default. "off", "none", "0", atau "false" = nonaktif.
// Nilai lain = teks watermark kustom.
func messageWatermarkFromEnv() string {
	raw, ok := os.LookupEnv("MESSAGE_WATERMARK")
	if !ok || strings.TrimSpace(raw) == "" {
		return WatermarkDefault
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "off", "none", "0", "false", "no":
		return ""
	default:
		return strings.TrimSpace(raw)
	}
}

// DefaultMaxBodyBytes adalah batas ukuran body request default (32 MB).
const DefaultMaxBodyBytes int64 = 32 << 20

// maxBodyBytesFromEnv membaca MAX_BODY_MB (dalam MB). Kosong/0 = default 32 MB.
func maxBodyBytesFromEnv() int64 {
	raw := strings.TrimSpace(os.Getenv("MAX_BODY_MB"))
	if raw == "" {
		return DefaultMaxBodyBytes
	}
	var mb int64
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return DefaultMaxBodyBytes
		}
		mb = mb*10 + int64(ch-'0')
	}
	if mb <= 0 {
		return DefaultMaxBodyBytes
	}
	return mb << 20
}

// rateLimitFromEnv membaca RATE_LIMIT_PER_MIN. Kosong/0 = nonaktif.
func rateLimitFromEnv() int {
	raw := strings.TrimSpace(os.Getenv("RATE_LIMIT_PER_MIN"))
	if raw == "" {
		return 0
	}
	n := 0
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}

// ApplyDefaults mengisi field branding yang kosong dengan nilai default.
// MessageWatermark tidak diisi otomatis di sini karena kosong berarti nonaktif.
func ApplyDefaults(c Config) Config {
	if strings.TrimSpace(c.AppName) == "" {
		c.AppName = AppNameDefault
	}
	if strings.TrimSpace(c.AppAuthor) == "" {
		c.AppAuthor = AuthorDefault
	}
	if strings.TrimSpace(c.RepoURL) == "" {
		c.RepoURL = RepoURLDefault
	}
	if c.MaxBodyBytes <= 0 {
		c.MaxBodyBytes = DefaultMaxBodyBytes
	}
	if c.AuditMaxRows < 0 {
		c.AuditMaxRows = 0
	}
	if strings.TrimSpace(c.DashboardUsername) == "" {
		c.DashboardUsername = "admin"
	}
	return c
}

// Watermark mengembalikan teks branding "Nama by Pembuat".
func (c Config) Watermark() string {
	return c.AppName + " by " + c.AppAuthor
}
