// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// SendSticker mengirim stiker (webp) dari URL atau base64.
// Bila width/height kosong, dimensi dibaca dari data webp.
func (m *Manager) SendSticker(ctx context.Context, in MediaInput) (map[string]any, error) {
	jid, err := parseJID(in.To)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.URL) == "" && strings.TrimSpace(in.Base64) == "" {
		return nil, errors.New("url atau base64 wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	payload, err := loadMedia(ctx, in.URL, in.Base64, in.Filename, in.MimeType, false)
	if err != nil {
		return nil, err
	}
	mime := payload.mime
	if mime == "" {
		mime = "image/webp"
	}
	width, height := webpDimensions(payload.data)
	if width == 0 || height == 0 {
		width, height = 512, 512
	}
	uploaded, err := m.client.Upload(ctx, payload.data, whatsmeow.MediaImage)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunggah stiker: %w", err)
	}
	st := &waE2E.StickerMessage{
		URL:           proto.String(uploaded.URL),
		DirectPath:    proto.String(uploaded.DirectPath),
		MediaKey:      uploaded.MediaKey,
		Mimetype:      proto.String(mime),
		FileEncSHA256: uploaded.FileEncSHA256,
		FileSHA256:    uploaded.FileSHA256,
		FileLength:    proto.Uint64(uint64(len(payload.data))),
		Height:        proto.Uint32(uint32(height)),
		Width:         proto.Uint32(uint32(width)),
		IsAnimated:    proto.Bool(strings.EqualFold(mime, "image/gif")),
		ContextInfo:   in.Reply.contextInfo(),
	}
	resp, err := m.client.SendMessage(ctx, jid, &waE2E.Message{StickerMessage: st})
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim stiker: %w", err)
	}
	replyTo := ""
	if in.Reply != nil {
		replyTo = in.Reply.MessageID
	}
	m.recordSent(in.To, jid.String(), "sticker", "", replyTo, "", string(resp.ID), resp.Timestamp)
	out := map[string]any{
		"to":        jid.String(),
		"type":      "sticker",
		"width":     width,
		"height":    height,
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}
	if replyTo != "" {
		out["reply_to"] = replyTo
	}
	return out, nil
}

// webpDimensions membaca lebar/tinggi dari header file WebP (VP8/VP8L/VP8X).
// Mengembalikan 0,0 bila bukan WebP yang valid.
func webpDimensions(data []byte) (int, int) {
	if len(data) < 30 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0
	}
	chunk := string(data[12:16])
	switch chunk {
	case "VP8 ":
		// Frame tag 3 bytes, start code 9D 01 2A, lalu 2 bytes width, 2 bytes height (14 bit).
		if len(data) < 30 {
			return 0, 0
		}
		w := int(data[26]) | int(data[27]&0x3F)<<8
		h := int(data[28]) | int(data[29]&0x3F)<<8
		return w, h
	case "VP8L":
		if len(data) < 25 || data[20] != 0x2f {
			return 0, 0
		}
		bits := uint32(data[21]) | uint32(data[22])<<8 | uint32(data[23])<<16 | uint32(data[24])<<24
		w := int(bits&0x3FFF) + 1
		h := int((bits>>14)&0x3FFF) + 1
		return w, h
	case "VP8X":
		if len(data) < 30 {
			return 0, 0
		}
		w := int(uint32(data[24])|uint32(data[25])<<8|uint32(data[26])<<16) + 1
		h := int(uint32(data[27])|uint32(data[28])<<8|uint32(data[29])<<16) + 1
		return w, h
	}
	return 0, 0
}

// hashPollOption menghitung SHA-256 (hex) dari nama opsi poll, sesuai format
// hash yang dipakai whatsmeow pada PollVoteMessage.SelectedOptions.
func hashPollOption(option string) string {
	sum := sha256.Sum256([]byte(option))
	return hex.EncodeToString(sum[:])
}

// PollInput adalah parameter pembuatan poll.
type PollInput struct {
	To              string
	Name            string
	Options         []string
	SelectableCount int // 0 = default 1
	Reply           *ReplyInfo
}

// SendPoll mengirim pesan poll ke chat.
func (m *Manager) SendPoll(ctx context.Context, in PollInput) (map[string]any, error) {
	chat, err := parseJID(in.To)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("name (pertanyaan poll) wajib diisi")
	}
	opts := make([]string, 0, len(in.Options))
	for _, o := range in.Options {
		o = strings.TrimSpace(o)
		if o != "" {
			opts = append(opts, o)
		}
	}
	if len(opts) < 2 {
		return nil, errors.New("options wajib diisi minimal 2 opsi")
	}
	selectable := in.SelectableCount
	if selectable <= 0 {
		selectable = 1
	}
	if selectable > len(opts) {
		return nil, fmt.Errorf("selectable_count maksimal %d (jumlah opsi)", len(opts))
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	msg := m.client.BuildPollCreation(name, opts, selectable)
	if ci := in.Reply.contextInfo(); ci != nil {
		if msg.PollCreationMessage != nil {
			msg.PollCreationMessage.ContextInfo = ci
		}
	}
	resp, err := m.client.SendMessage(ctx, chat, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim poll: %w", err)
	}
	replyTo := ""
	if in.Reply != nil {
		replyTo = in.Reply.MessageID
	}
	m.recordSent(in.To, chat.String(), "poll", name, replyTo, "", string(resp.ID), resp.Timestamp)
	out := map[string]any{
		"to":               chat.String(),
		"type":             "poll",
		"name":             name,
		"options":          opts,
		"selectable_count": selectable,
		"id":               resp.ID,
		"timestamp":        resp.Timestamp.Format(time.RFC3339),
	}
	if replyTo != "" {
		out["reply_to"] = replyTo
	}
	return out, nil
}

