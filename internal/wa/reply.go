// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// ReplyInfo menjelaskan pesan yang dikutip (reply).
// MessageID adalah ID pesan yang dikutip (dari response kirim / field id di /api/events).
type ReplyInfo struct {
	MessageID   string
	Participant string // JID pengirim pesan yang dikutip (wajib untuk grup, opsional untuk chat pribadi)
	Text        string // teks pesan yang dikutip (untuk tampilan balasan)
}

// contextInfo membangun ContextInfo untuk reply, atau nil jika tidak membalas pesan.
func (r *ReplyInfo) contextInfo() *waE2E.ContextInfo {
	if r == nil {
		return nil
	}
	id := strings.TrimSpace(r.MessageID)
	if id == "" {
		return nil
	}
	ci := &waE2E.ContextInfo{
		StanzaID: proto.String(id),
		QuotedMessage: &waE2E.Message{
			Conversation: proto.String(r.Text),
		},
	}
	if p := strings.TrimSpace(r.Participant); p != "" {
		ci.Participant = proto.String(p)
	}
	return ci
}
