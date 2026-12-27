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
}

// WebhookStats adalah status runtime pengiriman webhook.
type WebhookStats struct {
	Enabled       bool   `json:"enabled"`
	URL           string `json:"url,omitempty"`
	Signed        bool   `json:"signed"`
	Queued        int    `json:"queued"`
	Sent          int    `json:"sent"`
	Failed        int    `json:"failed"`
	Retried       int    `json:"retried"`
	Dropped       int    `json:"dropped"`
	LastStatus    int    `json:"last_status,omitempty"`
	LastError     string `json:"last_error,omitempty"`
	LastSuccessAt string `json:"last_success_at,omitempty"`
	LastAttemptAt string `json:"last_attempt_at,omitempty"`
}

// WebhookDispatcher mengirim event WhatsApp ke URL webhook lewat antrean di memori.
// Pengiriman berjalan di goroutine terpisah agar tidak memblokir handler WhatsApp.
type WebhookDispatcher struct {
	mu      sync.Mutex
	enabled bool
	url     string
	secret  string
	queue   chan WebhookPayload
	client  *http.Client
	timeout time.Duration
	delays  []time.Duration
	stats   WebhookStats
	seq     uint64
}

// NewWebhookDispatcher membuat dispatcher baru.
// Jika url kosong, webhook nonaktif (event tidak dikirim).
func NewWebhookDispatcher(url, secret string) *WebhookDispatcher {
	d := &WebhookDispatcher{
		url:     strings.TrimSpace(url),
		secret:  strings.TrimSpace(secret),
		queue:   make(chan WebhookPayload, WebhookDefaultMaxQueue),
		client:  &http.Client{},
		timeout: WebhookDefaultTimeout,
		delays:  WebhookRetryDelays,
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

// Enabled menunjukkan apakah webhook aktif.
func (d *WebhookDispatcher) Enabled() bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.enabled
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
	return st
}

// Enqueue memasukkan event ke antrean webhook.
// Mengembalikan false bila webhook nonaktif atau antrean penuh (event dibuang).
func (d *WebhookDispatcher) Enqueue(ev Event) bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	enabled := d.enabled
	if !enabled {
		d.mu.Unlock()
		return false
	}
	d.seq++
	seq := d.seq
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
	}

	select {
	case d.queue <- payload:
		return true
	default:
		d.mu.Lock()
		d.stats.Dropped++
		d.stats.LastError = "antrean webhook penuh"
		d.mu.Unlock()
		return false
	}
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
		d.mu.Unlock()
		return false
	}

	sig := ""
	d.mu.Lock()
	if d.secret != "" {
		sig = SignPayload(d.secret, body)
	}
	d.mu.Unlock()

	attempts := 1 + len(d.delays)
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			d.mu.Lock()
			d.stats.Retried++
			d.mu.Unlock()
			time.Sleep(d.delays[attempt-1])
		}
		status, err := d.post(body, sig)
		d.mu.Lock()
		d.stats.LastStatus = status
		d.stats.LastAttemptAt = time.Now().Format(time.RFC3339)
		if err == nil {
			d.stats.Sent++
			d.stats.LastError = ""
			d.stats.LastSuccessAt = time.Now().Format(time.RFC3339)
			d.mu.Unlock()
			return true
		}
		d.stats.LastError = err.Error()
		d.mu.Unlock()
	}

	d.mu.Lock()
	d.stats.Failed++
	d.mu.Unlock()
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
