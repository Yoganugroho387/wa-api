// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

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
	mux.HandleFunc("GET /docs/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /openapi.json", s.handleOpenAPI)
	mux.HandleFunc("GET /swagger-ui/{file}", s.handleSwaggerAsset)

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
	mux.HandleFunc("POST /api/send/media", s.handleSendMedia)
	mux.HandleFunc("POST /api/send/bulk", s.handleSendBulk)
	mux.HandleFunc("POST /api/check", s.handleCheckNumbers)

	// ---- Aksi Pesan ----
	mux.HandleFunc("POST /api/send/reaction", s.handleSendReaction)
	mux.HandleFunc("POST /api/send/delete", s.handleDeleteMessage)
	mux.HandleFunc("POST /api/send/edit", s.handleEditMessage)
	mux.HandleFunc("POST /api/send/location", s.handleSendLocation)
	mux.HandleFunc("POST /api/send/contact", s.handleSendContact)

	// ---- Kontak & Grup ----
	mux.HandleFunc("GET /api/groups", s.handleGroups)
	mux.HandleFunc("POST /api/groups/create", s.handleCreateGroup)
	mux.HandleFunc("GET /api/groups/info", s.handleGroupInfo)
	mux.HandleFunc("POST /api/groups/participants", s.handleGroupParticipants)
	mux.HandleFunc("POST /api/groups/name", s.handleGroupName)
	mux.HandleFunc("POST /api/groups/topic", s.handleGroupTopic)
	mux.HandleFunc("POST /api/groups/settings", s.handleGroupSettings)
	mux.HandleFunc("POST /api/groups/photo", s.handleGroupPhoto)
	mux.HandleFunc("POST /api/groups/invite-link", s.handleGroupInviteLink)
	mux.HandleFunc("POST /api/groups/join", s.handleGroupJoin)
	mux.HandleFunc("POST /api/groups/leave", s.handleGroupLeave)
	mux.HandleFunc("GET /api/profile-picture", s.handleProfilePicture)
	mux.HandleFunc("GET /api/user-info", s.handleUserInfo)

	// ---- Event ----
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /api/webhook", s.handleWebhookStatus)
	mux.HandleFunc("POST /api/webhook/test", s.handleWebhookTest)

	// ---- Antrean & Riwayat Pesan ----
	mux.HandleFunc("POST /api/send/async", s.handleSendAsync)
	mux.HandleFunc("GET /api/queue", s.handleQueueStatus)
	mux.HandleFunc("GET /api/messages", s.handleListMessages)
	mux.HandleFunc("GET /api/messages/{id}", s.handleGetMessage)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{
		"name":      s.cfg.AppName + " (whatsmeow)",
		"author":    s.cfg.AppAuthor,
		"watermark": s.cfg.Watermark(),
		"repo":      s.cfg.RepoURL,
		"version":   "1.0.0",
		"docs":      "/docs",
		"features": []string{
			"send_text", "send_image", "send_media", "send_bulk", "send_reply",
			"send_reaction", "send_delete", "send_edit", "send_location", "send_contact",
			"send_async", "message_queue", "message_history",
			"groups_management", "webhook_events", "rate_limit", "api_keys",
		},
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
	html := strings.NewReplacer(
		"{{APP_NAME}}", s.cfg.AppName,
		"{{APP_AUTHOR}}", s.cfg.AppAuthor,
		"{{WATERMARK}}", s.cfg.Watermark(),
		"{{REPO_URL}}", s.cfg.RepoURL,
	).Replace(docsHTML)
	_, _ = w.Write([]byte(html))
}

// handleOpenAPI menyajikan spesifikasi OpenAPI 3.0 untuk Swagger UI.
func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(openapiSpec(s.cfg))
}

// swaggerContentTypes adalah daftar aset Swagger UI yang boleh diakses.
var swaggerContentTypes = map[string]string{
	"swagger-ui.css":                  "text/css; charset=utf-8",
	"swagger-ui-bundle.js":            "application/javascript; charset=utf-8",
	"swagger-ui-standalone-preset.js": "application/javascript; charset=utf-8",
}

