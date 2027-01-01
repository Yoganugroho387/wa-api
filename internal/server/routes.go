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
	mux.HandleFunc("GET /dashboard", s.handleDashboard)
	mux.HandleFunc("GET /dashboard/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dashboard", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /dashboard/{file}", s.handleDashboardAsset)

	// ---- Login dashboard web (username/password dari env) ----
	mux.HandleFunc("POST /api/dashboard/login", s.handleDashboardLogin)
	mux.HandleFunc("POST /api/dashboard/logout", s.handleDashboardLogout)
	mux.HandleFunc("GET /api/dashboard/session", s.handleDashboardSession)

	mux.HandleFunc("GET /openapi.json", s.handleOpenAPI)
	mux.HandleFunc("GET /swagger-ui/{file}", s.handleSwaggerAsset)
	mux.HandleFunc("GET /login", s.handleLoginPage)
	mux.HandleFunc("GET /login/{$}", s.handleLoginPage)

	// ---- Sesi / Login ----
	mux.HandleFunc("GET /api/status", s.handleStatus)
	mux.HandleFunc("POST /api/connect", s.handleConnect)
	mux.HandleFunc("POST /api/disconnect", s.handleDisconnect)
	mux.HandleFunc("POST /api/login/qr", s.handleQRLogin)
	mux.HandleFunc("GET /api/qr", s.handleQRCurrent)
	mux.HandleFunc("GET /api/qr.png", s.handleQRPNG)
	mux.HandleFunc("POST /api/login/pair", s.handlePairPhone)
	mux.HandleFunc("POST /api/logout", s.handleLogout)

	// ---- Multi akun ----
	mux.HandleFunc("GET /api/accounts", s.handleListAccounts)
	mux.HandleFunc("POST /api/accounts", s.handleCreateAccount)
	mux.HandleFunc("DELETE /api/accounts/{name}", s.handleDeleteAccount)

	// ---- Pesan ----
	mux.HandleFunc("POST /api/send/text", s.handleSendText)
	mux.HandleFunc("POST /api/send/image", s.handleSendImage)
	mux.HandleFunc("POST /api/send/media", s.handleSendMedia)
	mux.HandleFunc("POST /api/send/video", s.handleSendVideo)
	mux.HandleFunc("POST /api/send/audio", s.handleSendAudio)
	mux.HandleFunc("POST /api/send/document", s.handleSendDocument)
	mux.HandleFunc("POST /api/send/link-preview", s.handleSendLinkPreview)
	mux.HandleFunc("POST /api/send/bulk", s.handleSendBulk)
	mux.HandleFunc("POST /api/check", s.handleCheckNumbers)

	// ---- Aksi Pesan ----
	mux.HandleFunc("POST /api/send/reaction", s.handleSendReaction)
	mux.HandleFunc("POST /api/send/delete", s.handleDeleteMessage)
	mux.HandleFunc("POST /api/send/edit", s.handleEditMessage)
	mux.HandleFunc("POST /api/send/location", s.handleSendLocation)
	mux.HandleFunc("POST /api/send/contact", s.handleSendContact)
	mux.HandleFunc("POST /api/send/read", s.handleSendRead)
	mux.HandleFunc("POST /api/send/typing", s.handleSendTyping)
	mux.HandleFunc("POST /api/send/presence", s.handleSendPresence)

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
	mux.HandleFunc("GET /api/groups/requests", s.handleGroupRequests)
	mux.HandleFunc("POST /api/groups/requests", s.handleUpdateGroupRequests)
	mux.HandleFunc("POST /api/groups/approval-mode", s.handleGroupApprovalMode)
	mux.HandleFunc("GET /api/profile-picture", s.handleProfilePicture)
	mux.HandleFunc("GET /api/user-info", s.handleUserInfo)

	// ---- Event & Webhook ----
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /api/webhook", s.handleWebhookStatus)
	mux.HandleFunc("POST /api/webhook/test", s.handleWebhookTest)
	mux.HandleFunc("GET /api/webhook/deliveries", s.handleWebhookDeliveries)
	mux.HandleFunc("GET /api/webhook/deliveries/{id}", s.handleWebhookDeliveryDetail)
	mux.HandleFunc("POST /api/webhook/retry", s.handleWebhookRetry)

	// ---- Antrean & Riwayat Pesan ----
	mux.HandleFunc("POST /api/send/async", s.handleSendAsync)
	mux.HandleFunc("GET /api/queue", s.handleQueueStatus)
	mux.HandleFunc("POST /api/queue/retry", s.handleQueueRetry)
	mux.HandleFunc("GET /api/messages", s.handleListMessages)
	mux.HandleFunc("GET /api/messages/{id}", s.handleGetMessage)

	// ---- Audit Log ----
	mux.HandleFunc("GET /api/logs", s.handleListLogs)
	mux.HandleFunc("GET /api/logs/{id}", s.handleGetLog)
	mux.HandleFunc("DELETE /api/logs", s.handleClearLogs)

	// ---- Pesan tambahan: stiker, poll, pesan sementara ----
	mux.HandleFunc("POST /api/send/sticker", s.handleSendSticker)
	mux.HandleFunc("POST /api/send/poll", s.handleSendPoll)
	mux.HandleFunc("POST /api/send/poll-vote", s.handleSendPollVote)
	mux.HandleFunc("POST /api/send/disappearing", s.handleSetDisappearingTimer)
	mux.HandleFunc("POST /api/send/disappearing/default", s.handleSetDefaultDisappearingTimer)

	// ---- Panggilan & presence masuk ----
	mux.HandleFunc("POST /api/call/reject", s.handleRejectCall)
	mux.HandleFunc("POST /api/presence/subscribe", s.handleSubscribePresence)

	// ---- Akun: privasi, status, QR kontak, bisnis, order, perangkat, bot, push ----
	mux.HandleFunc("GET /api/privacy", s.handleGetPrivacy)
	mux.HandleFunc("POST /api/privacy", s.handleSetPrivacy)
	mux.HandleFunc("GET /api/status-privacy", s.handleGetStatusPrivacy)
	mux.HandleFunc("POST /api/status-message", s.handleSetStatus)
	mux.HandleFunc("GET /api/contact-qr", s.handleGetContactQRLink)
	mux.HandleFunc("POST /api/contact-qr/resolve", s.handleResolveContactQRLink)
	mux.HandleFunc("GET /api/business/profile", s.handleGetBusinessProfile)
	mux.HandleFunc("POST /api/business/resolve-link", s.handleResolveBusinessLink)
	mux.HandleFunc("POST /api/orders/details", s.handleGetOrderDetails)
	mux.HandleFunc("GET /api/devices", s.handleGetUserDevices)
	mux.HandleFunc("GET /api/bots", s.handleGetBots)
	mux.HandleFunc("GET /api/bots/profiles", s.handleGetBotProfiles)
	mux.HandleFunc("GET /api/push/config", s.handleGetPushConfig)
	mux.HandleFunc("POST /api/push/register", s.handleRegisterPush)
	mux.HandleFunc("POST /api/receipt/force-active", s.handleForceActiveReceipts)
	mux.HandleFunc("POST /api/send/receipt", s.handleSendProtocolReceipt)
	mux.HandleFunc("GET /api/blocklist", s.handleGetBlocklist)
	mux.HandleFunc("POST /api/blocklist", s.handleUpdateBlocklist)

	// ---- Grup tambahan ----
	mux.HandleFunc("POST /api/groups/member-add-mode", s.handleGroupMemberAddMode)
	mux.HandleFunc("POST /api/groups/description", s.handleGroupDescription)
	mux.HandleFunc("GET /api/groups/info-from-link", s.handleGroupInfoFromLink)
	mux.HandleFunc("POST /api/groups/info-from-invite", s.handleGroupInfoFromInvite)
	mux.HandleFunc("POST /api/groups/join-invite", s.handleGroupJoinInvite)
	mux.HandleFunc("GET /api/groups/sub-groups", s.handleGetSubGroups)
	mux.HandleFunc("GET /api/groups/linked-participants", s.handleGetLinkedGroupsParticipants)
	mux.HandleFunc("POST /api/groups/link", s.handleLinkGroup)
	mux.HandleFunc("POST /api/groups/unlink", s.handleUnlinkGroup)

	// ---- Media masuk ----
	mux.HandleFunc("POST /api/media/download", s.handleDownloadMedia)
	mux.HandleFunc("POST /api/media/download-path", s.handleDownloadMediaPath)
	mux.HandleFunc("POST /api/media/delete", s.handleDeleteMedia)
	mux.HandleFunc("POST /api/media/retry", s.handleMediaRetry)

	// ---- Inbox pesan masuk ----
	mux.HandleFunc("GET /api/inbox", s.handleListInbox)
	mux.HandleFunc("GET /api/chats", s.handleChats)
	mux.HandleFunc("GET /api/chats/messages", s.handleChatMessages)
	mux.HandleFunc("GET /api/chats/info", s.handleChatInfo)
	mux.HandleFunc("POST /api/chats/read", s.handleChatRead)
	mux.HandleFunc("GET /api/inbox/{id}", s.handleGetInbox)
	mux.HandleFunc("DELETE /api/inbox/{id}", s.handleDeleteInbox)
	mux.HandleFunc("POST /api/inbox/{id}/download", s.handleDownloadInboxMedia)

	// ---- Infrastruktur: history sync, appstate, sticker pack, proxy, koneksi, enkripsi khusus ----
	mux.HandleFunc("POST /api/history/sync", s.handleRequestHistorySync)
	mux.HandleFunc("POST /api/appstate/fetch", s.handleFetchAppState)
	mux.HandleFunc("POST /api/appstate/not-dirty", s.handleMarkNotDirty)
	mux.HandleFunc("GET /api/sticker-pack", s.handleFetchStickerPack)
	mux.HandleFunc("GET /api/proxy", s.handleGetProxy)
	mux.HandleFunc("POST /api/proxy", s.handleSetProxy)
	mux.HandleFunc("POST /api/passive", s.handleSetPassive)
	mux.HandleFunc("POST /api/connection/reset", s.handleResetConnection)
	mux.HandleFunc("GET /api/latest-version", s.handleLatestVersion)
	mux.HandleFunc("POST /api/decrypt/event", s.handleDecryptEvent)
	mux.HandleFunc("POST /api/send/comment", s.handleEncryptComment)
	mux.HandleFunc("POST /api/send/encrypted-reaction", s.handleEncryptReaction)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{
		"name":      s.cfg.AppName + " (whatsmeow)",
		"author":    s.cfg.AppAuthor,
		"watermark": s.cfg.Watermark(),
		"repo":      s.cfg.RepoURL,
		"version":   "1.2.0",
		"docs":      "/docs",
		"login":     "/dashboard",
		"dashboard": "/dashboard",
		"features": []string{
			"send_text", "send_image", "send_media", "send_bulk", "send_reply",
			"send_video", "send_audio", "send_document", "send_link_preview",
			"send_sticker", "send_poll", "send_poll_vote", "send_disappearing_timer",
			"send_reaction", "send_delete", "send_edit", "send_location", "send_contact",
			"send_read", "send_typing", "send_presence",
			"send_async", "message_queue", "message_history", "queue_resume", "queue_retry",
			"groups_management", "group_join_requests", "groups_extra",
			"incoming_inbox", "download_incoming_media", "delete_media", "media_retry",
			"reject_call", "subscribe_presence",
			"privacy_settings", "status_privacy", "set_status", "contact_qr_link",
			"business_profile", "business_link", "order_details", "user_devices",
			"bot_list", "bot_profiles", "push_notifications",
			"blocklist", "history_sync", "appstate_fetch", "sticker_pack", "proxy",
			"encrypted_reaction", "encrypted_comment", "decrypt_event_message",
			"webhook_events", "webhook_events_filter", "webhook_deliveries", "webhook_retry",
			"audit_log", "multi_account", "web_dashboard",
			"rate_limit", "api_keys",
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

// handleLoginPage mengalihkan /login ke dashboard. Halaman login WhatsApp
// terpisah tidak lagi disediakan agar tidak ada halaman publik yang bisa
// memicu QR/pairing/logout; semua login dilakukan dari dashboard.
func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/dashboard", http.StatusFound)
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
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ok(w, mgr.GetStatus())
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	if err := mgr.Connect(); err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, mgr.GetStatus())
}

func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	mgr.Disconnect()
	ok(w, map[string]any{"message": "terputus"})
}

