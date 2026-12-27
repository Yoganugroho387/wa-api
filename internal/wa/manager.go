// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// ErrNotLoggedIn dikembalikan bila client belum terhubung ke WhatsApp.
var ErrNotLoggedIn = errors.New("whatsapp belum login / belum terhubung")

// Manager membungkus satu sesi whatsmeow (SQLite) beserta state runtime.
type Manager struct {
	container *sqlstore.Container
	db        *sql.DB
	client    *whatsmeow.Client
	log       waLog.Logger
	queue     *MessageQueue

	mu        sync.RWMutex
	state     string // disconnected | connecting | qr | pair | connected | logged_out
	qrCode    string
	qrPNG     []byte
	pairCode  string
	connected bool
	lastError string
	startedAt time.Time
	lastEvent time.Time

	watermark   string // teks penutup otomatis di setiap pesan terkirim (kosong = nonaktif)
	accountName string // nama akun (multi-akun); default "default"
	events      *EventBuffer
	webhook     *WebhookDispatcher

	// State QR per akun (sebelumnya global; dipindah ke Manager agar multi-akun aman).
	qrMu     sync.Mutex
	activeQR *QRSession

	// Batas jumlah baris audit_logs (0 = tanpa pemangkasan).
	auditMaxRows int
}

// defaultAuditMaxRows adalah jumlah maksimal baris audit log default.
const defaultAuditMaxRows = 5000

// SetAuditMaxRows mengatur batas jumlah baris audit_logs (0 = tanpa pemangkasan).
func (m *Manager) SetAuditMaxRows(n int) {
	m.mu.Lock()
	if n < 0 {
		n = 0
	}
	m.auditMaxRows = n
	m.mu.Unlock()
}

// stripWatermark menghapus footer watermark dari teks pesan (kebalikan applyWatermark).
// Dipakai saat item antrean dimuat ulang dari database agar watermark tidak dobel.
func (m *Manager) stripWatermark(text string) string {
	m.mu.RLock()
	wm := m.watermark
	m.mu.RUnlock()
	if wm == "" {
		return text
	}
	if text == wm {
		return ""
	}
	suffix := "\n\n" + wm
	if strings.HasSuffix(text, suffix) {
		return strings.TrimSuffix(text, suffix)
	}
	return text
}

// RecordEventForced menambahkan event ke buffer dan memaksa pengiriman ke webhook
// tanpa melewati filter WEBHOOK_EVENTS (dipakai untuk endpoint uji webhook).
func (m *Manager) RecordEventForced(typ, text string) Event {
	ev := m.events.Add(typ, text)
	if d := m.WebhookDispatcher(); d != nil {
		d.EnqueueForce(ev)
	}
	return ev
}

// SetWebhookDispatcher memasang dispatcher webhook untuk event WhatsApp.
// Jika nil, event hanya disimpan di buffer.
// Dispatcher otomatis dihubungkan ke riwayat webhook (tabel webhook_logs) dan nama akun.
func (m *Manager) SetWebhookDispatcher(d *WebhookDispatcher) {
	m.mu.Lock()
	m.webhook = d
	account := m.accountName
	m.mu.Unlock()
	if d != nil {
		d.SetStore(m)
		d.SetAccount(account)
	}
}

// WebhookDispatcher mengembalikan dispatcher webhook yang terpasang (bisa nil).
func (m *Manager) WebhookDispatcher() *WebhookDispatcher {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.webhook
}

// RecordEvent menambahkan event secara manual ke buffer (dan webhook bila aktif).
func (m *Manager) RecordEvent(typ, text string) Event {
	return m.recordEvent(typ, text)
}

// WebhookStats mengembalikan status pengiriman webhook (kosong bila belum dipasang).
func (m *Manager) WebhookStats() WebhookStats {
	m.mu.RLock()
	d := m.webhook
	m.mu.RUnlock()
	if d == nil {
		return WebhookStats{}
	}
	return d.Stats()
}

// recordEvent menyimpan event ke buffer lalu meneruskan ke webhook bila aktif.
func (m *Manager) recordEvent(typ, text string) Event {
	ev := m.events.Add(typ, text)
	m.mu.RLock()
	d := m.webhook
	m.mu.RUnlock()
	if d != nil {
		d.Enqueue(ev)
	}
	return ev
}

// AccountName mengembalikan nama akun manager (default "default").
func (m *Manager) AccountName() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.accountName == "" {
		return "default"
	}
	return m.accountName
}

