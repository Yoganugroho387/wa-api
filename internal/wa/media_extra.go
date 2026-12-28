// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// typesMessageInfo membuat MessageInfo minimal untuk permintaan media retry.
func typesMessageInfo(chat, sender types.JID, messageID string, isFromMe bool) *types.MessageInfo {
	return &types.MessageInfo{
		MessageSource: types.MessageSource{
			Chat:     chat,
			Sender:   sender,
			IsGroup:  chat.Server == types.GroupServer,
			IsFromMe: isFromMe,
		},
		ID: types.MessageID(messageID),
	}
}

// DownloadMediaInput adalah parameter unduh media masuk langsung dari
// protobuf waE2E.Message (base64) atau dari pesan tersimpan di inbox.
type DownloadMediaInput struct {
	ID          string // opsional: message_id atau seq inbox
	ProtoBase64 string // opsional: protobuf waE2E.Message (base64)
	Type        string // image/video/audio/document/sticker (kosong = deteksi)
	Thumbnail   bool   // unduh thumbnail (untuk extended text)
	ToFile      bool
	Path        string
}

// DownloadMedia mengunduh media dari pesan masuk (inbox atau proto base64).
// Menghasilkan map berisi media base64 atau path file (to_file=true).
func (m *Manager) DownloadMedia(ctx context.Context, in DownloadMediaInput) (map[string]any, error) {
	if strings.TrimSpace(in.ID) != "" {
		return m.DownloadInboxMedia(ctx, InboxDownloadInput{
			ID:        in.ID,
			Type:      in.Type,
			ToFile:    in.ToFile,
			Path:      in.Path,
			Thumbnail: in.Thumbnail,
		})
	}
	raw := strings.TrimSpace(in.ProtoBase64)
	if raw == "" {
		return nil, errors.New("id atau proto_base64 wajib diisi")
	}
	data, _, err := decodeBase64Media(raw)
	if err != nil {
		return nil, fmt.Errorf("proto_base64 tidak valid: %w", err)
	}
	var msg waE2E.Message
	if err := proto.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("gagal membaca protobuf pesan: %w", err)
	}
	if in.Thumbnail && msg.GetExtendedTextMessage() == nil {
		return nil, errors.New("pesan tidak memiliki thumbnail (hanya berlaku untuk extended text)")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if in.Thumbnail {
		thumb, err := m.client.DownloadThumbnail(ctx, msg.GetExtendedTextMessage())
		if err != nil {
			return nil, fmt.Errorf("gagal mengunduh thumbnail: %w", err)
		}
		return map[string]any{
			"media_type": "thumbnail",
			"size":       len(thumb),
			"base64":     base64.StdEncoding.EncodeToString(thumb),
		}, nil
	}
	mediaKind := normalizeInboxMediaType(in.Type)
	if mediaKind == "" {
		mediaKind = detectInboxMediaType(&msg)
	}
	if mediaKind == "sticker" {
		mediaKind = "image"
	}
	if mediaKind == "" {
		// Coba DownloadAny agar semua tipe media yang dikenali whatsmeow bisa diunduh.
		out, err := m.client.DownloadAny(ctx, &msg)
		if err != nil {
			return nil, fmt.Errorf("pesan ini tidak memiliki media yang bisa diunduh: %w", err)
		}
		return map[string]any{
			"media_type": "any",
			"size":       len(out),
			"base64":     base64.StdEncoding.EncodeToString(out),
		}, nil
	}
	var target whatsmeow.DownloadableMessage
	switch mediaKind {
	case "image":
		if msg.GetImageMessage() != nil {
			target = msg.GetImageMessage()
		} else if msg.GetStickerMessage() != nil {
			target = msg.GetStickerMessage()
		}
	case "video":
		target = msg.GetVideoMessage()
	case "audio":
		target = msg.GetAudioMessage()
	case "document":
		target = msg.GetDocumentMessage()
	}
	if target == nil {
		return nil, fmt.Errorf("pesan tidak memiliki media bertipe %s", mediaKind)
	}
	if in.ToFile && strings.TrimSpace(in.Path) != "" {
		if dir := filepath.Dir(strings.TrimSpace(in.Path)); dir != "." && dir != "" {
			_ = os.MkdirAll(dir, 0o755)
		}
		f, err := os.Create(strings.TrimSpace(in.Path))
		if err != nil {
			return nil, fmt.Errorf("gagal membuat file: %w", err)
		}
		err = m.client.DownloadToFile(ctx, target, f)
		_ = f.Close()
		if err != nil {
			return nil, fmt.Errorf("gagal mengunduh media: %w", err)
		}
		return map[string]any{
			"media_type": mediaKind,
			"file_path":  strings.TrimSpace(in.Path),
		}, nil
	}
	out, err := m.client.Download(ctx, target)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunduh media: %w", err)
	}
	return map[string]any{
		"media_type": mediaKind,
		"size":       len(out),
		"base64":     base64.StdEncoding.EncodeToString(out),
	}, nil
}