// SendPollVote mengirim suara poll untuk pesan poll tertentu.
// pollSender = JID pembuat poll (opsional; default = tujuan/chat).
// pollTimestamp = waktu pesan poll (RFC3339) bila tahu.
func (m *Manager) SendPollVote(ctx context.Context, to, pollID, pollSender string, options []string, timestamp time.Time) (map[string]any, error) {
	to = strings.TrimSpace(to)
	pollID = strings.TrimSpace(pollID)
	if to == "" {
		return nil, errors.New("tujuan (to) wajib diisi")
	}
	if pollID == "" {
		return nil, errors.New("poll_id wajib diisi")
	}
	opts := make([]string, 0, len(options))
	for _, o := range options {
		o = strings.TrimSpace(o)
		if o != "" {
			opts = append(opts, o)
		}
	}
	if len(opts) == 0 {
		return nil, errors.New("options (pilihan) wajib diisi minimal satu")
	}
	chat, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	sender := chat
	if s := strings.TrimSpace(pollSender); s != "" {
		sender, err = parseJID(s)
		if err != nil {
			return nil, fmt.Errorf("poll_sender tidak valid: %w", err)
		}
	}
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	pollInfo := &types.MessageInfo{
		MessageSource: types.MessageSource{
			Chat:     chat,
			Sender:   sender,
			IsGroup:  chat.Server == types.GroupServer,
			IsFromMe: false,
		},
		ID:        types.MessageID(pollID),
		Timestamp: timestamp,
	}
	msg, err := m.client.BuildPollVote(ctx, pollInfo, opts)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat suara poll: %w", err)
	}
	resp, err := m.client.SendMessage(ctx, chat, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim suara poll: %w", err)
	}
	return map[string]any{
		"to":        chat.String(),
		"poll_id":   pollID,
		"options":   opts,
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// SetDisappearingTimer mengatur timer pesan sementara untuk satu chat.
// timer format: "0"/"off" (matikan), "1d"/"7d"/"90d"/"24h"/"3600s" dst.
// Kosong = default 7 hari.
func (m *Manager) SetDisappearingTimer(ctx context.Context, chatJID, timer string) (map[string]any, error) {
	chat, err := parseJID(chatJID)
	if err != nil {
		return nil, err
	}
	dur, ok := ParseDisappearingDuration(timer)
	if !ok {
		return nil, fmt.Errorf("timer tidak valid: %s (pakai 0/off, 1d, 7d, 90d, 24h, 3600s)", timer)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	now := time.Now()
	if err := m.client.SetDisappearingTimer(ctx, chat, dur, now); err != nil {
		return nil, fmt.Errorf("gagal mengatur pesan sementara: %w", err)
	}
	return map[string]any{
		"chat":    chat.String(),
		"timer":   timer,
		"seconds": int64(dur.Seconds()),
		"enabled": dur > 0,
	}, nil
}

// SetDefaultDisappearingTimer mengatur timer pesan sementara default akun.
func (m *Manager) SetDefaultDisappearingTimer(ctx context.Context, timer string) (map[string]any, error) {
	dur, ok := ParseDisappearingDuration(timer)
	if !ok {
		return nil, fmt.Errorf("timer tidak valid: %s (pakai 0/off, 1d, 7d, 90d, 24h, 3600s)", timer)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetDefaultDisappearingTimer(ctx, dur); err != nil {
		return nil, fmt.Errorf("gagal mengatur pesan sementara default: %w", err)
	}
	return map[string]any{
		"timer":   timer,
		"seconds": int64(dur.Seconds()),
		"enabled": dur > 0,
	}, nil
}

// ParseDisappearingDuration meniru whatsmeow.ParseDisappearingTimerString
// dengan pesan default 7 hari bila kosong.
func ParseDisappearingDuration(timer string) (time.Duration, bool) {
	timer = strings.TrimSpace(timer)
	if timer == "" {
		return 7 * 24 * time.Hour, true
	}
	lower := strings.ToLower(timer)
	switch lower {
	case "off", "0":
		return 0, true
	}
	if d, ok := whatsmeow.ParseDisappearingTimerString(lower); ok {
		return d, true
	}
	return 0, false
}

// ForwardMessage meneruskan pesan lama (teks/media) ke tujuan lain berdasarkan
// riwayat pesan keluar yang tersimpan atau data yang diberikan.
func (m *Manager) ForwardMessage(ctx context.Context, to, text string, reply *ReplyInfo) (map[string]any, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("pesan (message) wajib diisi")
	}
	return m.SendText(ctx, to, text, reply)
}

// SendMediaFromFile mengirim media dari file lokal di server.
func (m *Manager) SendMediaFromFile(ctx context.Context, to, mediaType, filePath, caption, filename, mimeType string, reply *ReplyInfo) (map[string]any, error) {
	// validasi tipe lebih dulu
	normalized, err := normalizeMediaType(mediaType)
	if err != nil {
		return nil, err
	}
	if _, err := parseJID(to); err != nil {
		return nil, err
	}
	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		return nil, errors.New("file wajib diisi (path file di server)")
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca file: %w", err)
	}
	if len(data) == 0 {
		return nil, errors.New("file kosong")
	}
	if len(data) > maxMediaSize {
		return nil, fmt.Errorf("ukuran media melebihi batas %d MB", maxMediaSize>>20)
	}
	if strings.TrimSpace(filename) == "" {
		filename = filepath.Base(filePath)
	}
	return m.SendMedia(ctx, MediaInput{
		To:       to,
		Type:     normalized,
		Base64:   base64.StdEncoding.EncodeToString(data),
		Caption:  caption,
		Filename: filename,
		MimeType: mimeType,
		Reply:    reply,
	})
}
