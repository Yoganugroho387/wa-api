// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Bantuan format waktu dan ID batch.
func nowRFC3339() string {
	return time.Now().Format(time.RFC3339)
}

// newBatchID membuat ID batch acak berawalan "batch-".
func newBatchID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("batch-%d", time.Now().UnixNano())
	}
	return "batch-" + hex.EncodeToString(b)
}

// QueueItem adalah satu pesan teks yang menunggu dikirim oleh antrean.
type QueueItem struct {
	Seq     int64  `json:"seq"`
	To      string `json:"to"`
	Message string `json:"message"`
	ReplyTo string `json:"reply_to,omitempty"`
	// Resumed menandai item yang dimuat ulang dari database setelah server restart.
	// Item seperti ini menunggu koneksi WhatsApp siap sebelum dianggap gagal.
	Resumed bool `json:"resumed,omitempty"`
	// Prepared menandai Message sudah berisi konten final (dengan watermark)
	// sehingga tidak perlu diterapkan watermark lagi.
	Prepared bool `json:"-"`
}

// QueueStats adalah status runtime antrean pesan.
type QueueStats struct {
	Running   bool   `json:"running"`
	Buffered  int    `json:"buffered"`
	Resumed   int    `json:"resumed"`
	Processed int    `json:"processed"`
	Sent      int    `json:"sent"`
	Failed    int    `json:"failed"`
	LastError string `json:"last_error,omitempty"`
	StartedAt string `json:"started_at,omitempty"`
}

// MessageQueue memproses pesan teks yang dikirim secara async (POST /api/send/async).
// Item disimpan di tabel messages dengan status pending, lalu dikirim satu per satu
// dengan jeda agar tidak diblokir WhatsApp.
type MessageQueue struct {
	mgr     *Manager
	mu      sync.Mutex
	cond    *sync.Cond
	items   []QueueItem
	closed  bool
	running bool
	delay   time.Duration
	stats   QueueStats
	doneCh  chan struct{}
}

// newMessageQueue membuat antrean pesan, memuat ulang item pending dari database
// (resume setelah restart), lalu menjalankan worker.
func newMessageQueue(m *Manager) *MessageQueue {
	q := &MessageQueue{mgr: m, delay: 1500 * time.Millisecond, doneCh: make(chan struct{})}
	q.cond = sync.NewCond(&q.mu)
	q.stats.Resumed = q.loadPendingFromDB(true)
	go q.worker()
	return q
}

// loadPendingFromDB memuat baris berstatus pending dari database ke memori bila belum ada.
// Mengembalikan jumlah item yang ditambahkan.
func (q *MessageQueue) loadPendingFromDB(resumed bool) int {
	rows := q.mgr.listPendingMessages()
	return q.loadRows(rows, resumed)
}

