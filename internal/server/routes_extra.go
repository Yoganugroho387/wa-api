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

// ---- Pesan tambahan: stiker, poll, pesan sementara ----

// handleSendSticker mengirim stiker (webp) dari URL atau base64.
func (s *Server) handleSendSticker(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To               string `json:"to"`
		URL              string `json:"url"`
		StickerURL       string `json:"sticker_url"`
		Base64           string `json:"base64"`
		StickerBase64    string `json:"sticker_base64"`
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
	res, err := mgr.SendSticker(ctx, wa.MediaInput{
		To:       req.To,
		Type:     "sticker",
		URL:      firstNonEmpty(req.URL, req.StickerURL),
		Base64:   firstNonEmpty(req.Base64, req.StickerBase64),
		MimeType: req.MimeType,
		Reply:    replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant),
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSendPoll mengirim pesan poll (pilihan ganda opsional).
func (s *Server) handleSendPoll(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To               string   `json:"to"`
		Name             string   `json:"name"`
		Question         string   `json:"question"`
		Options          []string `json:"options"`
		SelectableCount  int      `json:"selectable_count"`
		ReplyTo          string   `json:"reply_to"`
		ReplyText        string   `json:"reply_text"`
		ReplyParticipant string   `json:"reply_participant"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	name := req.Name
	if strings.TrimSpace(name) == "" {
		name = req.Question
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.SendPoll(ctx, wa.PollInput{
		To:              req.To,
		Name:            name,
		Options:         req.Options,
		SelectableCount: req.SelectableCount,
		Reply:           replyInfo(req.ReplyTo, req.ReplyText, req.ReplyParticipant),
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSendPollVote mengirim suara untuk pesan poll tertentu.
func (s *Server) handleSendPollVote(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To         string   `json:"to"`
		PollID     string   `json:"poll_id"`
		PollSender string   `json:"poll_sender"`
		Options    []string `json:"options"`
		Option     string   `json:"option"`
		Timestamp  string   `json:"timestamp"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	opts := req.Options
	if len(opts) == 0 && strings.TrimSpace(req.Option) != "" {
		opts = []string{req.Option}
	}
	var ts time.Time
	if raw := strings.TrimSpace(req.Timestamp); raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			ts = parsed
		} else if unix, okParse := parseSeqString(raw); okParse {
			ts = time.Unix(unix, 0)
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.SendPollVote(ctx, req.To, req.PollID, req.PollSender, opts, ts)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSetDisappearingTimer mengatur timer pesan sementara (disappearing message) satu chat.
func (s *Server) handleSetDisappearingTimer(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		To    string `json:"to"`
		JID   string `json:"jid"`
		Timer string `json:"timer"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	chat := firstNonEmpty(req.To, req.JID)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetDisappearingTimer(ctx, chat, req.Timer)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSetDefaultDisappearingTimer mengatur timer pesan sementara default akun.
func (s *Server) handleSetDefaultDisappearingTimer(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Timer string `json:"timer"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetDefaultDisappearingTimer(ctx, req.Timer)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Panggilan & presence masuk ----

// handleRejectCall menolak panggilan masuk.
func (s *Server) handleRejectCall(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		From     string `json:"from"`
		CallFrom string `json:"call_from"`
		CallID   string `json:"call_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.RejectCall(ctx, firstNonEmpty(req.From, req.CallFrom), req.CallID)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// handleSubscribePresence berlangganan update presence satu pengguna.
func (s *Server) handleSubscribePresence(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID   string `json:"jid"`
		To    string `json:"to"`
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	target := firstNonEmpty(req.JID, req.To, req.Phone)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SubscribePresence(ctx, target)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Akun: privasi, status, QR kontak, bisnis, order, perangkat, bot, push ----

func (s *Server) handleGetPrivacy(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ignoreCache := strings.EqualFold(r.URL.Query().Get("refresh"), "true") || r.URL.Query().Get("refresh") == "1"
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetPrivacySettings(ctx, ignoreCache)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSetPrivacy(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Name  string `json:"name"`
		Key   string `json:"key"`
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	name := firstNonEmpty(req.Name, req.Key, req.Type)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetPrivacySetting(ctx, name, req.Value)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetStatusPrivacy(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetStatusPrivacy(ctx)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{"total": len(res), "items": res})
}

func (s *Server) handleSetStatus(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Text     string `json:"text"`
		Emoji    string `json:"emoji"`
		Duration int64  `json:"duration"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetStatusMessage(ctx, wa.StatusInput{
		Text:     req.Text,
		Emoji:    req.Emoji,
		Duration: req.Duration,
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetContactQRLink(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	revoke := strings.EqualFold(r.URL.Query().Get("revoke"), "true") || r.URL.Query().Get("revoke") == "1"
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetContactQRLink(ctx, revoke)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleResolveContactQRLink(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Code string `json:"code"`
		Link string `json:"link"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.ResolveContactQRLink(ctx, firstNonEmpty(req.Code, req.Link))
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetBusinessProfile(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	jid := strings.TrimSpace(r.URL.Query().Get("jid"))
	if jid == "" {
		jid = strings.TrimSpace(r.URL.Query().Get("to"))
	}
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetBusinessProfile(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleResolveBusinessLink(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Code string `json:"code"`
		Link string `json:"link"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.ResolveBusinessMessageLink(ctx, firstNonEmpty(req.Code, req.Link))
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetOrderDetails(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		OrderID string `json:"order_id"`
		Token   string `json:"token"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetOrderDetails(ctx, req.OrderID, req.Token)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetUserDevices(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	jid := firstNonEmpty(r.URL.Query().Get("jid"), r.URL.Query().Get("phone"), r.URL.Query().Get("to"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetUserDevices(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetBots(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetBotList(ctx)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{"total": len(res), "items": res})
}

func (s *Server) handleGetBotProfiles(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetBotProfiles(ctx)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, map[string]any{"total": len(res), "items": res})
}

func (s *Server) handleGetPushConfig(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetServerPushNotificationConfig(ctx)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleRegisterPush(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Type     string `json:"type"`
		Token    string `json:"token"`
		Endpoint string `json:"endpoint"`
		Auth     string `json:"auth"`
		P256DH   string `json:"p256dh"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.RegisterPushNotifications(ctx, wa.PushNotificationInput{
		Type:     req.Type,
		Token:    req.Token,
		Endpoint: req.Endpoint,
		Auth:     req.Auth,
		P256DH:   req.P256DH,
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleForceActiveReceipts(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Active *bool `json:"active"`
		Force  *bool `json:"force"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	} else if req.Force != nil {
		active = *req.Force
	}
	ok(w, mgr.SetForceActiveDeliveryReceipts(active))
}

func (s *Server) handleSendProtocolReceipt(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		MessageID string `json:"message_id"`
		Type      string `json:"type"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SendProtocolReceipt(ctx, req.MessageID, req.Type)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Blocklist ----

func (s *Server) handleGetBlocklist(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	dhash := r.URL.Query().Get("dhash")
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetBlocklist(ctx, dhash)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleUpdateBlocklist(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID    string `json:"jid"`
		To     string `json:"to"`
		Phone  string `json:"phone"`
		Action string `json:"action"`
		DHash  string `json:"dhash"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.UpdateBlocklist(ctx, firstNonEmpty(req.JID, req.To, req.Phone), req.Action, req.DHash)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Grup tambahan ----

func (s *Server) handleGroupMemberAddMode(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID  string `json:"jid"`
		Mode string `json:"mode"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetGroupMemberAddMode(ctx, req.JID, req.Mode)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupDescription(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID         string `json:"jid"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetGroupDescription(ctx, req.JID, req.Description)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupInfoFromLink(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	link := firstNonEmpty(r.URL.Query().Get("link"), r.URL.Query().Get("code"))
	if link == "" {
		fail(w, http.StatusBadRequest, "query link wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetGroupInfoFromLink(ctx, link)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupInfoFromInvite(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID        string `json:"jid"`
		Inviter    string `json:"inviter"`
		Code       string `json:"code"`
		Expiration int64  `json:"expiration"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetGroupInfoFromInvite(ctx, req.JID, req.Inviter, req.Code, req.Expiration)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGroupJoinInvite(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		JID        string `json:"jid"`
		Inviter    string `json:"inviter"`
		Code       string `json:"code"`
		Expiration int64  `json:"expiration"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.JoinGroupWithInvite(ctx, req.JID, req.Inviter, req.Code, req.Expiration)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetSubGroups(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	jid := firstNonEmpty(r.URL.Query().Get("jid"), r.URL.Query().Get("community"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetSubGroups(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetLinkedGroupsParticipants(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	jid := firstNonEmpty(r.URL.Query().Get("jid"), r.URL.Query().Get("community"))
	if jid == "" {
		fail(w, http.StatusBadRequest, "query jid wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.GetLinkedGroupsParticipants(ctx, jid)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleLinkGroup(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Parent string `json:"parent"`
		Child  string `json:"child"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.LinkGroup(ctx, req.Parent, req.Child)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleUnlinkGroup(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Parent string `json:"parent"`
		Child  string `json:"child"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.UnlinkGroup(ctx, req.Parent, req.Child)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Media masuk ----

// handleDownloadMedia mengunduh media dari pesan masuk (inbox) atau proto base64.
func (s *Server) handleDownloadMedia(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		ID          string `json:"id"`
		Seq         int64  `json:"seq"`
		MessageID   string `json:"message_id"`
		ProtoBase64 string `json:"proto_base64"`
		Type        string `json:"type"`
		Thumbnail   bool   `json:"thumbnail"`
		ToFile      bool   `json:"to_file"`
		Path        string `json:"path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	id := strings.TrimSpace(req.ID)
	if id == "" && req.Seq > 0 {
		id = strconv.FormatInt(req.Seq, 10)
	}
	if id == "" {
		id = strings.TrimSpace(req.MessageID)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	res, err := mgr.DownloadMedia(ctx, wa.DownloadMediaInput{
		ID:          id,
		ProtoBase64: req.ProtoBase64,
		Type:        req.Type,
		Thumbnail:   req.Thumbnail,
		ToFile:      req.ToFile,
		Path:        req.Path,
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleDownloadMediaPath(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		DirectPath string `json:"direct_path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	res, err := mgr.DownloadMediaWithPath(ctx, req.DirectPath)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleDeleteMedia(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		MediaType     string `json:"media_type"`
		Type          string `json:"type"`
		DirectPath    string `json:"direct_path"`
		FileEncSHA256 string `json:"file_enc_sha256"`
		EncFileSHA256 string `json:"enc_file_sha256"`
		EncHandle     string `json:"enc_handle"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.DeleteMedia(ctx,
		firstNonEmpty(req.MediaType, req.Type),
		req.DirectPath,
		firstNonEmpty(req.FileEncSHA256, req.EncFileSHA256),
		req.EncHandle,
	)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleMediaRetry(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Chat      string `json:"chat"`
		To        string `json:"to"`
		Sender    string `json:"sender"`
		MessageID string `json:"message_id"`
		IsFromMe  bool   `json:"is_from_me"`
		MediaKey  string `json:"media_key"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.SendMediaRetryReceipt(ctx, firstNonEmpty(req.Chat, req.To), req.Sender, req.MessageID, req.IsFromMe, req.MediaKey)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Inbox pesan masuk ----

func (s *Server) handleListInbox(w http.ResponseWriter, r *http.Request) {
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
	items, total := mgr.ListInboxMessages(limit, offset, q.Get("chat"), q.Get("type"), q.Get("q"))
	ok(w, map[string]any{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"items":  items,
	})
}

func (s *Server) handleGetInbox(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	msg, found := mgr.GetInboxMessage(id)
	if !found {
		fail(w, statusForError(wa.ErrInboxNotFound), wa.ErrInboxNotFound.Error())
		return
	}
	ok(w, msg)
}

func (s *Server) handleDeleteInbox(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if !mgr.DeleteInboxMessage(id) {
		fail(w, statusForError(wa.ErrInboxNotFound), wa.ErrInboxNotFound.Error())
		return
	}
	ok(w, map[string]any{"id": id, "deleted": true})
}

// handleDownloadInboxMedia mengunduh media dari pesan masuk berdasarkan id/seq.
// Query opsional: type, to_file, path, thumbnail.
func (s *Server) handleDownloadInboxMedia(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	q := r.URL.Query()
	toFile := strings.EqualFold(q.Get("to_file"), "true") || q.Get("to_file") == "1"
	thumb := strings.EqualFold(q.Get("thumbnail"), "true") || q.Get("thumbnail") == "1"
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	res, err := mgr.DownloadInboxMedia(ctx, wa.InboxDownloadInput{
		ID:        id,
		Type:      q.Get("type"),
		ToFile:    toFile,
		Path:      q.Get("path"),
		Thumbnail: thumb,
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

// ---- Infrastruktur: history sync, appstate, sticker pack, proxy, koneksi, enkripsi khusus ----

func (s *Server) handleRequestHistorySync(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		ChatJID   string `json:"chat_jid"`
		Chat      string `json:"chat"`
		MessageID string `json:"message_id"`
		Sender    string `json:"sender"`
		IsFromMe  bool   `json:"is_from_me"`
		Timestamp string `json:"timestamp"`
		Count     int    `json:"count"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	var ts time.Time
	if raw := strings.TrimSpace(req.Timestamp); raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			ts = parsed
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.RequestHistorySync(ctx, firstNonEmpty(req.ChatJID, req.Chat), req.MessageID, req.Sender, req.IsFromMe, ts, req.Count)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleFetchAppState(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Name            string `json:"name"`
		FullSync        bool   `json:"full_sync"`
		OnlyIfNotSynced bool   `json:"only_if_not_synced"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res, err := mgr.FetchAppState(ctx, req.Name, req.FullSync, req.OnlyIfNotSynced)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleMarkNotDirty(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		CleanType string `json:"clean_type"`
		Timestamp string `json:"timestamp"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ts := time.Now()
	if raw := strings.TrimSpace(req.Timestamp); raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			ts = parsed
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.MarkNotDirty(ctx, req.CleanType, ts)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleFetchStickerPack(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	packID := firstNonEmpty(r.URL.Query().Get("pack_id"), r.URL.Query().Get("id"))
	if packID == "" {
		fail(w, http.StatusBadRequest, "query pack_id wajib diisi")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.FetchStickerPack(ctx, packID)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleGetProxy(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ok(w, map[string]any{"proxy": mgr.GetProxy()})
}

func (s *Server) handleSetProxy(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Proxy       string `json:"proxy"`
		URL         string `json:"url"`
		NoWebsocket bool   `json:"no_websocket"`
		OnlyLogin   bool   `json:"only_login"`
		NoMedia     bool   `json:"no_media"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := mgr.SetProxy(firstNonEmpty(req.Proxy, req.URL), wa.ProxyOptions{
		NoWebsocket: req.NoWebsocket,
		OnlyLogin:   req.OnlyLogin,
		NoMedia:     req.NoMedia,
	})
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleSetPassive(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Passive *bool `json:"passive"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	passive := true
	if req.Passive != nil {
		passive = *req.Passive
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.SetPassive(ctx, passive)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleResetConnection(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ok(w, mgr.ResetConnection())
}

func (s *Server) handleLatestVersion(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if strings.EqualFold(r.URL.Query().Get("apply"), "true") || r.URL.Query().Get("apply") == "1" {
		res, err := mgr.ApplyLatestVersion(ctx)
		if err != nil {
			fail(w, statusForError(err), err.Error())
			return
		}
		ok(w, res)
		return
	}
	res, err := mgr.GetLatestVersion(ctx)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleDecryptEvent(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Chat        string `json:"chat"`
		To          string `json:"to"`
		Sender      string `json:"sender"`
		MessageID   string `json:"message_id"`
		IsFromMe    bool   `json:"is_from_me"`
		ProtoBase64 string `json:"proto_base64"`
		Proto       string `json:"proto"`
		Type        string `json:"type"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.DecryptEventMessage(ctx, firstNonEmpty(req.Chat, req.To), req.Sender, req.MessageID, req.IsFromMe, firstNonEmpty(req.ProtoBase64, req.Proto), req.Type)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleEncryptComment(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Chat      string `json:"chat"`
		To        string `json:"to"`
		Sender    string `json:"sender"`
		MessageID string `json:"message_id"`
		Text      string `json:"text"`
		Message   string `json:"message"`
		IsFromMe  bool   `json:"is_from_me"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.EncryptComment(ctx, firstNonEmpty(req.Chat, req.To), req.Sender, req.MessageID, firstNonEmpty(req.Text, req.Message), req.IsFromMe)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}

func (s *Server) handleEncryptReaction(w http.ResponseWriter, r *http.Request) {
	mgr := s.managerForRequest(w, r)
	if mgr == nil {
		return
	}
	var req struct {
		Chat      string `json:"chat"`
		To        string `json:"to"`
		Sender    string `json:"sender"`
		MessageID string `json:"message_id"`
		Emoji     string `json:"emoji"`
		Reaction  string `json:"reaction"`
		IsFromMe  bool   `json:"is_from_me"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := mgr.EncryptReaction(ctx, firstNonEmpty(req.Chat, req.To), req.Sender, req.MessageID, firstNonEmpty(req.Emoji, req.Reaction), req.IsFromMe)
	if err != nil {
		fail(w, statusForError(err), err.Error())
		return
	}
	ok(w, res)
}
