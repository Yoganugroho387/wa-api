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

// SendReaction mengirim reaksi emoji ke pesan tertentu.
// to = chat (nomor/JID), message_id = ID pesan target, emoji = reaksi ("" = hapus reaksi).
// sender = JID pengirim pesan target (opsional; wajib diisi bila target bukan pesan sendiri di grup).
func (m *Manager) SendReaction(ctx context.Context, to, messageID, emoji, sender string) (map[string]any, error) {
	to = strings.TrimSpace(to)
	messageID = strings.TrimSpace(messageID)
	if to == "" {
		return nil, errors.New("tujuan (to) wajib diisi")
	}
	if messageID == "" {
		return nil, errors.New("message_id wajib diisi")
	}
	if len([]rune(emoji)) > 8 {
		return nil, errors.New("reaction maksimal 1 emoji")
	}
	chat, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	senderJID := types.EmptyJID
	if s := strings.TrimSpace(sender); s != "" {
		senderJID, err = parseJID(s)
		if err != nil {
			return nil, fmt.Errorf("sender tidak valid: %w", err)
		}
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	msg := m.client.BuildReaction(chat, senderJID, types.MessageID(messageID), emoji)
	resp, err := m.client.SendMessage(ctx, chat, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim reaction: %w", err)
	}
	m.recordSent(to, chat.String(), "reaction", emoji, messageID, "", string(resp.ID), resp.Timestamp)
	return map[string]any{
		"to":         chat.String(),
		"message_id": messageID,
		"reaction":   emoji,
		"id":         resp.ID,
		"timestamp":  resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// DeleteMessage menghapus (revoke) pesan yang dikirim sendiri, atau pesan orang lain
// di grup jika bot adalah admin.
func (m *Manager) DeleteMessage(ctx context.Context, to, messageID, sender string) (map[string]any, error) {
	to = strings.TrimSpace(to)
	messageID = strings.TrimSpace(messageID)
	if to == "" {
		return nil, errors.New("tujuan (to) wajib diisi")
	}
	if messageID == "" {
		return nil, errors.New("message_id wajib diisi")
	}
	chat, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	senderJID := types.EmptyJID
	if s := strings.TrimSpace(sender); s != "" {
		senderJID, err = parseJID(s)
		if err != nil {
			return nil, fmt.Errorf("sender tidak valid: %w", err)
		}
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	msg := m.client.BuildRevoke(chat, senderJID, types.MessageID(messageID))
	resp, err := m.client.SendMessage(ctx, chat, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal menghapus pesan: %w", err)
	}
	return map[string]any{
		"to":         chat.String(),
		"message_id": messageID,
		"deleted":    true,
		"id":         resp.ID,
		"timestamp":  resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// EditMessage mengubah isi pesan teks yang sudah dikirim sendiri.
func (m *Manager) EditMessage(ctx context.Context, to, messageID, text string) (map[string]any, error) {
	to = strings.TrimSpace(to)
	messageID = strings.TrimSpace(messageID)
	if to == "" {
		return nil, errors.New("tujuan (to) wajib diisi")
	}
	if messageID == "" {
		return nil, errors.New("message_id wajib diisi")
	}
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("pesan (message) wajib diisi")
	}
	chat, err := parseJID(to)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	content := m.applyWatermark(text)
	newContent := &waE2E.Message{Conversation: proto.String(content)}
	msg := m.client.BuildEdit(chat, types.MessageID(messageID), newContent)
	resp, err := m.client.SendMessage(ctx, chat, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengedit pesan: %w", err)
	}
	m.recordSent(to, chat.String(), "edit", content, messageID, "", string(resp.ID), resp.Timestamp)
	return map[string]any{
		"to":         chat.String(),
		"message_id": messageID,
		"id":         resp.ID,
		"timestamp":  resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// LocationInput adalah data untuk mengirim lokasi.
type LocationInput struct {
	To        string
	Latitude  float64
	Longitude float64
	Name      string
	Address   string
	URL       string
	Comment   string
	Reply     *ReplyInfo
}

// SendLocation mengirim pesan lokasi (latitude/longitude).
func (m *Manager) SendLocation(ctx context.Context, in LocationInput) (map[string]any, error) {
	if in.Latitude < -90 || in.Latitude > 90 {
		return nil, errors.New("latitude harus di antara -90 dan 90")
	}
	if in.Longitude < -180 || in.Longitude > 180 {
		return nil, errors.New("longitude harus di antara -180 dan 180")
	}
	chat, err := parseJID(in.To)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	loc := &waE2E.LocationMessage{
		DegreesLatitude:  proto.Float64(in.Latitude),
		DegreesLongitude: proto.Float64(in.Longitude),
		ContextInfo:      in.Reply.contextInfo(),
	}
	if v := strings.TrimSpace(in.Name); v != "" {
		loc.Name = proto.String(v)
	}
	if v := strings.TrimSpace(in.Address); v != "" {
		loc.Address = proto.String(v)
	}
	if v := strings.TrimSpace(in.URL); v != "" {
		loc.URL = proto.String(v)
	}
	if v := strings.TrimSpace(in.Comment); v != "" {
		loc.Comment = proto.String(v)
	}
	resp, err := m.client.SendMessage(ctx, chat, &waE2E.Message{LocationMessage: loc})
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim lokasi: %w", err)
	}
	replyTo := ""
	if in.Reply != nil {
		replyTo = in.Reply.MessageID
	}
	m.recordSent(in.To, chat.String(), "location", fmt.Sprintf("%.6f,%.6f", in.Latitude, in.Longitude), replyTo, "", string(resp.ID), resp.Timestamp)
	return map[string]any{
		"to":        chat.String(),
		"type":      "location",
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// ContactInput adalah data untuk mengirim kontak (vCard).
type ContactInput struct {
	To          string
	DisplayName string
	Phone       string
	Vcard       string // opsional: vCard mentah; jika kosong dibuat dari DisplayName + Phone
	Reply       *ReplyInfo
}

// SendContact mengirim kartu kontak (vCard).
func (m *Manager) SendContact(ctx context.Context, in ContactInput) (map[string]any, error) {
	chat, err := parseJID(in.To)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.DisplayName)
	phone := strings.TrimSpace(in.Phone)
	vcard := strings.TrimSpace(in.Vcard)
	if vcard == "" {
		if name == "" || phone == "" {
			return nil, errors.New("display_name dan phone wajib diisi (atau isi vcard)")
		}
		vcard = buildVcard(name, phone)
	}
	if name == "" {
		name = phone
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	cm := &waE2E.ContactMessage{
		DisplayName: proto.String(name),
		Vcard:       proto.String(vcard),
		ContextInfo: in.Reply.contextInfo(),
	}
	resp, err := m.client.SendMessage(ctx, chat, &waE2E.Message{ContactMessage: cm})
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim kontak: %w", err)
	}
	replyTo := ""
	if in.Reply != nil {
		replyTo = in.Reply.MessageID
	}
	m.recordSent(in.To, chat.String(), "contact", name+" ("+phone+")", replyTo, "", string(resp.ID), resp.Timestamp)
	return map[string]any{
		"to":           chat.String(),
		"type":         "contact",
		"display_name": name,
		"phone":        phone,
		"id":           resp.ID,
		"timestamp":    resp.Timestamp.Format(time.RFC3339),
	}, nil
}

// buildVcard membuat vCard 3.0 sederhana dari nama dan nomor telepon.
func buildVcard(name, phone string) string {
	phone = strings.TrimPrefix(strings.TrimSpace(phone), "+")
	return "BEGIN:VCARD\n" +
		"VERSION:3.0\n" +
		"N:" + escapeVcard(name) + ";;;;\n" +
		"FN:" + escapeVcard(name) + "\n" +
		"TEL;type=CELL;type=VOICE;waid=" + phone + ":+" + phone + "\n" +
		"END:VCARD"
}

// escapeVcard menghapus karakter yang merusak struktur vCard.
func escapeVcard(s string) string {
	r := strings.NewReplacer("\r", " ", "\n", " ", ";", " ", ":", " ")
	return strings.TrimSpace(r.Replace(s))
}