// SetAccountName mengatur nama akun manager (dipakai di multi-akun & payload webhook).
func (m *Manager) SetAccountName(name string) {
	m.mu.Lock()
	m.accountName = strings.TrimSpace(name)
	m.mu.Unlock()
	if d := m.WebhookDispatcher(); d != nil {
		d.SetAccount(m.accountName)
	}
}

// SetWatermark mengatur teks penutup otomatis untuk setiap pesan terkirim.
// String kosong berarti watermark dimatikan.
func (m *Manager) SetWatermark(text string) {
	m.mu.Lock()
	m.watermark = strings.TrimSpace(text)
	m.mu.Unlock()
}

// applyWatermark menambahkan teks watermark di akhir pesan bila diaktifkan.
func (m *Manager) applyWatermark(text string) string {
	m.mu.RLock()
	wm := m.watermark
	m.mu.RUnlock()
	if wm == "" {
		return text
	}
	text = strings.TrimRight(text, " \t\r\n")
	if text == "" {
		return wm
	}
	return text + "\n\n" + wm
}

// NewManager membuka database SQLite dan menyiapkan client whatsmeow.
func NewManager(dbPath, _ string) (*Manager, error) {
	if dir := filepath.Dir(dbPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("gagal membuat folder database: %w", err)
		}
	}

	logger := waLog.Stdout("WhatsApp", "INFO", true)
	dsn := "file:" + dbPath + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka database: %w", err)
	}
	db.SetMaxOpenConns(1)

	container := sqlstore.NewWithDB(db, "sqlite3", logger)
	if err := container.Upgrade(context.Background()); err != nil {
		_ = container.Close()
		return nil, fmt.Errorf("gagal migrasi database: %w", err)
	}

	device, err := container.GetFirstDevice(context.Background())
	if err != nil {
		_ = container.Close()
		return nil, fmt.Errorf("gagal membaca device: %w", err)
	}

	client := whatsmeow.NewClient(device, logger)

	m := &Manager{
		container:    container,
		db:           db,
		client:       client,
		log:          logger,
		state:        "disconnected",
		startedAt:    time.Now(),
		accountName:  "default",
		events:       NewEventBuffer(200),
		auditMaxRows: defaultAuditMaxRows,
	}
	if err := m.initMessageStore(); err != nil {
		_ = container.Close()
		return nil, err
	}
	if err := m.initAuditStore(); err != nil {
		_ = container.Close()
		return nil, err
	}
	m.queue = newMessageQueue(m)
	m.attachHandlers()
	return m, nil
}

// Close memutus koneksi, menghentikan antrean + webhook, dan menutup database.
func (m *Manager) Close() {
	if m.queue != nil {
		m.queue.Stop()
	}
	if d := m.WebhookDispatcher(); d != nil {
		d.Stop()
	}
	m.Disconnect()
	if m.container != nil {
		_ = m.container.Close()
	}
}

func (m *Manager) attachHandlers() {
	m.client.AddEventHandler(func(evt any) {
		switch v := evt.(type) {
		case *events.Connected:
			m.connected = true
			m.setState("connected", "")
		case *events.Disconnected:
			m.connected = false
			m.setState("disconnected", "")
		case *events.StreamReplaced:
			m.connected = false
			m.setState("disconnected", "stream digantikan instance lain")
		case *events.LoggedOut:
			m.connected = false
			m.setState("logged_out", "bot dikeluarkan dari perangkat tertaut")
			m.recordEvent("logged_out", "WhatsApp logout: "+v.Reason.String())
		case *events.Message:
			m.onMessage(v)
		case *events.Receipt:
			m.onReceipt(v)
		}
	})
}

// onReceipt mencatat status pengiriman pesan (delivered / read / played) ke buffer event.
func (m *Manager) onReceipt(v *events.Receipt) {
	label := "delivered"
	switch v.Type {
	case types.ReceiptTypeDelivered:
		label = "delivered"
	case types.ReceiptTypeSender:
		label = "sender"
	case types.ReceiptTypeRead:
		label = "read"
	case types.ReceiptTypeReadSelf:
		label = "read-self"
	case types.ReceiptTypePlayed:
		label = "played"
	default:
		if v.Type != "" {
			label = string(v.Type)
		}
	}
	ids := make([]string, 0, len(v.MessageIDs))
	for _, id := range v.MessageIDs {
		ids = append(ids, string(id))
	}
	who := v.Chat.String()
	if v.IsGroup && !v.Sender.IsEmpty() {
		who = v.Sender.String() + " @ " + v.Chat.String()
	}
	m.updateReceiptStatus(ids, label)
	m.recordEvent("receipt", fmt.Sprintf("%s: %s (%s)", who, strings.Join(ids, ", "), label))
}

