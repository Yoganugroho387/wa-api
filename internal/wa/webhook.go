// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Webhook default untuk retry dan batas antrean.
const (
	WebhookDefaultTimeout     = 10 * time.Second
	WebhookDefaultMaxQueue    = 256
	WebhookDefaultMaxLogs     = 1000
	webhookMaxResponseReadLen = 512
)

// WebhookRetryDelays adalah jeda antar percobaan ulang (awal -> akhir).
// Total percobaan = 1 kirim awal + 3 retry (2s, 5s, 15s).
var WebhookRetryDelays = []time.Duration{
	2 * time.Second,
	5 * time.Second,
	15 * time.Second,
}

// WebhookPayload adalah isi body JSON yang dikirim ke WEBHOOK_URL.
type WebhookPayload struct {
	EventID   string `json:"event_id"`
	Type      string `json:"type"`
	Text      string `json:"text"`
	Time      string `json:"time"`
	Timestamp int64  `json:"timestamp"`
	Account   string `json:"account,omitempty"`
	// Data berisi detail terstruktur event (mis. chat, sender, message_id,
	// message_type, atau payload khusus seperti call/receipt/group). Opsional.
	Data map[string]any `json:"data,omitempty"`
}

// WebhookStats adalah status runtime pengiriman webhook.
type WebhookStats struct {
	Enabled       bool     `json:"enabled"`
	URL           string   `json:"url,omitempty"`
	Signed        bool     `json:"signed"`
	Events        []string `json:"events,omitempty"` // kosong = semua tipe event
	Queued        int      `json:"queued"`
	Sent          int      `json:"sent"`
	Failed        int      `json:"failed"`
	Retried       int      `json:"retried"`
	Dropped       int      `json:"dropped"`
	Skipped       int      `json:"skipped"` // disaring oleh WEBHOOK_EVENTS
	LastStatus    int      `json:"last_status,omitempty"`
	LastError     string   `json:"last_error,omitempty"`
	LastSuccessAt string   `json:"last_success_at,omitempty"`
	LastAttemptAt string   `json:"last_attempt_at,omitempty"`
}

// WebhookLog adalah satu baris riwayat pengiriman webhook (tabel webhook_logs).
type WebhookLog struct {
	Seq        int64  `json:"seq"`
	EventID    string `json:"event_id"`
	Type       string `json:"type"`
	Text       string `json:"text"`
	URL        string `json:"url,omitempty"`
	Status     string `json:"status"` // pending | sent | dead
	Attempts   int    `json:"attempts"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Error      string `json:"error,omitempty"`
	Payload    string `json:"payload,omitempty"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

// WebhookLogStore menerima notifikasi siklus hidup pengiriman webhook
// agar status pengiriman bisa disimpan (upsert) di database.
type WebhookLogStore interface {
	// WebhookLogQueued dipanggil saat event masuk antrean webhook (status pending).
	WebhookLogQueued(p WebhookPayload, url string)
	// WebhookLogAttempt dipanggil setiap selesai satu percobaan POST.
	// final=true berarti tidak ada percobaan ulang lagi; success=true berarti berhasil.
	WebhookLogAttempt(p WebhookPayload, attempts, httpStatus int, errText string, final, success bool)
}

// ParseWebhookEvents memecah WEBHOOK_EVENTS (pisah koma) menjadi daftar tipe event.
// Hasil kosong atau "*" berarti semua tipe event dikirim.
func ParseWebhookEvents(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(strings.ToLower(part))
		if part == "" {
			continue
		}
		if part == "*" {
			return nil
		}
		out = append(out, part)
	}
	return out
}

// WebhookDispatcher mengirim event WhatsApp ke URL webhook lewat antrean di memori.
// Pengiriman berjalan di goroutine terpisah agar tidak memblokir handler WhatsApp.
type WebhookDispatcher struct {
	mu      sync.Mutex
	enabled bool
	url     string
	secret  string
	account string
	events  map[string]bool // nil = semua event
	queue   chan WebhookPayload
	client  *http.Client
	timeout time.Duration
	delays  []time.Duration
	stats   WebhookStats
	seq     uint64
	store   WebhookLogStore
}

// NewWebhookDispatcher membuat dispatcher baru yang menerima semua tipe event.
// Jika url kosong, webhook nonaktif (event tidak dikirim).
func NewWebhookDispatcher(url, secret string) *WebhookDispatcher {
	return NewWebhookDispatcherWithEvents(url, secret, "")
}

