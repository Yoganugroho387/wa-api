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
	mgr.SetWebhookDispatcher(wa.NewWebhookDispatcher(cfg.WebhookURL, cfg.WebhookSecret))
	if cfg.WebhookURL != "" {
		log.Printf("webhook aktif: %s", cfg.WebhookURL)
	}

	if err := mgr.Start(); err != nil {
		log.Printf("peringatan: gagal connect otomatis: %v", err)
	}

	srv := server.New(mgr, cfg)
	log.Printf("WA API berjalan di http://localhost:%s", cfg.Port)
	if err := srv.Start(context.Background()); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
	os.Exit(0)
}
