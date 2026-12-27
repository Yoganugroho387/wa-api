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

// ErrAuditNotFound dikembalikan bila baris audit log tidak ditemukan.
var ErrAuditNotFound = errors.New("audit log tidak ditemukan")

// AuditEntry adalah satu baris catatan akses API di tabel audit_logs.
type AuditEntry struct {
	Seq        int64  `json:"seq"`
	Time       string `json:"time"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	Query      string `json:"query,omitempty"`
	KeyName    string `json:"key_name"`
	Role       string `json:"role"`
	Status     int    `json:"status"`
	IP         string `json:"ip"`
	DurationMS int64  `json:"duration_ms"`
	Bytes      int64  `json:"bytes,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`
	Error      string `json:"error,omitempty"`
}

// initAuditStore membuat tabel audit_logs bila belum ada.
func (m *Manager) initAuditStore() error {
	if m.db == nil {
		return errors.New("database belum dibuka")
	}
	const schema = `
CREATE TABLE IF NOT EXISTS audit_logs (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  time TEXT NOT NULL,
  method TEXT NOT NULL DEFAULT '',
  path TEXT NOT NULL DEFAULT '',
  query TEXT NOT NULL DEFAULT '',
  key_name TEXT NOT NULL DEFAULT '',
  role TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 0,
  ip TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0,
  bytes INTEGER NOT NULL DEFAULT 0,
  user_agent TEXT NOT NULL DEFAULT '',
  error TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_audit_logs_time ON audit_logs(time);
CREATE INDEX IF NOT EXISTS idx_audit_logs_status ON audit_logs(status);
CREATE INDEX IF NOT EXISTS idx_audit_logs_key ON audit_logs(key_name);
`
	if _, err := m.db.Exec(schema); err != nil {
		return fmt.Errorf("gagal membuat tabel audit_logs: %w", err)
	}
	return nil
}

// AuditLog menyimpan satu catatan akses API ke audit_logs lalu memangkas baris lama
// bila melebihi batas (SetAuditMaxRows). Error database tidak mengganggu request.
func (m *Manager) AuditLog(e AuditEntry) {
	if m.db == nil {
		return
	}
	if e.Time == "" {
		e.Time = time.Now().Format(time.RFC3339)
	}
	if _, err := m.db.Exec(`INSERT INTO audit_logs
(time, method, path, query, key_name, role, status, ip, duration_ms, bytes, user_agent, error)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.Time, e.Method, e.Path, e.Query, e.KeyName, e.Role, e.Status, e.IP, e.DurationMS, e.Bytes, e.UserAgent, e.Error); err != nil {
		m.log.Errorf("gagal menyimpan audit log: %v", err)
		return
	}
	m.pruneAuditLogs()
}

// pruneAuditLogs membatasi jumlah baris audit_logs sesuai auditMaxRows.
func (m *Manager) pruneAuditLogs() {
	m.mu.RLock()
	maxRows := m.auditMaxRows
	m.mu.RUnlock()
	if maxRows <= 0 {
		return
	}
	var count int
	if err := m.db.QueryRow(`SELECT COUNT(*) FROM audit_logs`).Scan(&count); err != nil || count <= maxRows {
		return
	}
	excess := count - maxRows
	if _, err := m.db.Exec(`DELETE FROM audit_logs WHERE seq IN (SELECT seq FROM audit_logs ORDER BY seq ASC LIMIT ?)`, excess); err != nil {
		m.log.Errorf("gagal memangkas audit log: %v", err)
	}
}

// AuditFilter menyaring pembacaan audit log.
type AuditFilter struct {
	Limit  int
	Offset int
	Method string
	Path   string
	Status int
	Key    string
	Since  string // RFC3339 atau prefix waktu (YYYY-MM-DD)
}

// ListAuditLogs mengembalikan audit log terbaru (terbaru dulu) beserta total baris.
func (m *Manager) ListAuditLogs(f AuditFilter) ([]AuditEntry, int) {
	if m.db == nil {
		return []AuditEntry{}, 0
	}
	if f.Limit <= 0 {
		f.Limit = 50
	}
	if f.Limit > 500 {
		f.Limit = 500
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	where := []string{"1=1"}
	args := []any{}
	if s := strings.TrimSpace(f.Method); s != "" {
		where = append(where, "UPPER(method) = UPPER(?)")
		args = append(args, s)
	}
	if s := strings.TrimSpace(f.Path); s != "" {
		where = append(where, "path LIKE ?")
		args = append(args, "%"+s+"%")
	}
	if f.Status > 0 {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	if s := strings.TrimSpace(f.Key); s != "" {
		where = append(where, "key_name = ?")
		args = append(args, s)
	}
	if s := strings.TrimSpace(f.Since); s != "" {
		where = append(where, "time >= ?")
		args = append(args, s)
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := m.db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE "+cond, args...).Scan(&total); err != nil {
		m.log.Errorf("gagal menghitung audit log: %v", err)
		return []AuditEntry{}, 0
	}
	q := "SELECT seq, time, method, path, query, key_name, role, status, ip, duration_ms, bytes, user_agent, error FROM audit_logs WHERE " + cond + " ORDER BY seq DESC LIMIT ? OFFSET ?"
	qArgs := append(append([]any{}, args...), f.Limit, f.Offset)
	rows, err := m.db.Query(q, qArgs...)
	if err != nil {
		m.log.Errorf("gagal membaca audit log: %v", err)
		return []AuditEntry{}, total
	}
	defer rows.Close()

	out := make([]AuditEntry, 0, f.Limit)
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.Seq, &e.Time, &e.Method, &e.Path, &e.Query, &e.KeyName, &e.Role, &e.Status, &e.IP, &e.DurationMS, &e.Bytes, &e.UserAgent, &e.Error); err != nil {
			m.log.Errorf("gagal scan audit log: %v", err)
			continue
		}
		out = append(out, e)
	}
	return out, total
}

// GetAuditLog mencari satu audit log berdasarkan seq.
func (m *Manager) GetAuditLog(seq int64) (*AuditEntry, bool) {
	if m.db == nil || seq <= 0 {
		return nil, false
	}
	var e AuditEntry
	err := m.db.QueryRow(`SELECT seq, time, method, path, query, key_name, role, status, ip, duration_ms, bytes, user_agent, error FROM audit_logs WHERE seq = ?`, seq).
		Scan(&e.Seq, &e.Time, &e.Method, &e.Path, &e.Query, &e.KeyName, &e.Role, &e.Status, &e.IP, &e.DurationMS, &e.Bytes, &e.UserAgent, &e.Error)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			m.log.Errorf("gagal membaca audit log %d: %v", seq, err)
		}
		return nil, false
	}
	return &e, true
}

// ClearAuditLogs menghapus semua audit log dan mengembalikan jumlah baris yang dihapus.
func (m *Manager) ClearAuditLogs() (int64, error) {
	if m.db == nil {
		return 0, errors.New("audit log tidak tersedia")
	}
	res, err := m.db.Exec(`DELETE FROM audit_logs`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}