// NewWebhookDispatcherWithEvents membuat dispatcher baru dengan filter tipe event
// (format WEBHOOK_EVENTS: "message,receipt"; kosong atau "*" = semua).
func NewWebhookDispatcherWithEvents(url, secret, rawEvents string) *WebhookDispatcher {
	d := &WebhookDispatcher{
		url:     strings.TrimSpace(url),
		secret:  strings.TrimSpace(secret),
		queue:   make(chan WebhookPayload, WebhookDefaultMaxQueue),
		client:  &http.Client{},
		timeout: WebhookDefaultTimeout,
		delays:  WebhookRetryDelays,
	}
	if evs := ParseWebhookEvents(rawEvents); len(evs) > 0 {
		d.events = make(map[string]bool, len(evs))
		for _, e := range evs {
			d.events[e] = true
		}
		d.stats.Events = evs
	}
	d.enabled = d.url != ""
	d.stats.Enabled = d.enabled
	d.stats.URL = d.url
	d.stats.Signed = d.secret != ""
	if d.enabled {
		go d.worker()
	}
	return d
}

// SetStore memasang penyimpan riwayat pengiriman webhook.
func (d *WebhookDispatcher) SetStore(store WebhookLogStore) {
	if d == nil {
		return
	}
	d.mu.Lock()
	d.store = store
	d.mu.Unlock()
}

// SetRetryDelays mengatur ulang jeda retry pengiriman webhook (dipakai test atau kustomisasi).
func (d *WebhookDispatcher) SetRetryDelays(delays []time.Duration) {
	if d == nil {
		return
	}
	cp := make([]time.Duration, len(delays))
	copy(cp, delays)
	d.mu.Lock()
	d.delays = cp
	d.mu.Unlock()
}

// SetAccount mengatur nama akun yang disertakan di payload webhook.
func (d *WebhookDispatcher) SetAccount(name string) {
	if d == nil {
		return
	}
	d.mu.Lock()
	d.account = strings.TrimSpace(name)
	d.mu.Unlock()
}

// Enabled menunjukkan apakah webhook aktif.
func (d *WebhookDispatcher) Enabled() bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.enabled
}

// Allows mengembalikan true bila tipe event lolos filter WEBHOOK_EVENTS.
func (d *WebhookDispatcher) Allows(typ string) bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.allowsLocked(typ)
}

func (d *WebhookDispatcher) allowsLocked(typ string) bool {
	if d.events == nil {
		return true
	}
	return d.events[strings.ToLower(strings.TrimSpace(typ))]
}

// Stats mengembalikan snapshot status pengiriman webhook (tanpa secret).
func (d *WebhookDispatcher) Stats() WebhookStats {
	if d == nil {
		return WebhookStats{}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	st := d.stats
	st.Queued = len(d.queue)
	if d.stats.Events != nil {
		st.Events = append([]string(nil), d.stats.Events...)
	}
	return st
}

// Enqueue memasukkan event ke antrean webhook.
// Mengembalikan false bila webhook nonaktif, tipe event disaring, atau antrean penuh.
func (d *WebhookDispatcher) Enqueue(ev Event) bool {
	return d.enqueueEvent(ev, false)
}

// EnqueueForce memasukkan event ke antrean webhook tanpa melewati filter WEBHOOK_EVENTS.
func (d *WebhookDispatcher) EnqueueForce(ev Event) bool {
	return d.enqueueEvent(ev, true)
}

func (d *WebhookDispatcher) enqueueEvent(ev Event, force bool) bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	enabled := d.enabled
	if !enabled {
		d.mu.Unlock()
		return false
	}
	if !force && !d.allowsLocked(ev.Type) {
		d.stats.Skipped++
		d.mu.Unlock()
		return false
	}
	d.seq++
	seq := d.seq
	account := d.account
	d.mu.Unlock()

	ts, _ := time.Parse(time.RFC3339, ev.Time)
	if ts.IsZero() {
		ts = time.Now()
	}
	payload := WebhookPayload{
		EventID:   fmt.Sprintf("%s-%d", ts.Format("20060102150405"), seq),
		Type:      ev.Type,
		Text:      ev.Text,
		Time:      ev.Time,
		Timestamp: ts.Unix(),
		Account:   account,
		Data:      eventData(ev),
	}
	return d.enqueuePayload(payload)
}

// eventData menyusun map detail event untuk field data pada payload webhook.
// Mengembalikan nil bila event tidak memiliki metadata tambahan.
func eventData(ev Event) map[string]any {
	data := map[string]any{}
	if ev.MessageType != "" {
		data["message_type"] = ev.MessageType
	}
	if ev.Chat != "" {
		data["chat"] = ev.Chat
	}
	if ev.Sender != "" {
		data["sender"] = ev.Sender
	}
	if ev.SenderAlt != "" {
		data["sender_alt"] = ev.SenderAlt
	}
	if ev.PushName != "" {
		data["push_name"] = ev.PushName
	}
	if ev.MessageID != "" {
		data["message_id"] = ev.MessageID
	}
	if ev.IsGroup {
		data["is_group"] = true
	}
	if ev.IsFromMe {
		data["is_from_me"] = true
	}
	if ev.Target != "" {
		data["target"] = ev.Target
	}
	for k, v := range ev.Payload {
		data[k] = v
	}
	if len(data) == 0 {
		return nil
	}
	return data
}

