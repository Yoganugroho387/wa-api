// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"wa-api/internal/config"
	"wa-api/internal/wa"
)

// Server membungkus HTTP server + dependency.
type Server struct {
	httpServer *http.Server
	mgr        *wa.Manager
	cfg        config.Config
}

// LoadConfig membaca konfigurasi dari environment.
func LoadConfig() config.Config {
	return config.Load()
}

// New membuat Server dengan route terdaftar.
func New(mgr *wa.Manager, cfg config.Config) *Server {
	cfg = config.ApplyDefaults(cfg)
	if mgr != nil && mgr.WebhookDispatcher() == nil && cfg.WebhookURL != "" {
		mgr.SetWebhookDispatcher(wa.NewWebhookDispatcher(cfg.WebhookURL, cfg.WebhookSecret))
	}
	s := &Server{mgr: mgr, cfg: cfg}
	mux := http.NewServeMux()
	s.routes(mux)

	s.httpServer = &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           s.loggingMiddleware(s.brandingMiddleware(s.authMiddleware(s.corsMiddleware(mux)))),
		ReadHeaderTimeout: 15 * time.Second,
	}
	return s
}

// Start menjalankan server dan menunggu sinyal shutdown.
func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	select {
	case err := <-errCh:
		return err
	case <-sigCh:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.httpServer.Shutdown(shutdownCtx)
	case <-ctx.Done():
		return s.httpServer.Shutdown(context.Background())
	}
}

// Handler mengembalikan http.Handler utama (berguna untuk test).
func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}

// ---- response helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": true,
		"data":   data,
	})
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{
		"status": false,
		"error":  msg,
	})
}

func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("body kosong")
	}
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("JSON tidak valid: %w", err)
	}
	return nil
}

// statusForError memetakan error domain ke HTTP status.
func statusForError(err error) int {
	switch {
	case errors.Is(err, wa.ErrNotLoggedIn):
		return http.StatusConflict
	case errors.Is(err, wa.ErrAlreadyLoggedIn):
		return http.StatusConflict
	default:
		return http.StatusBadRequest
	}
}
