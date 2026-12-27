// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wa-api/internal/wa"
)

// intQuery membaca query integer dengan fallback default.
func intQuery(raw string, def int) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return n
}

// ---- Aksi Pesan ----

func (s *Server) handleSendReaction(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To        string `json:"to"`
		MessageID string `json:"message_id"`
		Emoji     string `json:"emoji"`
		Reaction  string `json:"reaction"`
		Sender    string `json:"sender"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	emoji := req.Emoji
	if emoji == "" {
		emoji = req.Reaction
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SendReaction(ctx, req.To, req.MessageID, emoji, req.Sender)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleDeleteMessage(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To        string `json:"to"`
		MessageID string `json:"message_id"`
		Sender    string `json:"sender"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.DeleteMessage(ctx, req.To, req.MessageID, req.Sender)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleEditMessage(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To        string `json:"to"`
		MessageID string `json:"message_id"`
		Message   string `json:"message"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.EditMessage(ctx, req.To, req.MessageID, req.Message)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendLocation(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To        string  `json:"to"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Name      string  `json:"name"`
		Address   string  `json:"address"`
		URL       string  `json:"url"`
		Comment   string  `json:"comment"`
		ReplyTo   string  `json:"reply_to"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SendLocation(ctx, wa.LocationInput{
		To:        req.To,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Name:      req.Name,
		Address:   req.Address,
		URL:       req.URL,
		Comment:   req.Comment,
		Reply:     replyInfo(req.ReplyTo, "", ""),
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendContact(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To          string `json:"to"`
		DisplayName string `json:"display_name"`
		Phone       string `json:"phone"`
		Vcard       string `json:"vcard"`
		ReplyTo     string `json:"reply_to"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SendContact(ctx, wa.ContactInput{
		To:          req.To,
		DisplayName: req.DisplayName,
		Phone:       req.Phone,
		Vcard:       req.Vcard,
		Reply:       replyInfo(req.ReplyTo, "", ""),
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSendRead mengirim read receipt (tanda sudah dibaca) untuk satu/lebih pesan.
func (s *Server) handleSendRead(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To        string   `json:"to"`
		MessageID string   `json:"message_id"`
		IDs       []string `json:"message_ids"`
		Sender    string   `json:"sender"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ids := req.IDs
	if len(ids) == 0 && strings.TrimSpace(req.MessageID) != "" {
		ids = strings.Split(req.MessageID, ",")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SendReadReceipt(ctx, req.To, ids, req.Sender)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSendTyping mengirim status sedang mengetik / berhenti mengetik ke chat.
func (s *Server) handleSendTyping(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To    string `json:"to"`
		State string `json:"state"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SendTyping(ctx, req.To, req.State)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSendPresence mengatur presence online/offline perangkat sendiri.
func (s *Server) handleSendPresence(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Online *bool  `json:"online"`
		State  string `json:"state"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	online := true
	if req.Online != nil {
		online = *req.Online
	} else if strings.TrimSpace(req.State) != "" {
		st := strings.ToLower(strings.TrimSpace(req.State))
		online = st == "available" || st == "online"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetOnline(ctx, online)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Manajemen Grup ----

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Name         string   `json:"name"`
		Participants []string `json:"participants"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.CreateGroup(ctx, req.Name, req.Participants)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupInfo(w http.ResponseWriter, r *http.Request) {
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
	res, err := mgr.GetGroupInfo(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupParticipants(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID          string   `json:"jid"`
		Action       string   `json:"action"`
		Participants []string `json:"participants"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.UpdateGroupParticipants(ctx, req.JID, req.Action, req.Participants)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupName(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID  string `json:"jid"`
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetGroupName(ctx, req.JID, req.Name)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupTopic(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID   string `json:"jid"`
		Topic string `json:"topic"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetGroupTopic(ctx, req.JID, req.Topic)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupSettings(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID        string `json:"jid"`
		IsLocked   *bool  `json:"is_locked"`
		IsAnnounce *bool  `json:"is_announce"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetGroupSettings(ctx, req.JID, req.IsLocked, req.IsAnnounce)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupPhoto(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID    string `json:"jid"`
		URL    string `json:"url"`
		Base64 string `json:"base64"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	res, err := mgr.SetGroupPhoto(ctx, req.JID, req.URL, req.Base64)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupInviteLink(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID   string `json:"jid"`
		Reset bool   `json:"reset"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetGroupInviteLink(ctx, req.JID, req.Reset)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupJoin(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Link string `json:"link"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.JoinGroupWithLink(ctx, req.Link)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupLeave(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID string `json:"jid"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.LeaveGroup(ctx, req.JID)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleGroupRequests mengambil daftar permintaan join grup.
func (s *Server) handleGroupRequests(w http.ResponseWriter, r *http.Request) {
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
	res, err := mgr.GetGroupRequests(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleUpdateGroupRequests menyetujui atau menolak permintaan join grup.
func (s *Server) handleUpdateGroupRequests(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID          string   `json:"jid"`
		Action       string   `json:"action"`
		Participants []string `json:"participants"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.UpdateGroupRequests(ctx, req.JID, req.Action, req.Participants)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleGroupApprovalMode mengaktifkan/menonaktifkan persetujuan join grup.
func (s *Server) handleGroupApprovalMode(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID      string `json:"jid"`
		Enabled  *bool  `json:"enabled"`
		Required *bool  `json:"required"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	var on *bool
	if req.Enabled != nil {
		on = req.Enabled
	} else {
		on = req.Required
	}
	if on == nil {
		fail(w, http.StatusBadRequest, "enabled (true/false) wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetGroupJoinApprovalMode(ctx, req.JID, *on)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Antrean & Riwayat Pesan ----

func (s *Server) handleSendAsync(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To      string `json:"to"`
		Message string `json:"message"`
		ReplyTo string `json:"reply_to"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := mgr.SendAsync(req.To, req.Message, req.ReplyTo)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleQueueStatus(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ok(w, map[string]any{
		"stats":   mgr.QueueStats(),
		"pending": mgr.Queue().Pending(),
	})
}

// handleQueueRetry memasukkan kembali pesan failed ke antrean.
// Body opsional: {"seq": 12} untuk satu pesan; kosong = semua failed.
func (s *Server) handleQueueRetry(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Seq int64 `json:"seq"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := decodeJSON(r, &req); err != nil {
			if !strings.Contains(err.Error(), "EOF") {
				fail(w, http.StatusBadRequest, err.Error())
				return
			}
		}
	}
	res, err := mgr.RetryQueue(req.Seq)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleListMessages(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	q := r.URL.Query()
	limit := intQuery(q.Get("limit"), 50)
	offset := intQuery(q.Get("offset"), 0)
	if offset < 0 {
		offset = 0
	}
	items, total := mgr.ListMessages(limit, offset, q.Get("status"), q.Get("batch_id"), q.Get("to"))
	ok(w, map[string]any{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"items":  items,
	})
}

func (s *Server) handleGetMessage(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	msg, found := mgr.GetMessage(id)
	if !found {
		fail(w, statusForError(wa.ErrMessageNotFound), wa.ErrMessageNotFound.Error())
		return
	}
	ok(w, msg)
}

// ---- Audit Log ----

// handleListLogs menampilkan audit log akses API.
// Query: limit, offset, method, path, status, key, since.
func (s *Server) handleListLogs(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	q := r.URL.Query()
	limit := intQuery(q.Get("limit"), 50)
	offset := intQuery(q.Get("offset"), 0)
	if offset < 0 {
		offset = 0
	}
	items, total := mgr.ListAuditLogs(wa.AuditFilter{
		Limit:  limit,
		Offset: offset,
		Method: q.Get("method"),
		Path:   q.Get("path"),
		Status: intQuery(q.Get("status"), 0),
		Key:    q.Get("key"),
		Since:  q.Get("since"),
	})
	ok(w, map[string]any{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"items":  items,
	})
}

// handleGetLog menampilkan detail satu baris audit log berdasarkan seq.
func (s *Server) handleGetLog(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	seq, okParse := parseSeqString(r.PathValue("id"))
	if !okParse {
		fail(w, http.StatusBadRequest, "id audit log tidak valid")
		return
	}
	item, found := mgr.GetAuditLog(seq)
	if !found {
		fail(w, statusForError(wa.ErrAuditNotFound), wa.ErrAuditNotFound.Error())
		return
	}
	ok(w, item)
}

// handleClearLogs menghapus semua audit log.
func (s *Server) handleClearLogs(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	n, err := mgr.ClearAuditLogs()
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{"deleted": n})
}

// parseSeqString mem-parse id numerik positif.
func parseSeqString(raw string) (int64, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}
