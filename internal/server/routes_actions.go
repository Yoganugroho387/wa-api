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

// ---- Aksi Pesan ----

func (s *Server) handleSendReaction(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.SendReaction(ctx, req.To, req.MessageID, emoji, req.Sender)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleDeleteMessage(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.DeleteMessage(ctx, req.To, req.MessageID, req.Sender)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleEditMessage(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.EditMessage(ctx, req.To, req.MessageID, req.Message)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSendLocation(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.SendLocation(ctx, wa.LocationInput{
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
	res, err := s.mgr.SendContact(ctx, wa.ContactInput{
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

// ---- Manajemen Grup ----

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.CreateGroup(ctx, req.Name, req.Participants)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupInfo(w http.ResponseWriter, r *http.Request) {
	jid := strings.TrimSpace(r.URL.Query().Get("jid"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.GetGroupInfo(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupParticipants(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.UpdateGroupParticipants(ctx, req.JID, req.Action, req.Participants)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupName(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.SetGroupName(ctx, req.JID, req.Name)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupTopic(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.SetGroupTopic(ctx, req.JID, req.Topic)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupSettings(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.SetGroupSettings(ctx, req.JID, req.IsLocked, req.IsAnnounce)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupPhoto(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.SetGroupPhoto(ctx, req.JID, req.URL, req.Base64)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupInviteLink(w http.ResponseWriter, r *http.Request) {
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
	res, err := s.mgr.GetGroupInviteLink(ctx, req.JID, req.Reset)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupJoin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Link string `json:"link"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.JoinGroupWithLink(ctx, req.Link)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupLeave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		JID string `json:"jid"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := s.mgr.LeaveGroup(ctx, req.JID)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Antrean & Riwayat Pesan ----

func (s *Server) handleSendAsync(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To      string `json:"to"`
		Message string `json:"message"`
		ReplyTo string `json:"reply_to"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.mgr.SendAsync(req.To, req.Message, req.ReplyTo)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleQueueStatus(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{
		"stats":   s.mgr.QueueStats(),
		"pending": s.mgr.Queue().Pending(),
	})
}

func (s *Server) handleListMessages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 50
	if v := strings.TrimSpace(q.Get("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	offset := 0
	if v := strings.TrimSpace(q.Get("offset")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	items, total := s.mgr.ListMessages(limit, offset, q.Get("status"), q.Get("batch_id"), q.Get("to"))
	ok(w, map[string]any{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"items":  items,
	})
}

func (s *Server) handleGetMessage(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	msg, found := s.mgr.GetMessage(id)
	if !found {
		fail(w, statusForError(wa.ErrMessageNotFound), wa.ErrMessageNotFound.Error())
		return
	}
	ok(w, msg)
}

// ---- Riwayat & Status tambahan di root ----

// apiKeyPublic adalah representasi aman dari apiKey (tanpa token).
type apiKeyPublic struct {
	Name string `json:"name"`
	Role string `json:"role"`
}
