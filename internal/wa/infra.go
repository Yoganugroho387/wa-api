// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// ProxyOptions mengatur opsi proxy whatsmeow.
type ProxyOptions struct {
	NoWebsocket bool
	OnlyLogin   bool
	NoMedia     bool
}

// SetProxy mengatur alamat proxy untuk koneksi WhatsApp. Harus dipanggil sebelum
// Connect (wajib untuk akun baru). Alamat kosong = proxy dihapus.
// Mendukung skema http, https, socks5 (mis. socks5://127.0.0.1:1080).
func (m *Manager) SetProxy(addr string, opts ProxyOptions) (map[string]any, error) {
	addr = strings.TrimSpace(addr)
	if addr != "" {
		if err := validateProxyAddress(addr); err != nil {
			return nil, err
		}
	}
	err := m.client.SetProxyAddress(addr, whatsmeow.SetProxyOptions{
		NoWebsocket: opts.NoWebsocket,
		OnlyLogin:   opts.OnlyLogin,
		NoMedia:     opts.NoMedia,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mengatur proxy: %w", err)
	}
	m.mu.Lock()
	m.proxyURL = addr
	m.mu.Unlock()
	return map[string]any{
		"proxy": addr,
		"options": map[string]any{
			"no_websocket": opts.NoWebsocket,
			"only_login":   opts.OnlyLogin,
			"no_media":     opts.NoMedia,
		},
		"applied": true,
	}, nil
}

// GetProxy mengembalikan alamat proxy yang terpasang.
func (m *Manager) GetProxy() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.proxyURL
}

