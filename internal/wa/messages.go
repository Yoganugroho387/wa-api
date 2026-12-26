// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// SendText mengirim pesan teks ke nomor/JID tujuan (termasuk JID grup ...@g.us).
// reply opsional untuk membalas (quote) pesan tertentu.
func (m *Manager) SendText(ctx context.Context, to, text string, reply *ReplyInfo) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if text == "" {
		return nil, errors.New("pesan (message) wajib diisi")
	}
	text = m.applyWatermark(text)
	jid, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	msg := &waE2E.Message{Conversation: proto.String(text)}
	if ci := reply.contextInfo(); ci != nil {
		msg = &waE2E.Message{
			ExtendedTextMessage: &waE2E.ExtendedTextMessage{
				Text:        proto.String(text),
				ContextInfo: ci,
			},
		}
	}
	resp, err := m.client.SendMessage(ctx, jid, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim pesan: %w", err)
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
type BulkItem struct {
	To      string `json:"to"`
	Message string `json:"message"`
}

// SendBulk mengirim pesan teks ke banyak tujuan satu per satu dengan jeda.
// Jumlah maksimal 100 tujuan per request. Kegagalan satu tujuan tidak menghentikan yang lain.
func (m *Manager) SendBulk(ctx context.Context, items []BulkItem, delay time.Duration) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if len(items) == 0 {
		return nil, errors.New("daftar tujuan (to) wajib diisi minimal satu")
	}
	if len(items) > 100 {
		return nil, errors.New("maksimal 100 tujuan per request")
	}
	if delay < 0 {
		delay = 0
	}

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
		itemCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		res, err := m.SendText(itemCtx, it.To, it.Message, nil)
		cancel()

		entry := map[string]any{"to": it.To}
		if err != nil {
			failed++
			entry["ok"] = false
			entry["error"] = err.Error()
		} else {
			sent++
			entry["ok"] = true
			entry["jid"] = res["to"]
			entry["id"] = res["id"]
		}
		results = append(results, entry)
	}
	return map[string]any{
		"total":   len(items),
		"sent":    sent,
		"failed":  failed,
		"results": results,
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
