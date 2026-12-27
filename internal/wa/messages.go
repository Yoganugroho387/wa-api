// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// SendText mengirim pesan teks ke nomor/JID tujuan (termasuk JID grup ...@g.us).
// reply opsional untuk membalas (quote) pesan tertentu.
func (m *Manager) SendText(ctx context.Context, to, text string, reply *ReplyInfo) (map[string]any, error) {
	return m.sendText(ctx, to, text, reply, "", 0)
}

// sendText adalah implementasi SendText dengan batchID opsional untuk riwayat bulk
// dan pendingSeq (seq baris antrean yang sudah ada di database; 0 = insert baris baru).
func (m *Manager) sendText(ctx context.Context, to, text string, reply *ReplyInfo, batchID string, pendingSeq int64) (map[string]any, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("pesan (message) wajib diisi")
	}
	return m.sendTextContent(ctx, to, m.applyWatermark(text), reply, batchID, pendingSeq)
}

// sendTextContent mengirim teks yang sudah final (watermark sudah diterapkan atau
// konten yang dimuat ulang dari database antrean).
func (m *Manager) sendTextContent(ctx context.Context, to, content string, reply *ReplyInfo, batchID string, pendingSeq int64) (map[string]any, error) {
	jid, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	msg := &waE2E.Message{Conversation: proto.String(content)}
	if ci := reply.contextInfo(); ci != nil {
		msg = &waE2E.Message{
			ExtendedTextMessage: &waE2E.ExtendedTextMessage{
				Text:        proto.String(content),
				ContextInfo: ci,
			},
		}
	}
	resp, err := m.client.SendMessage(ctx, jid, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim pesan: %w", err)
	}
	replyTo := ""
	if reply != nil {
		replyTo = reply.MessageID
	}
	if pendingSeq > 0 {
		// Baris antrean sudah ada (status pending): cukup update, jangan insert ganda.
		m.markMessageSent(pendingSeq, string(resp.ID), jid.String(), "")
	} else {
		m.recordSent(to, jid.String(), "text", content, replyTo, batchID, string(resp.ID), resp.Timestamp)
	}
	out := map[string]any{
		"to":        jid.String(),
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}
	if reply != nil && reply.MessageID != "" {
		out["reply_to"] = reply.MessageID
	}
	return out, nil
}