func (s *Server) handleQRLogin(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	if _, err := mgr.QRLogin(); err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{
		"message": "QR login dimulai, ambil QR lewat GET /api/qr atau gambar di GET /api/qr.png",
	})
}

func (s *Server) handleQRCurrent(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	res := mgr.CurrentQR()
	if res.Event == "none" {
		fail(w, http.StatusNotFound, res.Error)
		return
	}
	ok(w, res)
}

func (s *Server) handleQRPNG(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	png := mgr.QRPNG()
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
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	code, err := mgr.PairPhone(ctx, req.Phone)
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
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := mgr.Logout(ctx); err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{"message": "berhasil logout"})
}

// ---- Multi akun ----

// handleListAccounts menampilkan daftar akun WhatsApp yang aktif di server.
func (s *Server) handleListAccounts(w http.ResponseWriter, r *http.Request) {
	if s.multi == nil {
		ok(w, map[string]any{"total": 0, "accounts": []wa.AccountInfo{}})
		return
	}
	accounts := s.multi.List()
	ok(w, map[string]any{
		"total":    len(accounts),
		"accounts": accounts,
	})
}

// handleCreateAccount menambahkan akun WhatsApp baru (sesi baru, belum login).
func (s *Server) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.multi == nil {
		fail(w, http.StatusInternalServerError, "multi akun tidak tersedia")
		return
	}
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if name == "" {
		fail(w, http.StatusBadRequest, "nama akun wajib diisi")
		return
	}
	mgr, created, err := s.multi.Create(name)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	// Akun baru memakai konfigurasi runtime yang sama (watermark, webhook, audit).
	applyConfigToManager(mgr, s.cfg)
	st := mgr.GetStatus()
	ok(w, map[string]any{
		"name":    mgr.AccountName(),
		"created": created,
		"status":  st,
		"message": "akun siap; login lewat /api/login/qr atau /api/login/pair dengan header X-Account: " + mgr.AccountName(),
	})
}