// loadRows memasukkan baris pesan (status pending) ke antrean bila belum ada di memori.
func (q *MessageQueue) loadRows(rows []StoredMessage, resumed bool) int {
	if len(rows) == 0 {
		return 0
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	exists := make(map[int64]bool, len(q.items))
	for _, it := range q.items {
		exists[it.Seq] = true
	}
	added := 0
	for _, row := range rows {
		if exists[row.Seq] {
			continue
		}
		// Konten di database sudah memuat watermark; tandai Prepared agar
		// watermark tidak ditambahkan dua kali saat dikirim.
		q.items = append(q.items, QueueItem{
			Seq:      row.Seq,
			To:       row.To,
			Message:  row.Content,
			ReplyTo:  row.ReplyTo,
			Resumed:  resumed,
			Prepared: true,
		})
		added++
	}
	q.stats.Buffered = len(q.items)
	return added
}

// SetDelay mengatur jeda antar pesan (default 1500 ms).
func (q *MessageQueue) SetDelay(d time.Duration) {
	if d < 0 {
		d = 0
	}
	q.mu.Lock()
	q.delay = d
	q.mu.Unlock()
}

// Enqueue memasukkan pesan teks ke antrean dan menyimpannya sebagai pending di database.
// Mengembalikan seq (primary key di tabel messages) untuk dipantau lewat GET /api/messages/{id}.
func (q *MessageQueue) Enqueue(to, message, replyTo string) (int64, error) {
	to = strings.TrimSpace(to)
	message = strings.TrimSpace(message)
	if to == "" {
		return 0, errors.New("tujuan (to) wajib diisi")
	}
	if message == "" {
		return 0, errors.New("pesan (message) wajib diisi")
	}

	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return 0, errors.New("antrean sedang berhenti")
	}
	q.mu.Unlock()

	content := q.mgr.applyWatermark(message)
	seq, err := q.mgr.insertPending(to, "text", content, strings.TrimSpace(replyTo), "")
	if err != nil {
		return 0, fmt.Errorf("gagal menyimpan antrean: %w", err)
	}

	q.mu.Lock()
	q.items = append(q.items, QueueItem{Seq: seq, To: to, Message: message, ReplyTo: strings.TrimSpace(replyTo)})
	q.stats.Buffered = len(q.items)
	q.mu.Unlock()
	q.cond.Signal()
	return seq, nil
}

// Retry mengembalikan baris failed (seq > 0: baris tersebut; seq == 0: semua failed)
// menjadi pending lalu memasukkannya kembali ke antrean.
// Mengembalikan jumlah pesan yang masuk antrean.
func (q *MessageQueue) Retry(seq int64) (int, error) {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return 0, errors.New("antrean sedang berhenti")
	}
	q.mu.Unlock()

	if seq > 0 {
		if msg, found := q.mgr.GetMessage(fmt.Sprintf("%d", seq)); !found || msg.Seq != seq {
			return 0, errors.New("pesan dengan seq tersebut tidak ditemukan")
		}
	}
	n, err := q.mgr.resetFailedToQueue(seq)
	if err != nil {
		return 0, fmt.Errorf("gagal reset status antrean: %w", err)
	}
	if n == 0 {
		return 0, nil
	}
	// Muat ulang seluruh baris pending agar urutan seq tetap terjaga
	// (baris yang di-retry bisa lebih lama dari item yang sedang menunggu).
	added := q.loadPendingFromDB(false)
	if added > 0 {
		q.cond.Broadcast()
	}
	return added, nil
}

// Stats mengembalikan status antrean saat ini.
func (q *MessageQueue) Stats() QueueStats {
	q.mu.Lock()
	defer q.mu.Unlock()
	st := q.stats
	st.Buffered = len(q.items)
	q.running = q.stats.Running
	return st
}

// Pending mengembalikan daftar item yang masih menunggu di memori.
func (q *MessageQueue) Pending() []QueueItem {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]QueueItem, len(q.items))
	copy(out, q.items)
	return out
}

// Stop menghentikan worker setelah item saat ini selesai diproses.
// Item pending yang belum terkirim tetap tersimpan di database dan akan
// dilanjutkan (resume) saat server dijalankan lagi.
func (q *MessageQueue) Stop() {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.closed = true
	q.cond.Broadcast()
	q.mu.Unlock()
}

// worker memproses antrean satu per satu.
func (q *MessageQueue) worker() {
	defer close(q.doneCh)
	for {
		q.mu.Lock()
		for len(q.items) == 0 && !q.closed {
			q.cond.Wait()
		}
		if q.closed && len(q.items) == 0 {
			q.stats.Running = false
			q.mu.Unlock()
			return
		}
		item := q.items[0]
		q.items = q.items[1:]
		q.stats.Running = true
		q.stats.Buffered = len(q.items)
		delay := q.delay
		if q.stats.StartedAt == "" {
			q.stats.StartedAt = nowRFC3339()
		}
		q.mu.Unlock()

		q.process(item)

		// Jeda sebelum item berikutnya bila masih ada antrean.
		q.mu.Lock()
		more := len(q.items) > 0
		q.mu.Unlock()
		if more && delay > 0 {
			time.Sleep(delay)
		}
	}
}