// validateProxyAddress memvalidasi format alamat proxy (http/https/socks5).
func validateProxyAddress(addr string) error {
	u, err := url.Parse(addr)
	if err != nil {
		return fmt.Errorf("alamat proxy tidak valid: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" && scheme != "socks5" && scheme != "socks5h" {
		return fmt.Errorf("skema proxy tidak didukung: %q (pakai http, https, atau socks5)", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("host proxy wajib diisi (contoh: http://127.0.0.1:8080)")
	}
	return nil
}

// RequestHistorySync meminta riwayat pesan dari perangkat utama.
// info (opsional) = pesan terakhir yang diketahui; count = jumlah yang diminta (default 50).
func (m *Manager) RequestHistorySync(ctx context.Context, chatJID, messageID, senderJID string, isFromMe bool, timestamp time.Time, count int) (map[string]any, error) {
	var lastInfo *types.MessageInfo
	if strings.TrimSpace(messageID) != "" {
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
		lastInfo = &types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     chat,
				Sender:   sender,
				IsGroup:  chat.Server == types.GroupServer,
				IsFromMe: isFromMe,
			},
			ID:        types.MessageID(strings.TrimSpace(messageID)),
			Timestamp: timestamp,
		}
	}
	if count <= 0 {
		count = 50
	}
	if count > 100 {
		return nil, errors.New("count maksimal 100")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	msg := m.client.BuildHistorySyncRequest(lastInfo, count)
	resp, err := m.client.SendPeerMessage(ctx, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal meminta sinkronisasi riwayat: %w", err)
	}
	return map[string]any{
		"requested": true,
		"count":     count,
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// FetchAppState meminta sinkronisasi app state (status chat, kontak, label, dll.).
// name: critical_block | critical_unblock_low | regular_low | regular_high | regular
func (m *Manager) FetchAppState(ctx context.Context, name string, fullSync, onlyIfNotSynced bool) (map[string]any, error) {
	patchName, err := parseAppStateName(name)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.FetchAppState(ctx, patchName, fullSync, onlyIfNotSynced); err != nil {
		return nil, fmt.Errorf("gagal sinkronisasi app state: %w", err)
	}
	return map[string]any{
		"name":               string(patchName),
		"full_sync":          fullSync,
		"only_if_not_synced": onlyIfNotSynced,
		"fetched":            true,
	}, nil
}

// parseAppStateName memetakan nama patch app state.
func parseAppStateName(name string) (appstate.WAPatchName, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "regular", "reguler":
		return appstate.WAPatchRegular, nil
	case "critical_block", "critical-block", "critical_block_low":
		return appstate.WAPatchCriticalBlock, nil
	case "critical_unblock_low", "critical-unblock-low":
		return appstate.WAPatchCriticalUnblockLow, nil
	case "regular_low", "regular-low":
		return appstate.WAPatchRegularLow, nil
	case "regular_high", "regular-high":
		return appstate.WAPatchRegularHigh, nil
	}
	return "", fmt.Errorf("nama app state tidak didukung: %s (pakai critical_block/critical_unblock_low/regular_low/regular_high/regular)", name)
}

// SendAppState mengirim patch appstate langsung (level rendah).
func (m *Manager) SendAppState(ctx context.Context, patch appstate.PatchInfo) error {
	if !m.client.IsConnected() {
		return ErrNotLoggedIn
	}
	if err := m.client.SendAppState(ctx, patch); err != nil {
		return fmt.Errorf("gagal mengirim app state: %w", err)
	}
	return nil
}

// MarkNotDirty membersihkan flag dirty appstate untuk tipe tertentu.
func (m *Manager) MarkNotDirty(ctx context.Context, cleanType string, ts time.Time) (map[string]any, error) {
	cleanType = strings.TrimSpace(cleanType)
	if cleanType == "" {
		return nil, errors.New("clean_type wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.MarkNotDirty(ctx, cleanType, ts); err != nil {
		return nil, fmt.Errorf("gagal membersihkan app state dirty: %w", err)
	}
	return map[string]any{"clean_type": cleanType, "done": true}, nil
}

// FetchStickerPack mengambil paket stiker berdasarkan ID.
func (m *Manager) FetchStickerPack(ctx context.Context, packID string) (map[string]any, error) {
	packID = strings.TrimSpace(packID)
	if packID == "" {
		return nil, errors.New("pack_id wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	pack, err := m.client.FetchStickerPack(ctx, packID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil paket stiker: %w", err)
	}
	if pack == nil {
		return map[string]any{"pack_id": packID, "found": false}, nil
	}
	stickers := make([]map[string]any, 0, len(pack.Stickers))
	for _, s := range pack.Stickers {
		stickers = append(stickers, map[string]any{
			"mimetype":    s.MimeType,
			"width":       s.Width,
			"height":      s.Height,
			"file_size":   s.FileSize,
			"emojis":      s.Emojis,
			"direct_path": s.DirectPath,
		})
	}
	return map[string]any{
		"pack_id":            pack.StickerPackID,
		"name":               pack.Name,
		"publisher":          pack.Publisher,
		"description":        pack.Description,
		"file_size":          pack.FileSize,
		"image_data_hash":    pack.ImageDataHash,
		"animated":           pack.Animated,
		"lottie":             pack.Lottie,
		"tray_image_id":      pack.TrayImageID,
		"preview_image_ids":  pack.PreviewImageIDs,
		"tray_image_preview": pack.TrayImagePreview,
		"sticker_count":      len(pack.Stickers),
		"stickers":           stickers,
	}, nil
}

// SetPassive mengatur mode pasif (tidak menerima pesan, tetap tersambung).
func (m *Manager) SetPassive(ctx context.Context, passive bool) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetPassive(ctx, passive); err != nil {
		return nil, fmt.Errorf("gagal mengatur mode pasif: %w", err)
	}
	return map[string]any{"passive": passive, "done": true}, nil
}

// ResetConnection mereset koneksi (memutus lalu menyambung ulang otomatis).
func (m *Manager) ResetConnection() map[string]any {
	m.client.ResetConnection()
	m.setState("connecting", "")
	return map[string]any{"reset": true}
}

// WaitForConnection menunggu koneksi siap paling lama timeout (detik).
func (m *Manager) WaitForConnection(timeout time.Duration) bool {
	return m.client.WaitForConnection(timeout)
}

// ConnectTimeout menghubungkan dengan batas waktu tertentu.
func (m *Manager) ConnectTimeout(ctx context.Context) error {
	if m.client.Store.ID == nil {
		return ErrNotLoggedIn
	}
	if m.client.IsConnected() {
		m.setState("connected", "")
		return nil
	}
	m.setState("connecting", "")
	if err := m.client.ConnectContext(ctx); err != nil {
		m.setState("disconnected", err.Error())
		return err
	}
	return nil
}

// GetLatestVersion mengambil versi WhatsApp Web terbaru dari server (bila online).
func (m *Manager) GetLatestVersion(ctx context.Context) (map[string]any, error) {
	vc, err := whatsmeow.GetLatestVersion(ctx, &http.Client{Timeout: 15 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil versi terbaru: %w", err)
	}
	if vc == nil {
		return map[string]any{"found": false}, nil
	}
	return map[string]any{
		"found":   true,
		"version": vc.String(),
		"major":   vc[0],
		"minor":   vc[1],
		"patch":   vc[2],
	}, nil
}

// ApplyLatestVersion mengambil versi terbaru dari server lalu memasangnya ke store.
func (m *Manager) ApplyLatestVersion(ctx context.Context) (map[string]any, error) {
	vc, err := whatsmeow.GetLatestVersion(ctx, &http.Client{Timeout: 15 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil versi terbaru: %w", err)
	}
	if vc == nil {
		return nil, errors.New("versi terbaru tidak ditemukan")
	}
	store.SetWAVersion(*vc)
	return map[string]any{"version": vc.String(), "applied": true}, nil
}

// DecryptEventMessage mendekripsi pesan khusus (reaction/comment/secret encrypted)
// dari protobuf waE2E.Message base64 yang disimpan pengguna.
// msgType: reaction | comment | secret
func (m *Manager) DecryptEventMessage(ctx context.Context, chatJID, senderJID, messageID string, isFromMe bool, msgProtoBase64, msgType string) (map[string]any, error) {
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
	msgType = strings.ToLower(strings.TrimSpace(msgType))
	if msgType == "" {
		msgType = "reaction"
	}
	if msgType != "reaction" && msgType != "secret" && msgType != "secret_encrypted" && msgType != "secret_encrypted_message" &&
		msgType != "comment" && msgType != "enc_comment" {
		return nil, fmt.Errorf("type tidak didukung: %s (pakai reaction/comment/secret)", msgType)
	}
	data, _, err := decodeBase64Media(msgProtoBase64)
	if err != nil {
		return nil, fmt.Errorf("proto tidak valid: %w", err)
	}
	var inner waE2E.Message
	if err := proto.Unmarshal(data, &inner); err != nil {
		return nil, fmt.Errorf("gagal membaca protobuf pesan: %w", err)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     chat,
				Sender:   sender,
				IsGroup:  chat.Server == types.GroupServer,
				IsFromMe: isFromMe,
			},
			ID: types.MessageID(messageID),
		},
		Message:    &inner,
		RawMessage: &inner,
	}
	switch strings.ToLower(strings.TrimSpace(msgType)) {
	case "", "reaction":
		if inner.GetEncReactionMessage() == nil {
			return nil, errors.New("pesan bukan EncReactionMessage")
		}
		react, err := m.client.DecryptReaction(ctx, evt)
		if err != nil {
			return nil, fmt.Errorf("gagal mendekripsi reaction: %w", err)
		}
		return map[string]any{
			"type":          "reaction",
			"text":          react.GetText(),
			"target_id":     react.GetKey().GetID(),
			"target_sender": react.GetKey().GetParticipant(),
			"timestamp_ms":  react.GetSenderTimestampMS(),
		}, nil
	case "secret", "secret_encrypted", "secret_encrypted_message":
		if inner.GetSecretEncryptedMessage() == nil {
			return nil, errors.New("pesan bukan SecretEncryptedMessage")
		}
		dec, err := m.client.DecryptSecretEncryptedMessage(ctx, evt)
		if err != nil {
			return nil, fmt.Errorf("gagal mendekripsi pesan rahasia: %w", err)
		}
		detail := parseMessageDetailWithVote(dec, evt, nil)
		return map[string]any{
			"type":   "secret",
			"detail": detail,
		}, nil
	case "comment", "enc_comment":
		if inner.GetEncCommentMessage() == nil {
			return nil, errors.New("pesan bukan EncCommentMessage")
		}
		comment, err := m.client.DecryptComment(ctx, evt)
		if err != nil {
			return nil, fmt.Errorf("gagal mendekripsi comment: %w", err)
		}
		detail := parseMessageDetailWithVote(comment, evt, nil)
		return map[string]any{
			"type":   "comment",
			"detail": detail,
		}, nil
	default:
		return nil, fmt.Errorf("type tidak didukung: %s (pakai reaction/comment/secret)", msgType)
	}
}

// EncryptComment membuat EncCommentMessage untuk pesan root tertentu.
func (m *Manager) EncryptComment(ctx context.Context, rootChat, rootSender, rootMessageID, text string, rootIsFromMe bool) (map[string]any, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("text komentar wajib diisi")
	}
	info, err := m.rootMessageInfo(rootChat, rootSender, rootMessageID, rootIsFromMe)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	comment := &waE2E.Message{Conversation: proto.String(text)}
	enc, err := m.client.EncryptComment(ctx, info, comment)
	if err != nil {
		return nil, fmt.Errorf("gagal mengenkripsi komentar: %w", err)
	}
	resp, err := m.client.SendMessage(ctx, info.Chat, enc)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim komentar: %w", err)
	}
	return map[string]any{
		"to":        info.Chat.String(),
		"target_id": rootMessageID,
		"text":      text,
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// EncryptReaction membuat dan mengirim EncReactionMessage (reaksi terenkripsi)
// ke pesan root tertentu.
func (m *Manager) EncryptReaction(ctx context.Context, rootChat, rootSender, rootMessageID, emoji string, rootIsFromMe bool) (map[string]any, error) {
	emoji = strings.TrimSpace(emoji)
	if emoji == "" {
		return nil, errors.New("emoji reaction wajib diisi")
	}
	if len([]rune(emoji)) > 8 {
		return nil, errors.New("reaction maksimal 1 emoji")
	}
	info, err := m.rootMessageInfo(rootChat, rootSender, rootMessageID, rootIsFromMe)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	reaction := &waE2E.ReactionMessage{
		Key: &waCommon.MessageKey{
			RemoteJID:   proto.String(info.Chat.String()),
			FromMe:      proto.Bool(rootIsFromMe),
			ID:          proto.String(rootMessageID),
			Participant: proto.String(info.Sender.ToNonAD().String()),
		},
		Text:              proto.String(emoji),
		SenderTimestampMS: proto.Int64(time.Now().UnixMilli()),
	}
	enc, err := m.client.EncryptReaction(ctx, info, reaction)
	if err != nil {
		return nil, fmt.Errorf("gagal mengenkripsi reaksi: %w", err)
	}
	resp, err := m.client.SendMessage(ctx, info.Chat, &waE2E.Message{EncReactionMessage: enc})
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim reaksi: %w", err)
	}
	return map[string]any{
		"to":        info.Chat.String(),
		"target_id": rootMessageID,
		"emoji":     emoji,
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// rootMessageInfo membuat MessageInfo untuk pesan root (target komentar/reaksi).
func (m *Manager) rootMessageInfo(chatJID, senderJID, messageID string, isFromMe bool) (*types.MessageInfo, error) {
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
	return &types.MessageInfo{
		MessageSource: types.MessageSource{
			Chat:     chat,
			Sender:   sender,
			IsGroup:  chat.Server == types.GroupServer,
			IsFromMe: isFromMe,
		},
		ID:        types.MessageID(messageID),
		Timestamp: time.Now(),
	}, nil
}