// handleDeleteAccount menutup dan menghapus akun non-default dari daftar aktif.
func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	if name == "" {
		fail(w, http.StatusBadRequest, "nama akun wajib diisi")
		return
	}
	if s.multi == nil {
		fail(w, http.StatusInternalServerError, "multi akun tidak tersedia")
		return
	}
	if err := s.multi.Delete(name); err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{"name": strings.ToLower(name), "deleted": true})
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
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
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
	res, err := mgr.SendText(ctx, req.To, req.Message, replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant))
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendImage(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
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
	res, err := mgr.SendImage(ctx, req.To, req.ImageURL, req.ImageBase64, req.Caption, replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant))
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendMedia(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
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
	res, err := mgr.SendMedia(ctx, wa.MediaInput{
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

// handleSendVideo mengirim video (alias /api/send/media type=video).
func (s *Server) handleSendVideo(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To               string `json:"to"`
		URL              string `json:"url"`
		VideoURL         string `json:"video_url"`
		Base64           string `json:"base64"`
		VideoBase64      string `json:"video_base64"`
		Caption          string `json:"caption"`
		MimeType         string `json:"mime_type"`
		ReplyTo          string `json:"reply_to"`
		ReplyText        string `json:"reply_text"`
		ReplyParticipant string `json:"reply_participant"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	srcURL := firstNonEmpty(req.URL, req.VideoURL)
	srcB64 := firstNonEmpty(req.Base64, req.VideoBase64)
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	res, err := mgr.SendMedia(ctx, wa.MediaInput{
		To:       req.To,
		Type:     "video",
		URL:      srcURL,
		Base64:   srcB64,
		Caption:  req.Caption,
		MimeType: req.MimeType,
		Reply:    replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant),
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSendAudio mengirim audio (alias /api/send/media type=audio).
func (s *Server) handleSendAudio(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To               string `json:"to"`
		URL              string `json:"url"`
		AudioURL         string `json:"audio_url"`
		Base64           string `json:"base64"`
		AudioBase64      string `json:"audio_base64"`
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
	res, err := mgr.SendMedia(ctx, wa.MediaInput{
		To:       req.To,
		Type:     "audio",
		URL:      firstNonEmpty(req.URL, req.AudioURL),
		Base64:   firstNonEmpty(req.Base64, req.AudioBase64),
		MimeType: req.MimeType,
		Reply:    replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant),
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSendDocument mengirim dokumen (alias /api/send/media type=document).
func (s *Server) handleSendDocument(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To               string `json:"to"`
		URL              string `json:"url"`
		DocumentURL      string `json:"document_url"`
		Base64           string `json:"base64"`
		DocumentBase64   string `json:"document_base64"`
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
	res, err := mgr.SendMedia(ctx, wa.MediaInput{
		To:       req.To,
		Type:     "document",
		URL:      firstNonEmpty(req.URL, req.DocumentURL),
		Base64:   firstNonEmpty(req.Base64, req.DocumentBase64),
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

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// handleSendLinkPreview mengirim pesan teks dengan preview tautan kustom.
func (s *Server) handleSendLinkPreview(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To               string `json:"to"`
		Message          string `json:"message"`
		URL              string `json:"url"`
		Title            string `json:"title"`
		Description      string `json:"description"`
		MatchedText      string `json:"matched_text"`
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
	res, err := mgr.SendTextWithPreview(ctx, req.To, req.Message, &wa.LinkPreview{
		URL:         req.URL,
		Title:       req.Title,
		Description: req.Description,
		MatchedText: req.MatchedText,
	}, replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant))
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendBulk(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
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
	res, err := mgr.SendBulk(r.Context(), items, delay)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleCheckNumbers(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Phones []string `json:"phones"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.CheckNumbers(ctx, req.Phones)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Kontak & Grup ----

func (s *Server) handleGroups(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetGroups(ctx)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleProfilePicture(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	jid := strings.TrimSpace(r.URL.Query().Get("jid"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	preview := r.URL.Query().Get("preview") != "false"
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetProfilePicture(ctx, jid, preview)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleUserInfo(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	jid := strings.TrimSpace(r.URL.Query().Get("jid"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetUserInfo(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Event & Webhook ----

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	events := mgr.Events()
	ok(w, map[string]any{
		"total":  len(events),
		"events": events,
	})
}

// handleWebhookStatus menampilkan status konfigurasi webhook (tanpa secret).
func (s *Server) handleWebhookStatus(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	st := mgr.WebhookStats()
	ok(w, st)
}

// handleWebhookTest mengirim satu event percobaan ke webhook.
func (s *Server) handleWebhookTest(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	dispatcher := mgr.WebhookDispatcher()
	if dispatcher == nil || !dispatcher.Enabled() {
		fail(w, http.StatusBadRequest, "webhook nonaktif, isi WEBHOOK_URL terlebih dahulu")
		return
	}
	ev := mgr.RecordEventForced("test", "Event percobaan webhook dari WA API")
	ok(w, map[string]any{
		"message": "event percobaan dikirim ke antrean webhook",
		"event":   ev,
		"stats":   dispatcher.Stats(),
	})
}

// handleWebhookDeliveries menampilkan riwayat pengiriman webhook (termasuk dead-letter).
// Query: limit, offset, status (pending|sent|dead), type.
func (s *Server) handleWebhookDeliveries(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	q := r.URL.Query()
	limit := intQuery(q.Get("limit"), 50)
	offset := intQuery(q.Get("offset"), 0)
	items, total := mgr.ListWebhookLogs(limit, offset, q.Get("status"), q.Get("type"))
	ok(w, map[string]any{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"items":  items,
	})
}

// handleWebhookDeliveryDetail menampilkan detail satu riwayat webhook (seq atau event_id).
func (s *Server) handleWebhookDeliveryDetail(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	item, found := mgr.GetWebhookLog(id)
	if !found {
		fail(w, http.StatusNotFound, wa.ErrWebhookLogNotFound.Error())
		return
	}
	ok(w, item)
}

// handleWebhookRetry mengirim ulang riwayat webhook berstatus dead.
// Body opsional: {"seq": 12} untuk satu baris; kosong = semua dead (maks 100).
func (s *Server) handleWebhookRetry(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Seq int64  `json:"seq"`
		ID  string `json:"id"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := decodeJSON(r, &req); err != nil {
			// Body kosong dianggap retry semua.
			if !strings.Contains(err.Error(), "EOF") {
				fail(w, http.StatusBadRequest, err.Error())
				return
			}
		}
	}
	seq := req.Seq
	if seq <= 0 && strings.TrimSpace(req.ID) != "" {
		if item, found := mgr.GetWebhookLog(req.ID); found {
			seq = item.Seq
		}
	}
	requeued, err := mgr.RetryWebhook(seq)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{
		"requeued": requeued,
		"seq":      seq,
		"stats":    mgr.WebhookStats(),
	})
}
