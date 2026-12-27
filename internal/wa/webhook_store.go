// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrWebhookLogNotFound dikembalikan bila riwayat webhook tidak ditemukan.
var ErrWebhookLogNotFound = errors.New("riwayat webhook tidak ditemukan")

// WebhookLogQueued menyimpan event yang masuk antrean webhook sebagai status pending.
// Jika event_id yang sama sudah ada, baris tersebut di-upsert kembali menjadi pending.
func (m *Manager) WebhookLogQueued(p WebhookPayload, url string) {
	if m.db == nil {
		return
	}
	now := time.Now().Format(time.RFC3339)
	payloadJSON, _ := json.Marshal(p)
	var seq int64
	err := m.db.QueryRow(`SELECT seq FROM webhook_logs WHERE event_id = ? ORDER BY seq DESC LIMIT 1`, p.EventID).Scan(&seq)
	if err == nil && seq > 0 {
		if _, err := m.db.Exec(`UPDATE webhook_logs SET type = ?, text = ?, url = ?, status = 'pending', attempts = 0, http_status = 0, error = '', payload = ?, updated_at = ? WHERE seq = ?`,
			p.Type, p.Text, url, string(payloadJSON), now, seq); err != nil {
			m.log.Errorf("gagal update webhook log: %v", err)
		}
		return
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		m.log.Errorf("gagal membaca webhook log: %v", err)
		return
	}
	if _, err := m.db.Exec(`INSERT INTO webhook_logs (event_id, type, text, url, status, attempts, http_status, error, payload, created_at, updated_at) VALUES (?, ?, ?, ?, 'pending', 0, 0, '', ?, ?, ?)`,
		p.EventID, p.Type, p.Text, url, string(payloadJSON), now, now); err != nil {
		m.log.Errorf("gagal menyimpan webhook log: %v", err)
	}
}