// DownloadMediaWithPath mengunduh media hanya dengan direct_path (tanpa media key lengkap).
func (m *Manager) DownloadMediaWithPath(ctx context.Context, directPath string) (map[string]any, error) {
	directPath = strings.TrimSpace(directPath)
	if directPath == "" {
		return nil, errors.New("direct_path wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	data, err := m.client.DownloadMediaWithOnlyPath(ctx, directPath)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunduh media: %w", err)
	}
	return map[string]any{
		"direct_path": directPath,
		"size":        len(data),
		"base64":      base64.StdEncoding.EncodeToString(data),
	}, nil
}

// DeleteMedia menghapus media yang sudah diunggah di server WhatsApp (bila didukung server).
// Parameter berasal dari proto pesan: media_type, direct_path, file_enc_sha256 (base64), enc_handle.
func (m *Manager) DeleteMedia(ctx context.Context, mediaType, directPath, encFileSHA256, encHandle string) (map[string]any, error) {
	kind := normalizeInboxMediaType(mediaType)
	if kind == "" {
		return nil, errors.New("media_type wajib diisi (image/video/audio/document)")
	}
	directPath = strings.TrimSpace(directPath)
	if directPath == "" {
		return nil, errors.New("direct_path wajib diisi")
	}
	hash, _, err := decodeBase64Media(encFileSHA256)
	if err != nil {
		return nil, fmt.Errorf("file_enc_sha256 tidak valid: %w", err)
	}
	var appInfo whatsmeow.MediaType
	switch kind {
	case "image", "sticker":
		appInfo = whatsmeow.MediaImage
	case "video":
		appInfo = whatsmeow.MediaVideo
	case "audio":
		appInfo = whatsmeow.MediaAudio
	default:
		appInfo = whatsmeow.MediaDocument
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.DeleteMedia(ctx, appInfo, directPath, hash, strings.TrimSpace(encHandle)); err != nil {
		return nil, fmt.Errorf("gagal menghapus media: %w", err)
	}
	return map[string]any{
		"media_type":  kind,
		"direct_path": directPath,
		"deleted":     true,
	}, nil
}

// SendMediaRetryReceipt meminta server mengirim ulang media untuk pesan tertentu.
func (m *Manager) SendMediaRetryReceipt(ctx context.Context, chatJID, senderJID, messageID string, isFromMe bool, mediaKeyBase64 string) (map[string]any, error) {
	chat, err := parseJID(chatJID)
	if err != nil {
		return nil, err
	}
	sender := chat
	if strings.TrimSpace(senderJID) != "" {
		sender, err = parseJID(senderJID)
		if err != nil {
			return nil, fmt.Errorf("sender tidak valid: %w", err)
		}
	}
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return nil, errors.New("message_id wajib diisi")
	}
	mediaKey, _, err := decodeBase64Media(mediaKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("media_key tidak valid: %w", err)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	info := typesMessageInfo(chat, sender, messageID, isFromMe)
	if err := m.client.SendMediaRetryReceipt(ctx, info, mediaKey); err != nil {
		return nil, fmt.Errorf("gagal mengirim media retry receipt: %w", err)
	}
	return map[string]any{
		"chat":       chat.String(),
		"sender":     sender.String(),
		"message_id": messageID,
		"sent":       true,
	}, nil
}
