// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wa-api/internal/wa"
)

// handleChats mengembalikan daftar chat (pribadi + grup) akun aktif.
func (s *Server) handleChats(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := 100
	if v := strings.TrimSpace(r.URL.Query().Get("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	chats, err := mgr.ListChats(ctx, q, limit)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	st := mgr.GetStatus()
	ok(w, map[string]any{
		"total":     len(chats),
		"chats":     chats,
		"connected": st.Connected && st.LoggedIn,
	})
}

// handleChatMessages mengembalikan pesan dalam satu chat (urut lama ke baru).
func (s *Server) handleChatMessages(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	chat := strings.TrimSpace(r.URL.Query().Get("chat"))
	if chat == "" {
		fail(w, http.StatusBadRequest, "query chat wajib diisi")
		return
	}
	limit := 50
	if v := strings.TrimSpace(r.URL.Query().Get("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	msgs, err := mgr.GetChatMessages(ctx, chat, limit)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	st := mgr.GetStatus()
	ok(w, map[string]any{
		"chat":      chat,
		"total":     len(msgs),
		"messages":  msgs,
		"connected": st.Connected && st.LoggedIn,
	})
}

// handleChatInfo mengembalikan detail chat (info grup + anggota atau kontak).
func (s *Server) handleChatInfo(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	chat := strings.TrimSpace(r.URL.Query().Get("chat"))
	if chat == "" {
		fail(w, http.StatusBadRequest, "query chat wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	info, err := mgr.GetChatInfo(ctx, chat)
	if err != nil {
		if errors.Is(err, wa.ErrChatNotFound) {
			fail(w, http.StatusNotFound, err.Error())
			return
		}
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, info)
}

// handleChatRead menandai chat sudah dibaca (unread = 0).
func (s *Server) handleChatRead(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Chat string `json:"chat"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := mgr.MarkChatRead(req.Chat); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, map[string]any{"chat": strings.TrimSpace(req.Chat), "unread": 0})
}
