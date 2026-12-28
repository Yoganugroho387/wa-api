// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package main

import (
	"context"
	"log"
	"os"

	"wa-api/internal/server"
	"wa-api/internal/wa"
)

func main() {
	cfg := server.LoadConfig()

	mgr, err := wa.NewManager(cfg.DBPath, cfg.APIToken)
	if err != nil {
		log.Fatalf("gagal inisialisasi WhatsApp manager: %v", err)
	}
	defer mgr.Close()
	mgr.SetWatermark(cfg.MessageWatermark)
	mgr.SetAuditMaxRows(cfg.AuditMaxRows)
	if cfg.ProxyURL != "" {
		if _, err := mgr.SetProxy(cfg.ProxyURL, wa.ProxyOptions{
			NoWebsocket: cfg.ProxyNoWS,
			OnlyLogin:   cfg.ProxyOnlyLogin,
			NoMedia:     cfg.ProxyNoMedia,
		}); err != nil {
			log.Printf("peringatan: gagal mengatur proxy %s: %v", cfg.ProxyURL, err)
		} else {
			log.Printf("proxy aktif: %s", cfg.ProxyURL)
		}
	}
	mgr.SetWebhookDispatcher(wa.NewWebhookDispatcherWithEvents(cfg.WebhookURL, cfg.WebhookSecret, cfg.WebhookEvents))
	if cfg.WebhookURL != "" {
		if evs := wa.ParseWebhookEvents(cfg.WebhookEvents); len(evs) > 0 {
			log.Printf("webhook aktif: %s (event: %v)", cfg.WebhookURL, evs)
		} else {
			log.Printf("webhook aktif: %s (semua event)", cfg.WebhookURL)
		}
	}

	// Multi-akun: daftarkan akun lain yang database-nya sudah ada di folder accounts/.
	multi := wa.NewMultiManagerFrom(mgr, cfg.DBPath)
	multi.DiscoverAccounts()
	for _, name := range multi.Names() {
		if name == "default" {
			continue
		}
		m, err := multi.Get(name)
		if err != nil {
			continue
		}
		m.SetWatermark(cfg.MessageWatermark)
		m.SetAuditMaxRows(cfg.AuditMaxRows)
		if cfg.ProxyURL != "" {
			if _, err := m.SetProxy(cfg.ProxyURL, wa.ProxyOptions{
				NoWebsocket: cfg.ProxyNoWS,
				OnlyLogin:   cfg.ProxyOnlyLogin,
				NoMedia:     cfg.ProxyNoMedia,
			}); err != nil {
				log.Printf("peringatan: gagal mengatur proxy untuk akun %s: %v", name, err)
			}
		}
		m.SetWebhookDispatcher(wa.NewWebhookDispatcherWithEvents(cfg.WebhookURL, cfg.WebhookSecret, cfg.WebhookEvents))
	}
	if names := multi.Names(); len(names) > 1 {
		log.Printf("multi akun aktif: %v", names)
	}

	if err := mgr.Start(); err != nil {
		log.Printf("peringatan: gagal connect otomatis: %v", err)
	}

	srv := server.NewWithMulti(multi, cfg)
	log.Printf("WA API berjalan di http://localhost:%s", cfg.Port)
	if err := srv.Start(context.Background()); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
	os.Exit(0)
}
