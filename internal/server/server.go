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
	"strings"
	"syscall"
	"time"

	"wa-api/internal/config"
	"wa-api/internal/wa"
)

// Server membungkus HTTP server + dependency.
type Server struct {
	httpServer   *http.Server
	mgr          *wa.Manager // akun default (alias dari multi.Default())
	multi        *wa.MultiManager
	cfg          config.Config
	keys         []apiKey
	limiter      *rateLimiter
	dashSessions *dashboardSessionStore
	mux          *http.ServeMux
}

// LoadConfig membaca konfigurasi dari environment.
func LoadConfig() config.Config {
	return config.Load()
}

// ParseAPIKeys membaca API_KEYS dengan format:
//
//	"nama:token:role,nama2:token2:role2"
//
// Role: admin (default), sender, readonly.
func ParseAPIKeys(raw string) []apiKey {
	var out []apiKey
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		fields := strings.Split(part, ":")
		switch len(fields) {
		case 1:
			if strings.TrimSpace(fields[0]) != "" {
				out = append(out, apiKey{Name: "key", Role: "admin", Key: strings.TrimSpace(fields[0])})
			}
		case 2:
			if strings.TrimSpace(fields[1]) != "" {
				out = append(out, apiKey{Name: strings.TrimSpace(fields[0]), Role: "admin", Key: strings.TrimSpace(fields[1])})
			}
		default:
			name := strings.TrimSpace(fields[0])
			role := strings.ToLower(strings.TrimSpace(fields[len(fields)-1]))
			key := strings.TrimSpace(strings.Join(fields[1:len(fields)-1], ":"))
			if key == "" {
				continue
			}
			if name == "" {
				name = "key"
			}
			if role == "" {
				role = "admin"
			}
			out = append(out, apiKey{Name: name, Role: role, Key: key})
		}
	}
	return out
}

// New membuat Server dengan route terdaftar.
func New(mgr *wa.Manager, cfg config.Config) *Server {
	cfg = config.ApplyDefaults(cfg)
	multi := wa.NewMultiManagerFrom(mgr, cfg.DBPath)
	applyConfigToManager(mgr, cfg)
	return newServerWithMulti(multi, cfg)
}

// newServerWithMulti membuat Server dari MultiManager (multi-akun).
func newServerWithMulti(multi *wa.MultiManager, cfg config.Config) *Server {
	cfg = config.ApplyDefaults(cfg)
	s := &Server{
		mgr:          multi.Default(),
		multi:        multi,
		cfg:          cfg,
		keys:         ParseAPIKeys(cfg.APIKeys),
		limiter:      newRateLimiter(cfg.RateLimitPerMin),
		dashSessions: newDashboardSessionStore(dashSessionTTL),
	}
	mux := http.NewServeMux()
	s.routes(mux)
	s.mux = mux

	s.httpServer = &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           s.loggingMiddleware(s.brandingMiddleware(s.rateLimitMiddleware(s.authMiddleware(s.corsMiddleware(s.bodyLimitMiddleware(s.mux)))))),
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return s
}

// NewWithMulti membuat Server yang melayani beberapa akun WhatsApp sekaligus.
func NewWithMulti(multi *wa.MultiManager, cfg config.Config) *Server {
	cfg = config.ApplyDefaults(cfg)
	if multi != nil {
		applyConfigToManager(multi.Default(), cfg)
	}
	return newServerWithMulti(multi, cfg)
}

// applyConfigToManager menerapkan konfigurasi runtime (watermark, audit, webhook) ke manager.
func applyConfigToManager(mgr *wa.Manager, cfg config.Config) {
	if mgr == nil {
		return
	}
	mgr.SetWatermark(cfg.MessageWatermark)
	mgr.SetAuditMaxRows(cfg.AuditMaxRows)
	if mgr.WebhookDispatcher() == nil && cfg.WebhookURL != "" {
		mgr.SetWebhookDispatcher(wa.NewWebhookDispatcherWithEvents(cfg.WebhookURL, cfg.WebhookSecret, cfg.WebhookEvents))
	}
	if cfg.ProxyURL != "" {
		if _, err := mgr.SetProxy(cfg.ProxyURL, wa.ProxyOptions{
			NoWebsocket: cfg.ProxyNoWS,
			OnlyLogin:   cfg.ProxyOnlyLogin,
			NoMedia:     cfg.ProxyNoMedia,
		}); err != nil {
			logf("peringatan: gagal mengatur proxy %s: %v", cfg.ProxyURL, err)
		}
	}
}

// Start menjalankan server dan menunggu sinyal shutdown (interrupt / SIGTERM).
func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case sig := <-sigCh:
		logf("sinyal %s diterima, mematikan server dengan aman...", sig)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.httpServer.Shutdown(shutdownCtx)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.httpServer.Shutdown(shutdownCtx)
	}
}

// Handler mengembalikan http.Handler utama (berguna untuk test).
func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}

// MultiManager mengembalikan registry multi-akun.
func (s *Server) MultiManager() *wa.MultiManager {
	return s.multi
}

// maxBodyBytes mengembalikan batas ukuran body request.
func (s *Server) maxBodyBytes() int64 {
	if s.cfg.MaxBodyBytes > 0 {
		return s.cfg.MaxBodyBytes
	}
	return config.DefaultMaxBodyBytes
}

// formatBytes memformat ukuran byte menjadi teks pendek.
func formatBytes(n int64) string {
	if n >= 1<<20 {
		return fmt.Sprintf("%d MB", n>>20)
	}
	if n >= 1<<10 {
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d B", n)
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
	// Batas ukuran body sudah diterapkan oleh bodyLimitMiddleware (MAX_BODY_MB).
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return errors.New("ukuran body terlalu besar")
		}
		if strings.Contains(err.Error(), "request body too large") {
			return errors.New("ukuran body terlalu besar")
		}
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
	case errors.Is(err, wa.ErrMessageNotFound):
		return http.StatusNotFound
	case errors.Is(err, wa.ErrAccountNotFound):
		return http.StatusNotFound
	case errors.Is(err, wa.ErrAuditNotFound):
		return http.StatusNotFound
	case errors.Is(err, wa.ErrWebhookLogNotFound):
		return http.StatusNotFound
	case errors.Is(err, wa.ErrInboxNotFound):
		return http.StatusNotFound
	default:
		return http.StatusBadRequest
	}
}