// waitReady menunggu client tersambung untuk item yang dimuat ulang dari database
// (mis. saat server baru start dan WhatsApp sedang connecting).
// Bila perangkat belum pernah login (Store.ID nil) tidak ada yang ditunggu.
// Mengembalikan false bila antrean dihentikan atau waktu tunggu habis.
func (q *MessageQueue) waitReady(maxWait time.Duration) bool {
	if q.mgr.client == nil || q.mgr.client.Store.ID == nil {
		return false
	}
	deadline := time.Now().Add(maxWait)
	for {
		if q.mgr.client.IsConnected() {
			return true
		}
		q.mu.Lock()
		closed := q.closed
		q.mu.Unlock()
		if closed || time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// process mengirim satu item antrean lalu memperbarui riwayat.
func (q *MessageQueue) process(item QueueItem) {
	m := q.mgr
	if !m.client.IsConnected() {
		if item.Resumed && q.waitReady(2*time.Minute) {
			// lanjut kirim setelah tersambung
		} else {
			errMsg := ErrNotLoggedIn.Error()
			m.markMessageSent(item.Seq, "", "", errMsg)
			q.finish(false, errMsg)
			return
		}
	}
	var reply *ReplyInfo
	if item.ReplyTo != "" {
		reply = &ReplyInfo{MessageID: item.ReplyTo}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	var (
		res map[string]any
		err error
	)
	if item.Prepared {
		res, err = m.sendTextContent(ctx, item.To, item.Message, reply, "", item.Seq)
	} else {
		res, err = m.sendText(ctx, item.To, item.Message, reply, "", item.Seq)
	}
	cancel()
	if err != nil {
		m.markMessageSent(item.Seq, "", "", err.Error())
		q.finish(false, err.Error())
		return
	}
	id, _ := res["id"].(string)
	toJID, _ := res["to"].(string)
	m.markMessageSent(item.Seq, id, toJID, "")
	q.finish(true, "")
	m.recordEvent("async_sent", fmt.Sprintf("%s: %s (%s)", toJID, id, "sent"))
}

func (q *MessageQueue) finish(success bool, errMsg string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.stats.Processed++
	if success {
		q.stats.Sent++
		q.stats.LastError = ""
	} else {
		q.stats.Failed++
		q.stats.LastError = errMsg
	}
}

// Manager.Queue mengembalikan antrean pesan manager.
func (m *Manager) Queue() *MessageQueue {
	return m.queue
}

// QueueStats mengembalikan status antrean pesan.
func (m *Manager) QueueStats() QueueStats {
	if m.queue == nil {
		return QueueStats{}
	}
	return m.queue.Stats()
}

// SendAsync memasukkan pesan teks ke antrean pengiriman async.
func (m *Manager) SendAsync(to, message, replyTo string) (map[string]any, error) {
	if m.queue == nil {
		return nil, errors.New("antrean tidak tersedia")
	}
	seq, err := m.queue.Enqueue(to, message, replyTo)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"queued": true,
		"seq":    seq,
		"id":     fmt.Sprintf("%d", seq),
		"to":     to,
		"status": "pending",
		"stats":  m.queue.Stats(),
	}, nil
}

// RetryQueue memasukkan kembali pesan failed ke antrean.
// seq > 0 untuk satu pesan, seq == 0 untuk semua pesan failed.
func (m *Manager) RetryQueue(seq int64) (map[string]any, error) {
	if m.queue == nil {
		return nil, errors.New("antrean tidak tersedia")
	}
	n, err := m.queue.Retry(seq)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"requeued": n,
		"seq":      seq,
		"stats":    m.queue.Stats(),
	}, nil
}
