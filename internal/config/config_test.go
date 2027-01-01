// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package config

import "testing"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"PORT", "DB_PATH", "API_TOKEN", "APP_NAME", "APP_AUTHOR", "REPO_URL", "MESSAGE_WATERMARK",
		"WEBHOOK_URL", "WEBHOOK_SECRET", "WEBHOOK_EVENTS", "MAX_BODY_MB", "RATE_LIMIT_PER_MIN", "API_KEYS", "AUDIT_LOG", "AUDIT_MAX_ROWS",
		"PROXY_URL", "PROXY_NO_WEBSOCKET", "PROXY_ONLY_LOGIN", "PROXY_NO_MEDIA", "DASHBOARD_USERNAME", "DASHBOARD_PASSWORD"} {
		t.Setenv(k, "")
	}
}

func TestLoadDashboardConfig(t *testing.T) {
	clearEnv(t)
	c := Load()
	if c.DashboardUsername != "admin" {
		t.Fatalf("DASHBOARD_USERNAME default = %q, want admin", c.DashboardUsername)
	}
	if c.DashboardPassword != "" {
		t.Fatalf("DASHBOARD_PASSWORD default harus kosong")
	}
	t.Setenv("DASHBOARD_USERNAME", "operator")
	t.Setenv("DASHBOARD_PASSWORD", "rahasia-dash")
	c = Load()
	if c.DashboardUsername != "operator" || c.DashboardPassword != "rahasia-dash" {
		t.Fatalf("env dashboard tidak terbaca: %+v", c)
	}
}

func TestLoadProxyConfig(t *testing.T) {
	clearEnv(t)
	c := Load()
	if c.ProxyURL != "" || c.ProxyNoWS || c.ProxyOnlyLogin || c.ProxyNoMedia {
		t.Fatalf("default proxy harus kosong/nonaktif: %+v", c)
	}
	t.Setenv("PROXY_URL", "socks5://127.0.0.1:1080")
	t.Setenv("PROXY_NO_WEBSOCKET", "true")
	t.Setenv("PROXY_ONLY_LOGIN", "1")
	t.Setenv("PROXY_NO_MEDIA", "yes")
	c = Load()
	if c.ProxyURL != "socks5://127.0.0.1:1080" {
		t.Fatalf("ProxyURL = %q", c.ProxyURL)
	}
	if !c.ProxyNoWS || !c.ProxyOnlyLogin || !c.ProxyNoMedia {
		t.Fatalf("flag proxy tidak terbaca: %+v", c)
	}
	t.Setenv("PROXY_NO_WEBSOCKET", "false")
	if Load().ProxyNoWS {
		t.Fatalf("PROXY_NO_WEBSOCKET=false harus false")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	c := Load()
	if c.Port != "8080" || c.DBPath != "data/wa.db" {
		t.Fatalf("default port/db salah: %+v", c)
	}
	if c.AppName != AppNameDefault || c.AppAuthor != AuthorDefault || c.RepoURL != RepoURLDefault {
		t.Fatalf("default branding salah: %+v", c)
	}
	if c.MessageWatermark != WatermarkDefault {
		t.Fatalf("default watermark pesan = %q, want %q", c.MessageWatermark, WatermarkDefault)
	}
	if c.Watermark() != "WA API by Yoganugroho387" {
		t.Fatalf("Watermark() = %q", c.Watermark())
	}
}

func TestLoadCustomBranding(t *testing.T) {
	clearEnv(t)
	t.Setenv("APP_NAME", "Bot Toko")
	t.Setenv("APP_AUTHOR", "Budi")
	t.Setenv("REPO_URL", "https://example.com/repo")
	t.Setenv("MESSAGE_WATERMARK", "Dikirim otomatis")
	c := Load()
	if c.Watermark() != "Bot Toko by Budi" {
		t.Fatalf("Watermark() = %q", c.Watermark())
	}
	if c.MessageWatermark != "Dikirim otomatis" {
		t.Fatalf("MessageWatermark = %q", c.MessageWatermark)
	}
	if c.RepoURL != "https://example.com/repo" {
		t.Fatalf("RepoURL = %q", c.RepoURL)
	}
}

func TestMessageWatermarkCanBeDisabled(t *testing.T) {
	for _, val := range []string{"off", "OFF", "none", "0", "false", "no"} {
		clearEnv(t)
		t.Setenv("MESSAGE_WATERMARK", val)
		if c := Load(); c.MessageWatermark != "" {
			t.Fatalf("MESSAGE_WATERMARK=%q -> %q, want kosong", val, c.MessageWatermark)
		}
	}
}

func TestApplyDefaults(t *testing.T) {
	c := ApplyDefaults(Config{MessageWatermark: ""})
	if c.AppName != AppNameDefault || c.AppAuthor != AuthorDefault || c.RepoURL != RepoURLDefault {
		t.Fatalf("ApplyDefaults tidak mengisi branding: %+v", c)
	}
	if c.MessageWatermark != "" {
		t.Fatalf("MessageWatermark tidak boleh diisi otomatis")
	}
}

func TestLoadWebhookConfig(t *testing.T) {
	clearEnv(t)
	c := Load()
	if c.WebhookURL != "" || c.WebhookSecret != "" {
		t.Fatalf("default webhook harus kosong: %+v", c)
	}
	t.Setenv("WEBHOOK_URL", "https://example.com/hook")
	t.Setenv("WEBHOOK_SECRET", "rahasia")
	t.Setenv("WEBHOOK_EVENTS", "message, receipt")
	c = Load()
	if c.WebhookURL != "https://example.com/hook" || c.WebhookSecret != "rahasia" {
		t.Fatalf("webhook env tidak terbaca: %+v", c)
	}
	if c.WebhookEvents != "message, receipt" {
		t.Fatalf("WebhookEvents = %q", c.WebhookEvents)
	}
}

func TestLoadAuditConfig(t *testing.T) {
	clearEnv(t)
	c := Load()
	if !c.AuditLog {
		t.Fatalf("AUDIT_LOG default harus aktif")
	}
	if c.AuditMaxRows != DefaultAuditMaxRows {
		t.Fatalf("AUDIT_MAX_ROWS default = %d, want %d", c.AuditMaxRows, DefaultAuditMaxRows)
	}
	for _, val := range []string{"off", "OFF", "false", "0", "no"} {
		clearEnv(t)
		t.Setenv("AUDIT_LOG", val)
		if Load().AuditLog {
			t.Fatalf("AUDIT_LOG=%q harus nonaktif", val)
		}
	}
	t.Setenv("AUDIT_MAX_ROWS", "250")
	if got := Load().AuditMaxRows; got != 250 {
		t.Fatalf("AUDIT_MAX_ROWS=250 -> %d", got)
	}
	t.Setenv("AUDIT_MAX_ROWS", "0")
	if got := Load().AuditMaxRows; got != 0 {
		t.Fatalf("AUDIT_MAX_ROWS=0 (tanpa pemangkasan) -> %d", got)
	}
	t.Setenv("AUDIT_MAX_ROWS", "abc")
	if got := Load().AuditMaxRows; got != DefaultAuditMaxRows {
		t.Fatalf("AUDIT_MAX_ROWS tidak valid -> %d, want default", got)
	}
}
