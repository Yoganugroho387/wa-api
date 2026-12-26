package server

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"wa-api/internal/wa"
)

func logf(format string, args ...any) {
	log.Printf("[HTTP] "+format, args...)
}

// routes mendaftarkan seluruh endpoint API.
func (s *Server) routes(mux *http.ServeMux) {
	// ---- Info ----
	mux.HandleFunc("GET /{$}", s.handleRoot)
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /docs", s.handleDocs)

	// ---- Sesi / Login ----
	mux.HandleFunc("GET /api/status", s.handleStatus)
	mux.HandleFunc("POST /api/connect", s.handleConnect)
	mux.HandleFunc("POST /api/disconnect", s.handleDisconnect)
	mux.HandleFunc("POST /api/login/qr", s.handleQRLogin)
	mux.HandleFunc("GET /api/qr", s.handleQRCurrent)
	mux.HandleFunc("GET /api/qr.png", s.handleQRPNG)
	mux.HandleFunc("POST /api/login/pair", s.handlePairPhone)
	mux.HandleFunc("POST /api/logout", s.handleLogout)

	// ---- Pesan ----
	mux.HandleFunc("POST /api/send/text", s.handleSendText)
	mux.HandleFunc("POST /api/send/image", s.handleSendImage)
	mux.HandleFunc("POST /api/check", s.handleCheckNumbers)

	// ---- Kontak & Grup ----
	mux.HandleFunc("GET /api/groups", s.handleGroups)
	mux.HandleFunc("GET /api/profile-picture", s.handleProfilePicture)
	mux.HandleFunc("GET /api/user-info", s.handleUserInfo)

	// ---- Event ----
	mux.HandleFunc("GET /api/events", s.handleEvents)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{
		"name":    "WA API (whatsmeow)",
		"version": "1.0.0",
		"docs":    "/docs",
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{
		"status": "up",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func (s *Server) handleDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(docsHTML))
}

// ---- Sesi ----

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	ok(w, s.mgr.GetStatus())
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.Connect(); err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, s.mgr.GetStatus())
}

func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	s.mgr.Disconnect()
	ok(w, map[string]any{"message": "terputus"})
}

func (s *Server) handleQRLogin(w http.ResponseWriter, r *http.Request) {
	ch, err := s.mgr.QRLogin()
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	go func() {
		for range ch {
			// channel di-drain oleh Manager.consumeQR
		}
	}()
	ok(w, map[string]any{
		"message": "QR login dimulai, ambil QR lewat GET /api/qr atau gambar di GET /api/qr.png",
	})
}

func (s *Server) handleQRCurrent(w http.ResponseWriter, r *http.Request) {
	res := s.mgr.CurrentQR()
	if res.Event == "none" {
		fail(w, http.StatusNotFound, res.Error)
		return
	}
	ok(w, res)
}

func (s *Server) handleQRPNG(w http.ResponseWriter, r *http.Request) {
	png := s.mgr.QRPNG()
	if len(png) == 0 {
		fail(w, http.StatusNotFound, "QR belum tersedia")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}

func (s *Server) handlePairPhone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	code, err := s.mgr.PairPhone(ctx, req.Phone)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{
		"pair_code":   code,
		"instruction": "Buka WhatsApp > Perangkat Tertaut > Tautkan dengan nomor telepon, lalu masukkan kode tersebut.",
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := s.mgr.Logout(ctx); err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{"message": "berhasil logout"})
}

// ---- Pesan ----

func (s *Server) handleSendText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To      string `json:"to"`
		Message string `json:"message"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.SendText(ctx, req.To, req.Message)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendImage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To       string `json:"to"`
		ImageURL string `json:"image_url"`
		Caption  string `json:"caption"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := s.mgr.SendImage(ctx, req.To, req.ImageURL, req.Caption)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleCheckNumbers(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phones []string `json:"phones"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.CheckNumbers(ctx, req.Phones)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Kontak & Grup ----

func (s *Server) handleGroups(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.GetGroups(ctx)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleProfilePicture(w http.ResponseWriter, r *http.Request) {
	jid := strings.TrimSpace(r.URL.Query().Get("jid"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	preview := r.URL.Query().Get("preview") != "false"
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.GetProfilePicture(ctx, jid, preview)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleUserInfo(w http.ResponseWriter, r *http.Request) {
	jid := strings.TrimSpace(r.URL.Query().Get("jid"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.GetUserInfo(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Event ----

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	events := s.mgr.Events()
	ok(w, map[string]any{
		"total":  len(events),
		"events": events,
	})
}

var _ = wa.ErrNotLoggedIn