// BulkItem adalah satu tujuan pada pengiriman massal.
// Bila Type diisi (image/video/audio/document) item dikirim sebagai media
// memakai URL/Base64/Caption/Filename/MimeType; selain itu dikirim sebagai teks.
// ReplyTo/ReplyText/ReplyParticipant opsional untuk membalas pesan per item.
type BulkItem struct {
	To               string `json:"to"`
	Message          string `json:"message"`
	ReplyTo          string `json:"reply_to,omitempty"`
	ReplyText        string `json:"reply_text,omitempty"`
	ReplyParticipant string `json:"reply_participant,omitempty"`

	// Media per item (opsional)
	Type     string `json:"type,omitempty"` // image | video | audio | document
	URL      string `json:"url,omitempty"`
	Base64   string `json:"base64,omitempty"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
}

// replyInfoFromItem membangun ReplyInfo dari field reply pada BulkItem.
func bulkItemReply(it BulkItem) *ReplyInfo {
	id := strings.TrimSpace(it.ReplyTo)
	if id == "" {
		return nil
	}
	return &ReplyInfo{
		MessageID:   id,
		Text:        it.ReplyText,
		Participant: strings.TrimSpace(it.ReplyParticipant),
	}
}

// validateBulkItem memeriksa input satu item sebelum pengiriman.
func validateBulkItem(it BulkItem) (string, error) {
	if strings.TrimSpace(it.To) == "" {
		return "", errors.New("tujuan (to) wajib diisi")
	}
	if strings.TrimSpace(it.Type) != "" {
		mediaType, err := normalizeMediaType(it.Type)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(it.URL) == "" && strings.TrimSpace(it.Base64) == "" {
			return "", errors.New("url atau base64 wajib diisi untuk item media")
		}
		return mediaType, nil
	}
	if strings.TrimSpace(it.Message) == "" && strings.TrimSpace(it.Caption) == "" {
		return "", errors.New("message wajib diisi")
	}
	return "text", nil
}

// SendBulk mengirim pesan ke banyak tujuan satu per satu dengan jeda.
// Mendukung pesan teks dan media (image/video/audio/document) serta reply per item.
// Jumlah maksimal 100 tujuan per request. Kegagalan satu tujuan tidak menghentikan yang lain.
func (m *Manager) SendBulk(ctx context.Context, items []BulkItem, delay time.Duration) (map[string]any, error) {
	if len(items) == 0 {
		return nil, errors.New("daftar tujuan (to) wajib diisi minimal satu")
	}
	if len(items) > 100 {
		return nil, errors.New("maksimal 100 tujuan per request")
	}
	// Validasi seluruh item lebih dulu agar error input muncul sebelum cek koneksi.
	typesPerItem := make([]string, len(items))
	for i, it := range items {
		typ, err := validateBulkItem(it)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		typesPerItem[i] = typ
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if delay < 0 {
		delay = 0
	}

	batchID := newBatchID()
	results := make([]map[string]any, 0, len(items))
	sent, failed := 0, 0
	for i, it := range items {
		if i > 0 && delay > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}
		itemCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
		var (
			res map[string]any
			err error
		)
		if typesPerItem[i] == "text" {
			res, err = m.sendText(itemCtx, it.To, it.Message, bulkItemReply(it), batchID, 0)
		} else {
			res, err = m.sendMedia(itemCtx, MediaInput{
				To:       it.To,
				Type:     typesPerItem[i],
				URL:      it.URL,
				Base64:   it.Base64,
				Caption:  it.Caption,
				Filename: it.Filename,
				MimeType: it.MimeType,
				Reply:    bulkItemReply(it),
			}, batchID)
		}
		cancel()

		entry := map[string]any{"to": it.To, "type": typesPerItem[i]}
		if err != nil {
			failed++
			entry["ok"] = false
			entry["error"] = err.Error()
			content := it.Message
			if typesPerItem[i] != "text" {
				content = it.Caption
			}
			replyTo := ""
			if r := bulkItemReply(it); r != nil {
				replyTo = r.MessageID
			}
			m.recordFailed(it.To, "", typesPerItem[i], m.applyWatermark(content), replyTo, batchID, err.Error())
		} else {
			sent++
			entry["ok"] = true
			entry["jid"] = res["to"]
			entry["id"] = res["id"]
		}
		results = append(results, entry)
	}
	return map[string]any{
		"total":    len(items),
		"sent":     sent,
		"failed":   failed,
		"batch_id": batchID,
		"results":  results,
	}, nil
}

// CheckNumbers mengecek apakah nomor-nomor terdaftar di WhatsApp.
func (m *Manager) CheckNumbers(ctx context.Context, phones []string) ([]map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if len(phones) == 0 {
		return nil, errors.New("phones wajib diisi minimal satu nomor")
	}
	res, err := m.client.IsOnWhatsApp(ctx, phones)
	if err != nil {
		return nil, fmt.Errorf("gagal mengecek nomor: %w", err)
	}
	out := make([]map[string]any, 0, len(res))
	for _, r := range res {
		out = append(out, map[string]any{
			"query":          r.Query,
			"jid":            r.JID.String(),
			"is_on_whatsapp": r.IsIn,
		})
	}
	return out, nil
}

// GetGroups mengembalikan daftar grup yang diikuti.
func (m *Manager) GetGroups(ctx context.Context) ([]map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	groups, err := m.client.GetJoinedGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil grup: %w", err)
	}
	out := make([]map[string]any, 0, len(groups))
	for _, g := range groups {
		out = append(out, map[string]any{
			"jid":               g.JID.String(),
			"name":              g.Name,
			"topic":             g.Topic,
			"participant_count": len(g.Participants),
			"is_locked":         g.IsLocked,
			"is_announce":       g.IsAnnounce,
		})
	}
	return out, nil
}

// GetProfilePicture mengambil URL foto profil user/group.
func (m *Manager) GetProfilePicture(ctx context.Context, jidStr string, preview bool) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	jid, err := parseJID(jidStr)
	if err != nil {
		return nil, err
	}
	pic, err := m.client.GetProfilePictureInfo(ctx, jid, &whatsmeow.GetProfilePictureParams{Preview: preview})
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil foto profil: %w", err)
	}
	if pic == nil {
		return map[string]any{"jid": jid.String(), "url": "", "id": ""}, nil
	}
	return map[string]any{
		"jid": jid.String(),
		"url": pic.URL,
		"id":  pic.ID,
	}, nil
}

// GetUserInfo mengambil info user (status, picture id, devices, lid).
func (m *Manager) GetUserInfo(ctx context.Context, jidStr string) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	jid, err := parseJID(jidStr)
	if err != nil {
		return nil, err
	}
	info, err := m.client.GetUserInfo(ctx, []types.JID{jid})
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil info user: %w", err)
	}
	u, ok := info[jid]
	if !ok {
		return map[string]any{"jid": jid.String(), "found": false}, nil
	}
	return map[string]any{
		"jid":          jid.String(),
		"found":        true,
		"status":       u.Status,
		"picture_id":   u.PictureID,
		"lid":          u.LID.String(),
		"device_count": len(u.Devices),
	}, nil
}