func (m *Manager) onMessage(v *events.Message) {
	text := ""
	if v.Message != nil {
		text = v.Message.GetConversation()
		if text == "" && v.Message.GetExtendedTextMessage() != nil {
			text = v.Message.GetExtendedTextMessage().GetText()
		}
	}
	if text == "" {
		text = "[media/non-text]"
	}
	m.recordEvent("message", fmt.Sprintf("%s: %s", v.Info.Sender.String(), text))
}

func (m *Manager) setState(state, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = state
	if errMsg != "" {
		m.lastError = errMsg
	}
	m.lastEvent = time.Now()
}

// Start connect otomatis jika sudah pernah login (device ID tersimpan).
func (m *Manager) Start() error {
	if m.client.Store.ID == nil {
		m.setState("disconnected", "")
		return nil
	}
	return m.Connect()
}

// Connect menghubungkan client yang sudah login.
func (m *Manager) Connect() error {
	if m.client.Store.ID == nil {
		return ErrNotLoggedIn
	}
	if m.client.IsConnected() {
		m.setState("connected", "")
		return nil
	}
	m.setState("connecting", "")
	if err := m.client.Connect(); err != nil {
		m.setState("disconnected", err.Error())
		return err
	}
	return nil
}

// Disconnect memutus koneksi tanpa logout.
func (m *Manager) Disconnect() {
	if m.client != nil && m.client.IsConnected() {
		m.client.Disconnect()
	}
	m.setState("disconnected", "")
}

// QRResult menampung QR terbaru (raw string + PNG base64).
type QRResult struct {
	Event   string `json:"event"`
	Code    string `json:"code,omitempty"`
	QRImage string `json:"qr_image,omitempty"` // data URL PNG base64
	Timeout int    `json:"timeout,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Status adalah snapshot state sesi.
type Status struct {
	Account    string `json:"account,omitempty"`
	LoggedIn   bool   `json:"logged_in"`
	Connected  bool   `json:"connected"`
	State      string `json:"state"`
	JID        string `json:"jid,omitempty"`
	LID        string `json:"lid,omitempty"`
	PushName   string `json:"push_name,omitempty"`
	Platform   string `json:"platform,omitempty"`
	UDID       string `json:"udid,omitempty"`
	LastError  string `json:"last_error,omitempty"`
	LastEvent  string `json:"last_event,omitempty"`
	UptimeSecs int64  `json:"uptime_secs"`
}

// GetStatus mengembalikan status sesi saat ini.
func (m *Manager) GetStatus() Status {
	m.mu.RLock()
	state := m.state
	lastErr := m.lastError
	lastEv := ""
	if !m.lastEvent.IsZero() {
		lastEv = m.lastEvent.Format(time.RFC3339)
	}
	m.mu.RUnlock()

	st := Status{
		Account:    m.AccountName(),
		LoggedIn:   m.client.Store.ID != nil,
		Connected:  m.client.IsConnected(),
		State:      state,
		LastError:  lastErr,
		LastEvent:  lastEv,
		UptimeSecs: int64(time.Since(m.startedAt).Seconds()),
	}
	if st.Connected && st.State != "connected" {
		st.State = "connected"
	}
	if m.client.Store.ID != nil {
		st.JID = m.client.Store.ID.String()
		st.PushName = m.client.Store.PushName
		st.Platform = m.client.Store.Platform
		st.LID = m.client.Store.LID.String()
	}
	return st
}

// Events mengembalikan buffer event terbaru.
func (m *Manager) Events() []Event {
	return m.events.List()
}

// DeviceID mengembalikan JID sendiri untuk info.
func (m *Manager) DeviceID() string {
	if m.client.Store.ID == nil {
		return ""
	}
	return m.client.Store.ID.String()
}

// ownJID mengembalikan JID perangkat jika sudah login.
func (m *Manager) ownJID() types.JID {
	if m.client.Store.ID == nil {
		return types.EmptyJID
	}
	return *m.client.Store.ID
}
