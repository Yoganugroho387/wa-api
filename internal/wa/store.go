// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrMessageNotFound dikembalikan bila riwayat pesan tidak ditemukan.
var ErrMessageNotFound = errors.New("pesan tidak ditemukan")

// StoredMessage adalah satu baris riwayat pesan keluar di tabel messages.
type StoredMessage struct {
	Seq       int64  `json:"seq"`
	ID        string `json:"id,omitempty"`
	To        string `json:"to"`
	ToJID     string `json:"to_jid,omitempty"`
	Type      string `json:"type"`
	Content   string `json:"content,omitempty"`
	Status    string `json:"status"` // pending | sent | failed
	Error     string `json:"error,omitempty"`
	ReplyTo   string `json:"reply_to,omitempty"`
	BatchID   string `json:"batch_id,omitempty"`
	Receipt   string `json:"receipt,omitempty"` // delivered | read | played
	ReceiptAt string `json:"receipt_at,omitempty"`
	CreatedAt string `json:"created_at"`
	SentAt    string `json:"sent_at,omitempty"`
}

// receiptRank menentukan urutan status receipt (makin besar makin akhir).
var receiptRank = map[string]int{
	"":          0,
	"sender":    0,
	"delivered": 1,
	"read":      2,
	"read-self": 2,
	"played":    3,
}

// initMessageStore membuat tabel riwayat pesan bila belum ada.
func (m *Manager) initMessageStore() error {
	if m.db == nil {
		return errors.New("database belum dibuka")
	}
	const schema = `
CREATE TABLE IF NOT EXISTS messages (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  id TEXT NOT NULL DEFAULT '',
  to_input TEXT NOT NULL DEFAULT '',
  to_jid TEXT NOT NULL DEFAULT '',
  type TEXT NOT NULL DEFAULT 'text',
  content TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending',
  error TEXT NOT NULL DEFAULT '',
  reply_to TEXT NOT NULL DEFAULT '',
  batch_id TEXT NOT NULL DEFAULT '',
  receipt TEXT NOT NULL DEFAULT '',
  receipt_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  sent_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_messages_id ON messages(id);
CREATE INDEX IF NOT EXISTS idx_messages_batch ON messages(batch_id);
CREATE INDEX IF NOT EXISTS idx_messages_status ON messages(status);
`
	if _, err := m.db.Exec(schema); err != nil {
		return fmt.Errorf("gagal membuat tabel messages: %w", err)
	}
	return nil
}

