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
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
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
	state     string // disconnected | connecting | qr | pair | connected | logged_out | error
	qrCode    string
	qrPNG     []byte
	qrEvent   string // waiting | code | timeout | stopped | error | success
	qrMessage string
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

	// Cache daftar grup untuk menu chat (diambil dari WhatsApp secara berkala).
	groupCacheMu sync.Mutex
	groupCache   []groupCacheEntry
	groupCacheAt time.Time

	// Batas jumlah baris audit_logs (0 = tanpa pemangkasan).
	auditMaxRows int

	// Alamat proxy aktif (PROXY_URL / SetProxy).
	proxyURL string
}

// groupCacheEntry menyimpan ringkasan grup untuk daftar chat.
type groupCacheEntry struct {
	JID              string
	Name             string
	Topic            string
	ParticipantCount int
	Locked           bool
	Announce         bool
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
	if err := m.initChatStore(); err != nil {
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
		// Koneksi & sesi
		case *events.Connected:
			m.mu.Lock()
			m.connected = true
			hasSession := m.client.Store.ID != nil
			m.mu.Unlock()
			if hasSession {
				m.setState("connected", "")
			} else {
				// Koneksi websocket pra-login (alur QR / pairing): jangan tandai
				// sesi sebagai "connected" sebelum perangkat benar-benar tertaut.
				m.mu.Lock()
				if m.state == "" || m.state == "disconnected" {
					m.state = "connecting"
					m.lastEvent = time.Now()
				}
				m.mu.Unlock()
			}
			m.recordEvent("connected", "terhubung ke WhatsApp")
		case *events.Disconnected:
			m.mu.Lock()
			m.connected = false
			state := m.state
			m.mu.Unlock()
			if state != "error" {
				// Pesan error terakhir (mis. kode pairing gagal) dipertahankan
				// sampai pengguna mencoba lagi.
				m.setState("disconnected", "")
			}
			m.recordEvent("disconnected", "terputus dari WhatsApp")
		case *events.StreamReplaced:
			m.mu.Lock()
			m.connected = false
			m.mu.Unlock()
			m.setState("disconnected", "stream digantikan instance lain")
			m.recordEvent("stream_replaced", "stream digantikan instance lain")
		case *events.LoggedOut:
			m.mu.Lock()
			m.connected = false
			m.mu.Unlock()
			m.setState("logged_out", "bot dikeluarkan dari perangkat tertaut")
			m.recordEvent("logged_out", "WhatsApp logout: "+v.Reason.String())
		case *events.KeepAliveTimeout:
			m.onKeepAliveTimeout(v)
		case *events.KeepAliveRestored:
			m.onKeepAliveRestored()
		case *events.ConnectFailure:
			m.onConnectFailure(v)
		case *events.TemporaryBan:
			m.onTemporaryBan(v)
		case *events.ClientOutdated:
			m.onClientOutdated()
		case *events.CATRefreshError:
			m.onCATRefreshError(v)
		case *events.StreamError:
			m.onStreamError(v)
		case *events.OfflineSyncPreview:
			m.onOfflineSyncPreview(v)
		case *events.OfflineSyncCompleted:
			m.onOfflineSyncCompleted(v)
		case *events.ManualLoginReconnect:
			m.onManualLoginReconnect()
		case *events.PairSuccess:
			m.onPairSuccess(v)
		case *events.PairError:
			m.onPairError(v)

		// Pesan & receipt
		case *events.Message:
			m.onMessage(v)
		case *events.Receipt:
			m.onReceipt(v)
		case *events.UndecryptableMessage:
			m.onUndecryptableMessage(v)
		case *events.MediaRetry:
			m.onMediaRetry(v)

		// Panggilan
		case *events.CallOffer:
			m.onCallOffer(v)
		case *events.CallAccept:
			m.onCallAccept(v)
		case *events.CallPreAccept:
			m.onCallPreAccept(v)
		case *events.CallTransport:
			m.onCallTransport(v)
		case *events.CallOfferNotice:
			m.onCallOfferNotice(v)
		case *events.CallRelayLatency:
			m.onCallRelayLatency(v)
		case *events.CallTerminate:
			m.onCallTerminate(v)
		case *events.CallReject:
			m.onCallReject(v)
		case *events.UnknownCallEvent:
			m.onUnknownCallEvent(v)
		case *events.FBCallEvent:
			m.onFBCallEvent(v)

		// Presence & profil
		case *events.Presence:
			m.onPresence(v)
		case *events.ChatPresence:
			m.onChatPresence(v)
		case *events.Picture:
			m.onPicture(v)
		case *events.UserAbout:
			m.onUserAbout(v)
		case *events.IdentityChange:
			m.onIdentityChange(v)

		// Grup
		case *events.GroupInfo:
			m.onGroupInfo(v)
		case *events.JoinedGroup:
			m.onJoinedGroup(v)

		// Blokir & privasi
		case *events.Blocklist:
			m.onBlocklist(v)
		case *events.BlocklistChange:
			m.onBlocklistChange(v)
		case *events.PrivacySettings:
			m.onPrivacySettings(v)

		// Sinkronisasi riwayat & newsletter
		case *events.HistorySync:
			m.onHistorySync(v)
		case *events.NewsletterMessageMeta:
			m.onNewsletterMessage(v)
		case *events.NewsletterJoin:
			m.onNewsletterJoin(v)
		case *events.NewsletterLeave:
			m.onNewsletterLeave(v)
		case *events.NewsletterMuteChange:
			m.onNewsletterMuteChange(v)
		case *events.NewsletterMilestone:
			m.onNewsletterMilestone(v)
		case *events.NewsletterLiveUpdate:
			m.onNewsletterLiveUpdate(v)

		// App state
		case *events.Contact:
			m.onAppStateContact(v)
		case *events.PushName:
			m.onAppStatePushName(v)
		case *events.BusinessName:
			m.onAppStateBusinessName(v)
		case *events.Pin:
			m.onAppStatePin(v)
		case *events.Star:
			m.onAppStateStar(v)
		case *events.DeleteForMe:
			m.onAppStateDeleteForMe(v)
		case *events.Mute:
			m.onAppStateMute(v)
		case *events.Archive:
			m.onAppStateArchive(v)
		case *events.MarkChatAsRead:
			m.onAppStateMarkChatAsRead(v)
		case *events.ClearChat:
			m.onAppStateClearChat(v)
		case *events.DeleteChat:
			m.onAppStateDeleteChat(v)
		case *events.PushNameSetting:
			m.onAppStatePushNameSetting(v)
		case *events.UnarchiveChatsSetting:
			m.onAppStateUnarchiveChatsSetting(v)
		case *events.UserStatusMute:
			m.onAppStateUserStatusMute(v)
		case *events.LabelEdit:
			m.onAppStateLabelEdit(v)
		case *events.LabelAssociationChat:
			m.onAppStateLabelAssociationChat(v)
		case *events.LabelAssociationMessage:
			m.onAppStateLabelAssociationMessage(v)
		case *events.AppState:
			m.onAppState(v)
		case *events.AppStateSyncComplete:
			m.onAppStateSyncComplete(v)
		case *events.AppStateSyncError:
			m.onAppStateSyncError(v)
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

// onMessage menangani pesan masuk: parsing semua jenis pesan, dekripsi poll
// vote / reaction terenkripsi bila terhubung, penyimpanan ke inbox_messages,
// lalu pencatatan event lengkap (buffer + webhook).
func (m *Manager) onMessage(v *events.Message) {
	if v == nil {
		return
	}
	var pollVote *waE2E.PollVoteMessage
	if v.Message != nil && m.client.IsConnected() {
		// Dekripsi isi pesan terenkripsi khusus yang tidak bisa dibaca tanpa client.
		if v.Message.GetPollUpdateMessage() != nil {
			if vote, err := m.client.DecryptPollVote(context.Background(), v); err == nil && vote != nil {
				pollVote = vote
			}
		}
		if v.Message.GetEncReactionMessage() != nil {
			if react, err := m.client.DecryptReaction(context.Background(), v); err == nil && react != nil {
				msgCopy := proto.Clone(v.Message).(*waE2E.Message)
				msgCopy.EncReactionMessage = nil
				msgCopy.ReactionMessage = react
				v.Message = msgCopy
			}
		}
		if v.Message.GetEncCommentMessage() != nil {
			if comment, err := m.client.DecryptComment(context.Background(), v); err == nil && comment != nil {
				msgCopy := proto.Clone(v.Message).(*waE2E.Message)
				msgCopy.EncCommentMessage = nil
				if msgCopy.CommentMessage == nil {
					msgCopy.CommentMessage = &waE2E.CommentMessage{
						TargetMessageKey: v.Message.GetEncCommentMessage().GetTargetMessageKey(),
						Message:          comment,
					}
				}
				v.Message = msgCopy
			}
		}
	}
	ev := m.onMessageEvent(v, pollVote)
	m.mu.RLock()
	d := m.webhook
	m.mu.RUnlock()
	if d != nil {
		d.Enqueue(ev)
	}
}

// onMessageEvent memproses pesan menjadi Event lengkap, menyimpannya ke
// tabel inbox_messages, dan menambahkannya ke buffer event.
func (m *Manager) onMessageEvent(v *events.Message, pollVote *waE2E.PollVoteMessage) Event {
	parsed := parseIncomingMessageWithVote(v, pollVote)
	info := v.Info

	data := map[string]any{
		"message_type": parsed.MessageType,
		"chat":         info.Chat.String(),
		"sender":       info.Sender.String(),
	}
	if !info.SenderAlt.IsEmpty() {
		data["sender_alt"] = info.SenderAlt.String()
	}
	if info.PushName != "" {
		data["push_name"] = info.PushName
	}
	if info.ID != "" {
		data["message_id"] = string(info.ID)
	}
	if !info.Timestamp.IsZero() {
		data["timestamp"] = eventTime(info.Timestamp)
	}
	if info.IsGroup {
		data["is_group"] = true
	}
	if info.IsFromMe {
		data["is_from_me"] = true
	}
	if info.Type != "" {
		data["info_type"] = info.Type
	}
	if info.Category != "" {
		data["category"] = info.Category
	}
	if info.MediaType != "" {
		data["media_type"] = info.MediaType
	}
	if info.Edit != "" {
		data["edit"] = string(info.Edit)
	}
	if v.IsEphemeral {
		data["is_ephemeral"] = true
	}
	if v.IsViewOnce {
		data["is_view_once"] = true
	}
	if parsed.Caption != "" {
		data["caption"] = parsed.Caption
	}
	if parsed.Filename != "" {
		data["filename"] = parsed.Filename
	}
	if parsed.MimeType != "" {
		data["mimetype"] = parsed.MimeType
	}
	if parsed.MediaType != "" {
		data["parsed_media_type"] = parsed.MediaType
	}
	if parsed.IsViewOnce {
		data["is_view_once"] = true
	}
	if parsed.IsEphemeral {
		data["is_ephemeral"] = true
	}
	if parsed.IsEdit {
		data["is_edit"] = true
	}
	if len(parsed.Detail) > 0 {
		data["detail"] = parsed.Detail
	}

	text := parsed.Text
	if text == "" {
		if parsed.Caption != "" {
			text = parsed.Caption
		} else if parsed.Filename != "" {
			text = "[" + parsed.MessageType + "] " + parsed.Filename
		} else {
			text = "[" + parsed.MessageType + "]"
		}
	}

	ev := Event{
		Type:        "message",
		Text:        fmt.Sprintf("%s: %s", info.Sender.String(), text),
		MessageType: parsed.MessageType,
		Chat:        info.Chat.String(),
		Sender:      info.Sender.String(),
		SenderAlt:   info.SenderAlt.String(),
		PushName:    info.PushName,
		MessageID:   string(info.ID),
		IsGroup:     info.IsGroup,
		IsFromMe:    info.IsFromMe,
		Payload:     data,
	}
	if !info.Timestamp.IsZero() {
		ev.Time = eventTime(info.Timestamp)
	}

	if m.db != nil {
		inbox := InboxMessage{
			MessageID:   string(info.ID),
			Chat:        info.Chat.String(),
			Sender:      info.Sender.String(),
			SenderAlt:   info.SenderAlt.String(),
			PushName:    info.PushName,
			Timestamp:   ev.Time,
			IsGroup:     info.IsGroup,
			IsFromMe:    info.IsFromMe,
			MessageType: parsed.MessageType,
			Text:        parsed.Text,
			Caption:     parsed.Caption,
			Filename:    parsed.Filename,
			MimeType:    parsed.MimeType,
		}
		if seq, err := m.insertInbox(inbox, v.Message); err == nil {
			ev.Payload["seq"] = seq
			ev.Payload["inbox_seq"] = seq
		} else {
			m.log.Errorf("gagal menyimpan pesan masuk: %v", err)
		}
		if parsed.MessageType != "reaction" {
			unread := 0
			if !info.IsFromMe {
				unread = 1
			}
			m.touchChat(info.Chat.String(), info.Sender.String(), info.PushName, parsed.MessageType, text, ev.Time, info.IsFromMe, unread)
		}
	}

	stored := m.events.AddEvent(ev)
	return stored
}

// enqueueEvent mengirim event ke webhook dan buffer sekaligus.
func (m *Manager) enqueueEvent(ev Event) Event {
	stored := m.events.AddEvent(ev)
	m.mu.RLock()
	d := m.webhook
	m.mu.RUnlock()
	if d != nil {
		d.Enqueue(stored)
	}
	return stored
}

func (m *Manager) setState(state, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = state
	m.lastError = errMsg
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

// Disconnect memutus koneksi tanpa logout sekaligus menghentikan alur QR aktif.
func (m *Manager) Disconnect() {
	m.qrMu.Lock()
	sess := m.detachQR()
	m.qrMu.Unlock()
	if sess != nil {
		sess.cancel()
	}
	if m.client != nil && m.client.IsConnected() {
		m.client.Disconnect()
	}
	m.mu.Lock()
	m.qrCode = ""
	m.qrPNG = nil
	m.pairCode = ""
	if m.qrEvent == "waiting" || m.qrEvent == "code" {
		m.qrEvent = "stopped"
		m.qrMessage = "QR dihentikan. Klik \"Tampilkan QR\" untuk memulai lagi."
	}
	m.mu.Unlock()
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
	Proxy      string `json:"proxy,omitempty"`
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
		Proxy:      m.GetProxy(),
		UptimeSecs: int64(time.Since(m.startedAt).Seconds()),
	}
	if st.Connected && st.LoggedIn && st.State != "connected" {
		st.State = "connected"
	}
	if !st.LoggedIn && st.State == "connected" {
		// Websocket bisa tersambung sebelum login (QR / pairing); state itu
		// bukan sesi WhatsApp yang siap dipakai.
		st.State = "connecting"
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
