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

// initMessageStore membuat tabel riwayat pesan, audit log, dan riwayat webhook bila belum ada.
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
CREATE TABLE IF NOT EXISTS webhook_logs (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  event_id TEXT NOT NULL DEFAULT '',
  type TEXT NOT NULL DEFAULT '',
  text TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending',
  attempts INTEGER NOT NULL DEFAULT 0,
  http_status INTEGER NOT NULL DEFAULT 0,
  error TEXT NOT NULL DEFAULT '',
  payload TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_webhook_logs_status ON webhook_logs(status);
CREATE INDEX IF NOT EXISTS idx_webhook_logs_type ON webhook_logs(type);
CREATE TABLE IF NOT EXISTS inbox_messages (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  message_id TEXT NOT NULL DEFAULT '',
  chat TEXT NOT NULL DEFAULT '',
  sender TEXT NOT NULL DEFAULT '',
  sender_alt TEXT NOT NULL DEFAULT '',
  push_name TEXT NOT NULL DEFAULT '',
  timestamp TEXT NOT NULL DEFAULT '',
  is_group INTEGER NOT NULL DEFAULT 0,
  is_from_me INTEGER NOT NULL DEFAULT 0,
  message_type TEXT NOT NULL DEFAULT '',
  text TEXT NOT NULL DEFAULT '',
  caption TEXT NOT NULL DEFAULT '',
  filename TEXT NOT NULL DEFAULT '',
  mime_type TEXT NOT NULL DEFAULT '',
  proto BLOB,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_inbox_messages_id ON inbox_messages(message_id);
CREATE INDEX IF NOT EXISTS idx_inbox_messages_chat ON inbox_messages(chat);
CREATE INDEX IF NOT EXISTS idx_inbox_messages_type ON inbox_messages(message_type);
`
	if _, err := m.db.Exec(schema); err != nil {
		return fmt.Errorf("gagal membuat tabel messages: %w", err)
	}
	// Migrasi untuk database lama: pastikan kolom payload ada di webhook_logs.
	if err := m.ensureColumn("webhook_logs", "payload", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("gagal migrasi webhook_logs: %w", err)
	}
	return nil
}

// ensureColumn menambahkan kolom ke tabel bila belum ada (migrasi ringan SQLite).
func (m *Manager) ensureColumn(table, column, definition string) error {
	if m.db == nil {
		return errors.New("database belum dibuka")
	}
	rows, err := m.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid        int
			name       string
			colType    string
			notNull    int
			defaultVal sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultVal, &pk); err != nil {
			return err
		}
		if strings.EqualFold(name, column) {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = m.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition))
	return err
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
	if msgType != "reaction" {
		m.touchChat(toJID, "", "", msgType, chatMessagePreview(msgType, content, "", ""), ts, true, 0)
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

// listPendingMessages membaca semua baris berstatus pending (urut seq naik)
// untuk melanjutkan antrean setelah server restart.
func (m *Manager) listPendingMessages() []StoredMessage {
	if m.db == nil {
		return nil
	}
	rows, err := m.db.Query(`SELECT seq, id, to_input, to_jid, type, content, status, error, reply_to, batch_id, receipt, receipt_at, created_at, sent_at FROM messages WHERE status = 'pending' ORDER BY seq ASC`)
	if err != nil {
		m.log.Errorf("gagal membaca antrean pending: %v", err)
		return nil
	}
	defer rows.Close()
	var out []StoredMessage
	for rows.Next() {
		var msg StoredMessage
		if err := rows.Scan(&msg.Seq, &msg.ID, &msg.To, &msg.ToJID, &msg.Type, &msg.Content, &msg.Status, &msg.Error, &msg.ReplyTo, &msg.BatchID, &msg.Receipt, &msg.ReceiptAt, &msg.CreatedAt, &msg.SentAt); err != nil {
			continue
		}
		out = append(out, msg)
	}
	return out
}

// resetPendingToQueue mengembalikan baris yang gagal/terhenti menjadi pending agar bisa dikirim ulang.
// Bila seq > 0 hanya baris tersebut; bila seq == 0 semua baris failed.
func (m *Manager) resetFailedToQueue(seq int64) (int64, error) {
	if m.db == nil {
		return 0, errors.New("riwayat pesan tidak tersedia")
	}
	var res sql.Result
	var err error
	if seq > 0 {
		res, err = m.db.Exec(`UPDATE messages SET status = 'pending', error = '', sent_at = '' WHERE seq = ? AND status IN ('failed', 'pending')`, seq)
	} else {
		res, err = m.db.Exec(`UPDATE messages SET status = 'pending', error = '', sent_at = '' WHERE status = 'failed'`)
	}
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// countPendingMessages menghitung baris pending di database.
func (m *Manager) countPendingMessages() int {
	if m.db == nil {
		return 0
	}
	var n int
	_ = m.db.QueryRow(`SELECT COUNT(*) FROM messages WHERE status = 'pending'`).Scan(&n)
	return n
}

// PendingMessageCount mengembalikan jumlah baris pesan berstatus pending di database.
func (m *Manager) PendingMessageCount() int {
	return m.countPendingMessages()
}

// updateReadStatus menandai baris pesan keluar dengan ID tertentu (atau seluruh pesan
// terkirim di chat tersebut) sebagai sudah dibaca.
func (m *Manager) updateReadStatus(chatJID string, ids []string, at string) {
	if m.db == nil {
		return
	}
	if at == "" {
		at = time.Now().Format(time.RFC3339)
	}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, err := m.db.Exec(`UPDATE messages SET receipt = 'read', receipt_at = ? WHERE id = ? AND receipt IN ('', 'sender', 'delivered')`, at, id); err != nil {
			m.log.Errorf("gagal update status baca pesan: %v", err)
		}
	}
	if strings.TrimSpace(chatJID) != "" {
		if _, err := m.db.Exec(`UPDATE messages SET receipt = 'read', receipt_at = ? WHERE to_jid = ? AND status = 'sent' AND receipt IN ('', 'sender', 'delivered')`, at, chatJID); err != nil {
			m.log.Errorf("gagal update status baca pesan: %v", err)
		}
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