// Stop menghentikan worker webhook setelah antrean saat ini selesai diproses.
func (d *WebhookDispatcher) Stop() {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.enabled {
		return
	}
	d.enabled = false
	d.stats.Enabled = false
	close(d.queue)
}

// enqueuePayload memasukkan payload siap kirim ke antrean (dipakai juga oleh retry).
func (d *WebhookDispatcher) enqueuePayload(payload WebhookPayload) bool {
	d.mu.Lock()
	url := d.url
	store := d.store
	d.mu.Unlock()

	select {
	case d.queue <- payload:
		if store != nil {
			store.WebhookLogQueued(payload, url)
		}
		return true
	default:
		d.mu.Lock()
		d.stats.Dropped++
		d.stats.LastError = "antrean webhook penuh"
		d.mu.Unlock()
		return false
	}
}

// Requeue memasukkan ulang payload yang sudah pernah gagal (dead-letter) ke antrean.
func (d *WebhookDispatcher) Requeue(payload WebhookPayload) bool {
	if d == nil || !d.Enabled() {
		return false
	}
	return d.enqueuePayload(payload)
}

// worker memproses antrean webhook satu per satu.
func (d *WebhookDispatcher) worker() {
	for payload := range d.queue {
		d.dispatch(payload)
	}
}

// dispatch mengirim satu payload dengan retry bertahap.
// Mengembalikan true jika berhasil.
func (d *WebhookDispatcher) dispatch(payload WebhookPayload) bool {
	body, err := json.Marshal(payload)
	if err != nil {
		d.mu.Lock()
		d.stats.Failed++
		d.stats.LastError = "gagal encode payload: " + err.Error()
		store := d.store
		d.mu.Unlock()
		if store != nil {
			store.WebhookLogAttempt(payload, 0, 0, "gagal encode payload: "+err.Error(), true, false)
		}
		return false
	}

	sig := ""
	d.mu.Lock()
	if d.secret != "" {
		sig = SignPayload(d.secret, body)
	}
	store := d.store
	d.mu.Unlock()

	attempts := 1 + len(d.delays)
	lastStatus := 0
	lastErr := ""
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			d.mu.Lock()
			d.stats.Retried++
			delay := d.delays[attempt-1]
			d.mu.Unlock()
			time.Sleep(delay)
		}
		status, err := d.post(body, sig)
		lastStatus = status
		d.mu.Lock()
		d.stats.LastStatus = status
		d.stats.LastAttemptAt = time.Now().Format(time.RFC3339)
		attemptNo := attempt + 1
		if err == nil {
			d.stats.Sent++
			d.stats.LastError = ""
			d.stats.LastSuccessAt = time.Now().Format(time.RFC3339)
			d.mu.Unlock()
			if store != nil {
				store.WebhookLogAttempt(payload, attemptNo, status, "", true, true)
			}
			return true
		}
		lastErr = err.Error()
		d.stats.LastError = lastErr
		d.mu.Unlock()
		if store != nil && attempt < attempts-1 {
			store.WebhookLogAttempt(payload, attemptNo, status, lastErr, false, false)
		}
	}

	d.mu.Lock()
	d.stats.Failed++
	attemptNo := attempts
	d.mu.Unlock()
	if store != nil {
		store.WebhookLogAttempt(payload, attemptNo, lastStatus, lastErr, true, false)
	}
	return false
}

// post mengirim satu kali POST ke webhook URL.
func (d *WebhookDispatcher) post(body []byte, sig string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), d.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.url, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("URL webhook tidak valid: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "wa-api-webhook/1.0")
	if sig != "" {
		req.Header.Set("X-WA-Signature", "sha256="+sig)
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, webhookMaxResponseReadLen))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("webhook membalas HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

// SignPayload menghitung HMAC SHA-256 (hex) dari body mentah dengan secret.
func SignPayload(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature memeriksa header X-WA-Signature ("sha256=<hex>").
func VerifyWebhookSignature(secret string, body []byte, signature string) bool {
	signature = strings.TrimSpace(signature)
	signature = strings.TrimPrefix(signature, "sha256=")
	expected := SignPayload(secret, body)
	return hmac.Equal([]byte(strings.ToLower(signature)), []byte(expected))
}
