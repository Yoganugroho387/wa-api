// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package config

import "testing"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"PORT", "DB_PATH", "API_TOKEN", "APP_NAME", "APP_AUTHOR", "REPO_URL", "MESSAGE_WATERMARK", "WEBHOOK_URL", "WEBHOOK_SECRET"} {
		t.Setenv(k, "")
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
	c = Load()
	if c.WebhookURL != "https://example.com/hook" || c.WebhookSecret != "rahasia" {
		t.Fatalf("webhook env tidak terbaca: %+v", c)
	}
}
