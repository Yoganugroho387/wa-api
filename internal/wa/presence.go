// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// SendReadReceipt menandai pesan di chat tertentu sebagai sudah dibaca
// (mengirim read receipt ke pengirim).
func (m *Manager) SendReadReceipt(ctx context.Context, to string, messageIDs []string, sender string) (map[string]any, error) {
	to = strings.TrimSpace(to)
	if to == "" {
		return nil, errors.New("tujuan (to) wajib diisi")
	}
	ids := make([]types.MessageID, 0, len(messageIDs))
	idStrings := make([]string, 0, len(messageIDs))
	for _, id := range messageIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, types.MessageID(id))
			idStrings = append(idStrings, id)
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("message_id (boleh array) wajib diisi minimal satu")
	}
	chat, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	senderJID := types.EmptyJID
	if s := strings.TrimSpace(sender); s != "" {
		senderJID, err = parseJID(s)
		if err != nil {
			return nil, err
		}
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	now := time.Now()
	if err := m.client.MarkRead(ctx, ids, now, chat, senderJID); err != nil {
		return nil, fmt.Errorf("gagal menandai pesan dibaca: %w", err)
	}
	// Pesan keluar di chat tersebut (bila ada di riwayat) ikut ditandai read.
	m.updateReadStatus(chat.String(), idStrings, now.Format(time.RFC3339))
	return map[string]any{
		"to":          chat.String(),
		"message_ids": idStrings,
		"count":       len(ids),
		"read":        true,
		"timestamp":   now.Format(time.RFC3339),
	}, nil
}

// SendTyping mengirim status "sedang mengetik" (state: composing/composing_audio)
// atau berhenti mengetik (state: paused) ke chat.
func (m *Manager) SendTyping(ctx context.Context, to, state string) (map[string]any, error) {
	chat, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	state = strings.ToLower(strings.TrimSpace(state))
	if state == "" {
		state = "composing"
	}
	var presence types.ChatPresence
	var media types.ChatPresenceMedia = types.ChatPresenceMediaText
	switch state {
	case "composing", "typing", "mengetik":
		presence = types.ChatPresenceComposing
	case "composing_audio", "recording", "audio":
		presence = types.ChatPresenceComposing
		media = types.ChatPresenceMediaAudio
	case "paused", "stop", "berhenti":
		presence = types.ChatPresencePaused
	default:
		return nil, errors.New("state tidak didukung: " + state + " (pakai composing / composing_audio / paused)")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SendChatPresence(ctx, chat, presence, media); err != nil {
		return nil, fmt.Errorf("gagal mengirim status mengetik: %w", err)
	}
	return map[string]any{
		"to":    chat.String(),
		"state": string(presence),
		"media": string(media),
		"sent":  true,
	}, nil
}

// SetOnline mengirim presence available / unavailable untuk perangkat sendiri.
func (m *Manager) SetOnline(ctx context.Context, online bool) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	state := types.PresenceUnavailable
	if online {
		state = types.PresenceAvailable
	}
	if err := m.client.SendPresence(ctx, state); err != nil {
		return nil, fmt.Errorf("gagal mengirim presence: %w", err)
	}
	return map[string]any{
		"online": online,
		"state":  string(state),
	}, nil
}

// RejectCall menolak panggilan masuk (tanpa menjawab).
func (m *Manager) RejectCall(ctx context.Context, callFromJID, callID string) (map[string]any, error) {
	from, err := parseJID(callFromJID)
	if err != nil {
		return nil, err
	}
	callID = strings.TrimSpace(callID)
	if callID == "" {
		return nil, errors.New("call_id wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.RejectCall(ctx, from, callID); err != nil {
		return nil, fmt.Errorf("gagal menolak panggilan: %w", err)
	}
	return map[string]any{
		"from":     from.String(),
		"call_id":  callID,
		"rejected": true,
	}, nil
}

// SubscribePresence berlangganan update presence (online/offline/last seen)
// untuk satu JID pengguna. Event masuk tipe "presence".
func (m *Manager) SubscribePresence(ctx context.Context, jidStr string) (map[string]any, error) {
	jid, err := parseJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SubscribePresence(ctx, jid); err != nil {
		return nil, fmt.Errorf("gagal berlangganan presence: %w", err)
	}
	return map[string]any{
		"jid":        jid.String(),
		"subscribed": true,
	}, nil
}

// LinkPreview adalah data preview tautan untuk pesan teks.
type LinkPreview struct {
	URL         string // URL tautan (bila MatchedText kosong, dipakai sebagai MatchedText)
	Title       string
	Description string
	MatchedText string // URL / teks yang ditampilkan pada preview (mis. https://example.com)
}

// SendTextWithPreview mengirim pesan teks lengkap dengan preview tautan kustom.
// Bila text kosong tetapi URL diisi, text memakai URL tersebut.
func (m *Manager) SendTextWithPreview(ctx context.Context, to, text string, preview *LinkPreview, reply *ReplyInfo) (map[string]any, error) {
	if preview == nil {
		return nil, errors.New("data preview (title/description/url) wajib diisi")
	}
	urlStr := strings.TrimSpace(preview.URL)
	matched := strings.TrimSpace(preview.MatchedText)
	if matched == "" {
		matched = urlStr
	}
	title := strings.TrimSpace(preview.Title)
	desc := strings.TrimSpace(preview.Description)
	if title == "" && desc == "" && matched == "" {
		return nil, errors.New("title/description/url preview wajib diisi minimal satu")
	}
	if strings.TrimSpace(text) == "" {
		text = matched
	}
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("pesan (message) wajib diisi")
	}
	content := m.applyWatermark(text)
	jid, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	ext := &waE2E.ExtendedTextMessage{
		Text:        proto.String(content),
		ContextInfo: reply.contextInfo(),
		PreviewType: waE2E.ExtendedTextMessage_NONE.Enum(),
	}
	if title != "" {
		ext.Title = proto.String(title)
	}
	if desc != "" {
		ext.Description = proto.String(desc)
	}
	if matched != "" {
		ext.MatchedText = proto.String(matched)
	}
	resp, err := m.client.SendMessage(ctx, jid, &waE2E.Message{ExtendedTextMessage: ext})
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim pesan: %w", err)
	}
	replyTo := ""
	if reply != nil {
		replyTo = reply.MessageID
	}
	m.recordSent(to, jid.String(), "text", content, replyTo, "", string(resp.ID), resp.Timestamp)
	out := map[string]any{
		"to":        jid.String(),
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
		"preview": map[string]string{
			"title":        title,
			"description":  desc,
			"matched_text": matched,
			"url":          urlStr,
		},
	}
	if reply != nil && reply.MessageID != "" {
		out["reply_to"] = reply.MessageID
	}
	return out, nil
}
