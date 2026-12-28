// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// ErrInboxNotFound dikembalikan bila pesan masuk tidak ditemukan di tabel inbox_messages.
var ErrInboxNotFound = errors.New("pesan masuk tidak ditemukan")

// InboxMessage adalah satu baris pesan masuk yang disimpan di tabel inbox_messages.
// Proto berisi protobuf waE2E.Message terenkripsi base64 (untuk unduh media belakangan).
type InboxMessage struct {
	Seq         int64  `json:"seq"`
	MessageID   string `json:"message_id"`
	Chat        string `json:"chat"`
	Sender      string `json:"sender"`
	SenderAlt   string `json:"sender_alt,omitempty"`
	PushName    string `json:"push_name,omitempty"`
	Timestamp   string `json:"timestamp,omitempty"`
	IsGroup     bool   `json:"is_group"`
	IsFromMe    bool   `json:"is_from_me"`
	MessageType string `json:"message_type"`
	Text        string `json:"text,omitempty"`
	Caption     string `json:"caption,omitempty"`
	Filename    string `json:"filename,omitempty"`
	MimeType    string `json:"mime_type,omitempty"`
	CreatedAt   string `json:"created_at"`
	Proto       string `json:"proto,omitempty"` // base64 protobuf waE2E.Message (hanya detail)
}

// inboxRow adalah baris mentah inbox termasuk proto biner.
type inboxRow struct {
	InboxMessage
	proto []byte
}