// insertMessage menambahkan baris pesan baru dan mengembalikan seq-nya.
func (m *Manager) insertMessage(msg StoredMessage) (int64, error) {
	if m.db == nil {
		return 0, errors.New("riwayat pesan tidak tersedia")
	}
	if msg.CreatedAt == "" {
		msg.CreatedAt = time.Now().Format(time.RFC3339)
	}
	res, err := m.db.Exec(`INSERT INTO messages
(id, to_input, to_jid, type, content, status, error, reply_to, batch_id, receipt, receipt_at, created_at, sent_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		msg.ID, msg.To, msg.ToJID, msg.Type, msg.Content, msg.Status, msg.Error,
		msg.ReplyTo, msg.BatchID, msg.Receipt, msg.ReceiptAt, msg.CreatedAt, msg.SentAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// recordSent menyimpan pesan yang berhasil dikirim (status sent).
// Error database tidak menggagalkan pengiriman, hanya dicatat di log.
func (m *Manager) recordSent(toInput, toJID, msgType, content, replyTo, batchID, id string, sentAt time.Time) {
	if sentAt.IsZero() {
		sentAt = time.Now()
	}
	ts := sentAt.Format(time.RFC3339)
	if _, err := m.insertMessage(StoredMessage{
		ID:        id,
		To:        toInput,
		ToJID:     toJID,
		Type:      msgType,
		Content:   content,
		Status:    "sent",
		ReplyTo:   replyTo,
		BatchID:   batchID,
		CreatedAt: ts,
		SentAt:    ts,
	}); err != nil {
		m.log.Errorf("gagal menyimpan riwayat pesan: %v", err)
	}
}

// recordFailed menyimpan pesan yang gagal dikirim (status failed).
func (m *Manager) recordFailed(toInput, toJID, msgType, content, replyTo, batchID, errMsg string) {
	if _, err := m.insertMessage(StoredMessage{
		To:        toInput,
		ToJID:     toJID,
		Type:      msgType,
		Content:   content,
		Status:    "failed",
		Error:     errMsg,
		ReplyTo:   replyTo,
		BatchID:   batchID,
		CreatedAt: time.Now().Format(time.RFC3339),
	}); err != nil {
		m.log.Errorf("gagal menyimpan riwayat pesan gagal: %v", err)
	}
}

// enqueuePending menyimpan item antrean sebagai baris pending dan mengembalikan seq-nya.
func (m *Manager) insertPending(toInput, msgType, content, replyTo, batchID string) (int64, error) {
	return m.insertMessage(StoredMessage{
		To:        toInput,
		Type:      msgType,
		Content:   content,
		Status:    "pending",
		ReplyTo:   replyTo,
		BatchID:   batchID,
		CreatedAt: time.Now().Format(time.RFC3339),
	})
}

// markMessageSent mengubah baris pending menjadi sent beserta ID pesan WhatsApp.
func (m *Manager) markMessageSent(seq int64, id, toJID, errText string) {
	now := time.Now().Format(time.RFC3339)
	if m.db == nil {
		return
	}
	if errText != "" {
		if _, err := m.db.Exec(`UPDATE messages SET status = 'failed', error = ?, to_jid = ? WHERE seq = ?`, errText, toJID, seq); err != nil {
			m.log.Errorf("gagal update riwayat pesan: %v", err)
		}
		return
	}
	if _, err := m.db.Exec(`UPDATE messages SET status = 'sent', id = ?, to_jid = ?, error = '', sent_at = ? WHERE seq = ?`, id, toJID, now, seq); err != nil {
		m.log.Errorf("gagal update riwayat pesan: %v", err)
	}
}

// updateReceiptStatus memperbarui status receipt (delivered/read/played) untuk
// pesan dengan ID WhatsApp tertentu. Hanya menaikkan status, tidak menurunkan.
func (m *Manager) updateReceiptStatus(ids []string, label string) {
	if m.db == nil || len(ids) == 0 {
		return
	}
	newRank, known := receiptRank[label]
	if !known || newRank == 0 {
		return
	}
	now := time.Now().Format(time.RFC3339)
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		var cur string
		err := m.db.QueryRow(`SELECT receipt FROM messages WHERE id = ? ORDER BY seq DESC LIMIT 1`, id).Scan(&cur)
		if err != nil {
			continue
		}
		if newRank <= receiptRank[cur] {
			continue
		}
		if _, err := m.db.Exec(`UPDATE messages SET receipt = ?, receipt_at = ? WHERE id = ?`, label, now, id); err != nil {
			m.log.Errorf("gagal update receipt pesan: %v", err)
		}
	}
}

// ListMessages mengembalikan riwayat pesan terbaru (terbaru dulu) beserta total.
// Filter opsional: status, batch_id, to (nomor/string input atau JID).
func (m *Manager) ListMessages(limit, offset int, status, batchID, to string) ([]StoredMessage, int) {
	if m.db == nil {
		return []StoredMessage{}, 0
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
	if s := strings.TrimSpace(status); s != "" {
		where = append(where, "status = ?")
		args = append(args, s)
	}
	if b := strings.TrimSpace(batchID); b != "" {
		where = append(where, "batch_id = ?")
		args = append(args, b)
	}
	if t := strings.TrimSpace(to); t != "" {
		where = append(where, "(to_input = ? OR to_jid = ?)")
		args = append(args, t, t)
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := m.db.QueryRow("SELECT COUNT(*) FROM messages WHERE "+cond, args...).Scan(&total); err != nil {
		m.log.Errorf("gagal menghitung riwayat pesan: %v", err)
		return []StoredMessage{}, 0
	}

	q := "SELECT seq, id, to_input, to_jid, type, content, status, error, reply_to, batch_id, receipt, receipt_at, created_at, sent_at FROM messages WHERE " + cond + " ORDER BY seq DESC LIMIT ? OFFSET ?"
	qArgs := append(append([]any{}, args...), limit, offset)
	rows, err := m.db.Query(q, qArgs...)
	if err != nil {
		m.log.Errorf("gagal membaca riwayat pesan: %v", err)
		return []StoredMessage{}, total
	}
	defer rows.Close()

	out := make([]StoredMessage, 0, limit)
	for rows.Next() {
		var msg StoredMessage
		if err := rows.Scan(&msg.Seq, &msg.ID, &msg.To, &msg.ToJID, &msg.Type, &msg.Content, &msg.Status, &msg.Error, &msg.ReplyTo, &msg.BatchID, &msg.Receipt, &msg.ReceiptAt, &msg.CreatedAt, &msg.SentAt); err != nil {
			m.log.Errorf("gagal scan riwayat pesan: %v", err)
			continue
		}
		out = append(out, msg)
	}
	return out, total
}

// GetMessage mencari satu pesan berdasarkan ID pesan WhatsApp (mis. 3EB0...) atau seq.
func (m *Manager) GetMessage(id string) (*StoredMessage, bool) {
	if m.db == nil {
		return nil, false
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, false
	}
	var msg StoredMessage
	err := m.db.QueryRow(`SELECT seq, id, to_input, to_jid, type, content, status, error, reply_to, batch_id, receipt, receipt_at, created_at, sent_at FROM messages WHERE id = ? ORDER BY seq DESC LIMIT 1`, id).
		Scan(&msg.Seq, &msg.ID, &msg.To, &msg.ToJID, &msg.Type, &msg.Content, &msg.Status, &msg.Error, &msg.ReplyTo, &msg.BatchID, &msg.Receipt, &msg.ReceiptAt, &msg.CreatedAt, &msg.SentAt)
	if err == nil {
		return &msg, true
	}
	// Coba sebagai seq numerik.
	var seq int64
	if _, scanErr := fmt.Sscanf(id, "%d", &seq); scanErr == nil {
		err = m.db.QueryRow(`SELECT seq, id, to_input, to_jid, type, content, status, error, reply_to, batch_id, receipt, receipt_at, created_at, sent_at FROM messages WHERE seq = ?`, seq).
			Scan(&msg.Seq, &msg.ID, &msg.To, &msg.ToJID, &msg.Type, &msg.Content, &msg.Status, &msg.Error, &msg.ReplyTo, &msg.BatchID, &msg.Receipt, &msg.ReceiptAt, &msg.CreatedAt, &msg.SentAt)
		if err == nil {
			return &msg, true
		}
	}
	if !errors.Is(err, sql.ErrNoRows) && err != nil {
		m.log.Errorf("gagal membaca pesan %q: %v", id, err)
	}
	return nil, false
}