// handleSwaggerAsset menyajikan aset Swagger UI yang di-embed di binary.
func (s *Server) handleSwaggerAsset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	contentType, allowed := swaggerContentTypes[name]
	if !allowed {
		fail(w, http.StatusNotFound, "aset Swagger UI tidak ditemukan")
		return
	}
	data, err := swaggerAssets.ReadFile("swaggerui/" + name)
	if err != nil {
		fail(w, http.StatusInternalServerError, "gagal membaca aset Swagger UI")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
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
	if _, err := s.mgr.QRLogin(); err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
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

// replyInfo membangun ReplyInfo dari field request, atau nil bila reply_to kosong.
func replyInfo(id, text, participant string) *wa.ReplyInfo {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	return &wa.ReplyInfo{
		MessageID:   id,
		Text:        text,
		Participant: strings.TrimSpace(participant),
	}
}

func (s *Server) handleSendText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To               string `json:"to"`
		Message          string `json:"message"`
		ReplyTo          string `json:"reply_to"`
		ReplyText        string `json:"reply_text"`
		ReplyParticipant string `json:"reply_participant"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.SendText(ctx, req.To, req.Message, replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant))
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendImage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To               string `json:"to"`
		ImageURL         string `json:"image_url"`
		ImageBase64      string `json:"image_base64"`
		Caption          string `json:"caption"`
		ReplyTo          string `json:"reply_to"`
		ReplyText        string `json:"reply_text"`
		ReplyParticipant string `json:"reply_participant"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	res, err := s.mgr.SendImage(ctx, req.To, req.ImageURL, req.ImageBase64, req.Caption, replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant))
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendMedia(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To               string `json:"to"`
		Type             string `json:"type"`
		URL              string `json:"url"`
		Base64           string `json:"base64"`
		Caption          string `json:"caption"`
		Filename         string `json:"filename"`
		MimeType         string `json:"mime_type"`
		ReplyTo          string `json:"reply_to"`
		ReplyText        string `json:"reply_text"`
		ReplyParticipant string `json:"reply_participant"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	res, err := s.mgr.SendMedia(ctx, wa.MediaInput{
		To:       req.To,
		Type:     req.Type,
		URL:      req.URL,
		Base64:   req.Base64,
		Caption:  req.Caption,
		Filename: req.Filename,
		MimeType: req.MimeType,
		Reply:    replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant),
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendBulk(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To      []string      `json:"to"`
		Message string        `json:"message"`
		Items   []wa.BulkItem `json:"items"`
		DelayMS int           `json:"delay_ms"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	items := req.Items
	if len(items) == 0 {
		for _, to := range req.To {
			items = append(items, wa.BulkItem{To: to, Message: req.Message})
		}
	}
	if len(items) == 0 {
		fail(w, http.StatusBadRequest, "to (array) atau items wajib diisi")
		return
	}
	if len(items) > 100 {
		fail(w, http.StatusBadRequest, "maksimal 100 tujuan per request")
		return
	}
	delay := time.Duration(req.DelayMS) * time.Millisecond
	if req.DelayMS <= 0 {
		delay = 1500 * time.Millisecond
	}
	res, err := s.mgr.SendBulk(r.Context(), items, delay)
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

// handleWebhookStatus menampilkan status konfigurasi webhook (tanpa secret).
func (s *Server) handleWebhookStatus(w http.ResponseWriter, r *http.Request) {
	st := s.mgr.WebhookStats()
	ok(w, st)
}

// handleWebhookTest mengirim satu event percobaan ke webhook.
func (s *Server) handleWebhookTest(w http.ResponseWriter, r *http.Request) {
	dispatcher := s.mgr.WebhookDispatcher()
	if dispatcher == nil || !dispatcher.Enabled() {
		fail(w, http.StatusBadRequest, "webhook nonaktif, isi WEBHOOK_URL terlebih dahulu")
		return
	}
	ev := s.mgr.RecordEvent("test", "Event percobaan webhook dari WA API")
	ok(w, map[string]any{
		"message": "event percobaan dikirim ke antrean webhook",
		"event":   ev,
		"stats":   dispatcher.Stats(),
	})
}

var _ = wa.ErrNotLoggedIn