// insertInbox menyimpan pesan masuk ke tabel inbox_messages dan mengembalikan seq-nya.
func (m *Manager) insertInbox(msg InboxMessage, raw *waE2E.Message) (int64, error) {
	if m.db == nil {
		return 0, errors.New("database belum terbuka")
	}
	now := time.Now().Format(time.RFC3339)
	if msg.CreatedAt == "" {
		msg.CreatedAt = now
	}
	var protoBlob []byte
	if raw != nil {
		if b, err := proto.Marshal(raw); err == nil {
			protoBlob = b
		}
	}
	groupFlag := 0
	if msg.IsGroup {
		groupFlag = 1
	}
	fromMeFlag := 0
	if msg.IsFromMe {
		fromMeFlag = 1
	}
	res, err := m.db.Exec(`INSERT INTO inbox_messages
(message_id, chat, sender, sender_alt, push_name, timestamp, is_group, is_from_me, message_type, text, caption, filename, mime_type, proto, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		msg.MessageID, msg.Chat, msg.Sender, msg.SenderAlt, msg.PushName, msg.Timestamp, groupFlag, fromMeFlag,
		msg.MessageType, msg.Text, msg.Caption, msg.Filename, msg.MimeType, protoBlob, msg.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListInboxMessage mengembalikan pesan masuk terbaru (terbaru dulu) beserta total.
// Filter opsional: chat (JID/nomor), message_type, q (pencarian teks/caption/filename).
func (m *Manager) ListInboxMessages(limit, offset int, chat, msgType, q string) ([]InboxMessage, int) {
	if m.db == nil {
		return []InboxMessage{}, 0
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}

	where := []string{"1=1"}
	args := []any{}
	if c := strings.TrimSpace(chat); c != "" {
		jid := c
		if !strings.Contains(jid, "@") {
			jid += "@s.whatsapp.net"
		}
		where = append(where, "(chat = ? OR sender = ?)")
		args = append(args, c, jid)
	}
	if t := strings.TrimSpace(msgType); t != "" {
		where = append(where, "message_type = ?")
		args = append(args, strings.ToLower(t))
	}
	if kw := strings.TrimSpace(q); kw != "" {
		like := "%" + kw + "%"
		where = append(where, "(text LIKE ? OR caption LIKE ? OR filename LIKE ? OR push_name LIKE ?)")
		args = append(args, like, like, like, like)
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := m.db.QueryRow("SELECT COUNT(*) FROM inbox_messages WHERE "+cond, args...).Scan(&total); err != nil {
		m.log.Errorf("gagal menghitung pesan masuk: %v", err)
		return []InboxMessage{}, 0
	}

	query := "SELECT seq, message_id, chat, sender, sender_alt, push_name, timestamp, is_group, is_from_me, message_type, text, caption, filename, mime_type, created_at FROM inbox_messages WHERE " + cond + " ORDER BY seq DESC LIMIT ? OFFSET ?"
	qArgs := append(append([]any{}, args...), limit, offset)
	rows, err := m.db.Query(query, qArgs...)
	if err != nil {
		m.log.Errorf("gagal membaca pesan masuk: %v", err)
		return []InboxMessage{}, total
	}
	defer rows.Close()

	out := make([]InboxMessage, 0, limit)
	for rows.Next() {
		var msg InboxMessage
		var isGroup, isFromMe int
		if err := rows.Scan(&msg.Seq, &msg.MessageID, &msg.Chat, &msg.Sender, &msg.SenderAlt, &msg.PushName, &msg.Timestamp,
			&isGroup, &isFromMe, &msg.MessageType, &msg.Text, &msg.Caption, &msg.Filename, &msg.MimeType, &msg.CreatedAt); err != nil {
			m.log.Errorf("gagal scan pesan masuk: %v", err)
			continue
		}
		msg.IsGroup = isGroup != 0
		msg.IsFromMe = isFromMe != 0
		out = append(out, msg)
	}
	return out, total
}

// getInboxRow mencari satu pesan masuk berdasarkan message_id atau seq.
func (m *Manager) getInboxRow(id string) (*inboxRow, bool) {
	if m.db == nil {
		return nil, false
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, false
	}
	scan := func(row *sql.Row) (*inboxRow, error) {
		var r inboxRow
		var isGroup, isFromMe int
		err := row.Scan(&r.Seq, &r.MessageID, &r.Chat, &r.Sender, &r.SenderAlt, &r.PushName, &r.Timestamp,
			&isGroup, &isFromMe, &r.MessageType, &r.Text, &r.Caption, &r.Filename, &r.MimeType, &r.proto, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		r.IsGroup = isGroup != 0
		r.IsFromMe = isFromMe != 0
		return &r, nil
	}
	cols := `seq, message_id, chat, sender, sender_alt, push_name, timestamp, is_group, is_from_me, message_type, text, caption, filename, mime_type, proto, created_at`
	r, err := scan(m.db.QueryRow(`SELECT `+cols+` FROM inbox_messages WHERE message_id = ? ORDER BY seq DESC LIMIT 1`, id))
	if err == nil {
		return r, true
	}
	var seq int64
	if _, scanErr := fmt.Sscanf(id, "%d", &seq); scanErr == nil {
		r, err = scan(m.db.QueryRow(`SELECT `+cols+` FROM inbox_messages WHERE seq = ?`, seq))
		if err == nil {
			return r, true
		}
	}
	return nil, false
}

// GetInboxMessage mengembalikan detail satu pesan masuk (dengan proto base64).
func (m *Manager) GetInboxMessage(id string) (*InboxMessage, bool) {
	row, found := m.getInboxRow(id)
	if !found {
		return nil, false
	}
	msg := row.InboxMessage
	if len(row.proto) > 0 {
		msg.Proto = base64.StdEncoding.EncodeToString(row.proto)
	}
	return &msg, true
}

// deleteInbox menghapus satu pesan masuk berdasarkan seq.
func (m *Manager) deleteInbox(seq int64) bool {
	if m.db == nil || seq <= 0 {
		return false
	}
	res, err := m.db.Exec(`DELETE FROM inbox_messages WHERE seq = ?`, seq)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// DeleteInboxMessage menghapus satu pesan masuk (by message_id atau seq).
func (m *Manager) DeleteInboxMessage(id string) bool {
	row, found := m.getInboxRow(id)
	if !found {
		return false
	}
	return m.deleteInbox(row.Seq)
}

// inboxMessageProto mengembalikan protobuf waE2E.Message dari baris inbox.
func (row *inboxRow) messageProto() (*waE2E.Message, error) {
	if len(row.proto) == 0 {
		return nil, errors.New("protobuf pesan tidak tersimpan")
	}
	var msg waE2E.Message
	if err := proto.Unmarshal(row.proto, &msg); err != nil {
		return nil, fmt.Errorf("gagal membaca protobuf pesan: %w", err)
	}
	return &msg, nil
}

// InboxDownloadInput adalah parameter unduh media dari pesan masuk.
type InboxDownloadInput struct {
	ID        string // message_id atau seq pesan masuk
	Type      string // opsional: image/video/audio/document/sticker (kosong = deteksi otomatis)
	ToFile    bool
	Path      string
	Thumbnail bool
}

// DownloadInboxMedia mengunduh media dari pesan masuk yang tersimpan.
// Bila Type kosong, tipe media dideteksi dari protobuf pesan.
// Hasil berisi base64 media (kecuali ToFile=true, berisi path file).
func (m *Manager) DownloadInboxMedia(ctx context.Context, in InboxDownloadInput) (map[string]any, error) {
	id := strings.TrimSpace(in.ID)
	if id == "" {
		return nil, errors.New("id pesan masuk wajib diisi")
	}
	row, found := m.getInboxRow(id)
	if !found {
		return nil, ErrInboxNotFound
	}
	msg, err := row.messageProto()
	if err != nil {
		return nil, err
	}
	mediaKind := normalizeInboxMediaType(in.Type)
	if mediaKind == "" {
		mediaKind = detectInboxMediaType(msg)
	}
	if mediaKind == "sticker" {
		mediaKind = "image"
	}
	if mediaKind == "" {
		return nil, errors.New("pesan ini tidak memiliki media yang bisa diunduh")
	}
	var target whatsmeow.DownloadableMessage
	switch mediaKind {
	case "image":
		switch {
		case msg.GetImageMessage() != nil:
			target = msg.GetImageMessage()
		case msg.GetStickerMessage() != nil:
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
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}

	var data []byte
	if in.ToFile && strings.TrimSpace(in.Path) != "" {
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
			"id":         row.MessageID,
			"seq":        row.Seq,
			"media_type": mediaKind,
			"file_path":  strings.TrimSpace(in.Path),
		}, nil
	}
	data, err = m.client.Download(ctx, target)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunduh media: %w", err)
	}
	return map[string]any{
		"id":         row.MessageID,
		"seq":        row.Seq,
		"media_type": mediaKind,
		"mimetype":   row.MimeType,
		"filename":   row.Filename,
		"size":       len(data),
		"base64":     base64.StdEncoding.EncodeToString(data),
	}, nil
}

// normalizeInboxMediaType menormalkan tipe media khusus inbox (termasuk sticker).
func normalizeInboxMediaType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "":
		return ""
	case "image", "gambar", "foto":
		return "image"
	case "video":
		return "video"
	case "audio", "voice", "ptt":
		return "audio"
	case "document", "doc", "dokumen", "file":
		return "document"
	case "sticker", "stiker":
		return "sticker"
	default:
		return ""
	}
}

// detectInboxMediaType menebak jenis media dari protobuf pesan masuk.
func detectInboxMediaType(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	switch {
	case msg.GetImageMessage() != nil:
		return "image"
	case msg.GetStickerMessage() != nil:
		return "sticker"
	case msg.GetVideoMessage() != nil:
		return "video"
	case msg.GetAudioMessage() != nil:
		return "audio"
	case msg.GetDocumentMessage() != nil:
		return "document"
	}
	return ""
}