// WebhookLogAttempt memperbarui status percobaan pengiriman webhook (upsert by event_id).
// final=true dan success=true -> sent; final=true dan success=false -> dead (dead-letter).
func (m *Manager) WebhookLogAttempt(p WebhookPayload, attempts, httpStatus int, errText string, final, success bool) {
	if m.db == nil {
		return
	}
	now := time.Now().Format(time.RFC3339)
	status := "pending"
	if final {
		if success {
			status = "sent"
		} else {
			status = "dead"
		}
	}
	payloadJSON, _ := json.Marshal(p)
	var seq int64
	err := m.db.QueryRow(`SELECT seq FROM webhook_logs WHERE event_id = ? ORDER BY seq DESC LIMIT 1`, p.EventID).Scan(&seq)
	if err == nil && seq > 0 {
		if _, err := m.db.Exec(`UPDATE webhook_logs SET status = ?, attempts = ?, http_status = ?, error = ?, payload = ?, updated_at = ? WHERE seq = ?`,
			status, attempts, httpStatus, errText, string(payloadJSON), now, seq); err != nil {
			m.log.Errorf("gagal update webhook log: %v", err)
		}
		return
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		m.log.Errorf("gagal membaca webhook log: %v", err)
		return
	}
	url := ""
	if m.webhook != nil {
		url = m.webhook.Stats().URL
	}
	if _, err := m.db.Exec(`INSERT INTO webhook_logs (event_id, type, text, url, status, attempts, http_status, error, payload, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.EventID, p.Type, p.Text, url, status, attempts, httpStatus, errText, string(payloadJSON), now, now); err != nil {
		m.log.Errorf("gagal menyimpan webhook log: %v", err)
	}
	m.pruneWebhookLogs()
}

// pruneWebhookLogs membatasi jumlah baris webhook_logs (WebhookDefaultMaxLogs).
func (m *Manager) pruneWebhookLogs() {
	if m.db == nil {
		return
	}
	var count int
	if err := m.db.QueryRow(`SELECT COUNT(*) FROM webhook_logs`).Scan(&count); err != nil || count <= WebhookDefaultMaxLogs {
		return
	}
	excess := count - WebhookDefaultMaxLogs
	if _, err := m.db.Exec(`DELETE FROM webhook_logs WHERE seq IN (SELECT seq FROM webhook_logs ORDER BY seq ASC LIMIT ?)`, excess); err != nil {
		m.log.Errorf("gagal memangkas webhook log: %v", err)
	}
}

// ListWebhookLogs mengembalikan riwayat pengiriman webhook (terbaru dulu) beserta total.
// Filter opsional: status (pending/sent/dead), type (tipe event).
func (m *Manager) ListWebhookLogs(limit, offset int, status, typ string) ([]WebhookLog, int) {
	if m.db == nil {
		return []WebhookLog{}, 0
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
	if t := strings.TrimSpace(typ); t != "" {
		where = append(where, "type = ?")
		args = append(args, t)
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := m.db.QueryRow("SELECT COUNT(*) FROM webhook_logs WHERE "+cond, args...).Scan(&total); err != nil {
		m.log.Errorf("gagal menghitung webhook log: %v", err)
		return []WebhookLog{}, 0
	}
	q := "SELECT seq, event_id, type, text, url, status, attempts, http_status, error, payload, created_at, updated_at FROM webhook_logs WHERE " + cond + " ORDER BY seq DESC LIMIT ? OFFSET ?"
	qArgs := append(append([]any{}, args...), limit, offset)
	rows, err := m.db.Query(q, qArgs...)
	if err != nil {
		m.log.Errorf("gagal membaca webhook log: %v", err)
		return []WebhookLog{}, total
	}
	defer rows.Close()

	out := make([]WebhookLog, 0, limit)
	for rows.Next() {
		var e WebhookLog
		if err := rows.Scan(&e.Seq, &e.EventID, &e.Type, &e.Text, &e.URL, &e.Status, &e.Attempts, &e.HTTPStatus, &e.Error, &e.Payload, &e.CreatedAt, &e.UpdatedAt); err != nil {
			m.log.Errorf("gagal scan webhook log: %v", err)
			continue
		}
		out = append(out, e)
	}
	return out, total
}

// GetWebhookLog mencari satu riwayat webhook berdasarkan seq atau event_id.
func (m *Manager) GetWebhookLog(id string) (*WebhookLog, bool) {
	if m.db == nil {
		return nil, false
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, false
	}
	var e WebhookLog
	err := m.db.QueryRow(`SELECT seq, event_id, type, text, url, status, attempts, http_status, error, payload, created_at, updated_at FROM webhook_logs WHERE event_id = ? ORDER BY seq DESC LIMIT 1`, id).
		Scan(&e.Seq, &e.EventID, &e.Type, &e.Text, &e.URL, &e.Status, &e.Attempts, &e.HTTPStatus, &e.Error, &e.Payload, &e.CreatedAt, &e.UpdatedAt)
	if err == nil {
		return &e, true
	}
	var seq int64
	if n, scanErr := strconv.ParseInt(id, 10, 64); scanErr == nil {
		seq = n
		err = m.db.QueryRow(`SELECT seq, event_id, type, text, url, status, attempts, http_status, error, payload, created_at, updated_at FROM webhook_logs WHERE seq = ?`, seq).
			Scan(&e.Seq, &e.EventID, &e.Type, &e.Text, &e.URL, &e.Status, &e.Attempts, &e.HTTPStatus, &e.Error, &e.Payload, &e.CreatedAt, &e.UpdatedAt)
		if err == nil {
			return &e, true
		}
	}
	return nil, false
}

// RetryWebhook memasukkan ulang satu (seq > 0) atau semua (seq == 0) riwayat webhook
// berstatus dead ke antrean pengiriman.
// Mengembalikan jumlah event yang masuk antrean.
func (m *Manager) RetryWebhook(seq int64) (int, error) {
	d := m.WebhookDispatcher()
	if d == nil || !d.Enabled() {
		return 0, errors.New("webhook nonaktif, isi WEBHOOK_URL terlebih dahulu")
	}
	if m.db == nil {
		return 0, errors.New("riwayat webhook tidak tersedia")
	}
	var rows *sql.Rows
	var err error
	if seq > 0 {
		rows, err = m.db.Query(`SELECT payload FROM webhook_logs WHERE seq = ? AND status = 'dead'`, seq)
	} else {
		rows, err = m.db.Query(`SELECT payload FROM webhook_logs WHERE status = 'dead' ORDER BY seq ASC LIMIT 100`)
	}
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var payloads []WebhookPayload
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			continue
		}
		var p WebhookPayload
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			continue
		}
		payloads = append(payloads, p)
	}
	if len(payloads) == 0 {
		return 0, ErrWebhookLogNotFound
	}
	requeued := 0
	for _, p := range payloads {
		if d.Requeue(p) {
			requeued++
		}
	}
	return requeued, nil
}
