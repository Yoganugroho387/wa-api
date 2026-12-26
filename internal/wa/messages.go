package wa

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// SendText mengirim pesan teks ke nomor/JID tujuan.
func (m *Manager) SendText(ctx context.Context, to, text string) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if text == "" {
		return nil, errors.New("pesan (message) wajib diisi")
	}
	jid, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	resp, err := m.client.SendMessage(ctx, jid, &waE2E.Message{
		Conversation: proto.String(text),
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim pesan: %w", err)
	}
	return map[string]any{
		"to":        jid.String(),
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// SendImage mengunduh gambar dari URL, mengunggahnya ke WhatsApp, lalu mengirimnya.
func (m *Manager) SendImage(ctx context.Context, to, imageURL, caption string) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if imageURL == "" {
		return nil, errors.New("url gambar (image_url) wajib diisi")
	}
	jid, err := parseJID(to)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("url gambar tidak valid: %w", err)
	}
	httpRes, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunduh gambar: %w", err)
	}
	defer httpRes.Body.Close()
	if httpRes.StatusCode >= 400 {
		return nil, fmt.Errorf("gagal mengunduh gambar: status %d", httpRes.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(httpRes.Body, 16<<20))
	if err != nil {
		return nil, fmt.Errorf("gagal membaca gambar: %w", err)
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("file bukan gambar yang didukung (jpg/png/gif/webp): %w", err)
	}
	mime := httpRes.Header.Get("Content-Type")
	if mime == "" {
		mime = http.DetectContentType(data)
	}

	uploaded, err := m.client.Upload(ctx, data, whatsmeow.MediaImage)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunggah gambar: %w", err)
	}

	msg := &waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String(mime),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(data))),
			Height:        proto.Uint32(uint32(cfg.Height)),
			Width:         proto.Uint32(uint32(cfg.Width)),
		},
	}
	resp, err := m.client.SendMessage(ctx, jid, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim gambar: %w", err)
	}
	return map[string]any{
		"to":        jid.String(),
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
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
