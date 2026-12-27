// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// ---- Fitur 1: resume antrean setelah restart + retry failed ----

func TestQueueResumesPendingAfterRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "wa.db")

	// Sesi pertama: buat baris pending di database lalu "mati" tanpa diproses.
	m1, err := NewManager(dbPath, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	m1.queue.Stop()
	seq, err := m1.insertPending("628111", "text", "Halo dari sebelum restart\n\nDikirim via WA API by Yoganugroho387", "", "")
	if err != nil {
		t.Fatalf("insertPending error: %v", err)
	}
	m1.Close()

	// Sesi kedua (restart): antrean harus memuat ulang baris pending.
	m2, err := NewManager(dbPath, "")
	if err != nil {
		t.Fatalf("NewManager restart error: %v", err)
	}
	defer m2.Close()
	m2.SetWatermark("Dikirim via WA API by Yoganugroho387")
	st := m2.QueueStats()
	if st.Resumed != 1 {
		t.Fatalf("stats.Resumed = %d, want 1 (%+v)", st.Resumed, st)
	}
	pending := m2.Queue().Pending()
	found := false
	for _, it := range pending {
		if it.Seq == seq {
			found = true
			if it.Message != "Halo dari sebelum restart\n\nDikirim via WA API by Yoganugroho387" {
				t.Fatalf("konten hasil resume harus memuat watermark asli, message = %q", it.Message)
			}
			if !it.Resumed || !it.Prepared {
				t.Fatalf("item hasil resume harus ditandai Resumed dan Prepared: %+v", it)
			}
		}
	}
	if !found {
		t.Fatalf("item seq %d tidak ada di daftar pending: %+v", seq, pending)
	}
	// Item lama akan gagal karena belum login; pastikan baris tidak terduplikasi.
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		items, total := m2.ListMessages(10, 0, "", "", "")
		if total == 1 && items[0].Status == "failed" {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	items, total := m2.ListMessages(10, 0, "", "", "")
	t.Fatalf("baris pending lama harus menjadi failed tanpa duplikat: total=%d items=%+v", total, items)
}

func TestQueueRetryFailedMessages(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	m.queue.SetDelay(5 * time.Millisecond)

	// Enqueue saat belum login: item gagal.
	seq, err := m.queue.Enqueue("628111", "Halo", "")
	if err != nil {
		t.Fatalf("Enqueue error: %v", err)
	}
	waitFor(t, 3*time.Second, func() bool { return m.QueueStats().Failed == 1 })

	// Retry satu seq.
	res, err := m.RetryQueue(seq)
	if err != nil {
		t.Fatalf("RetryQueue error: %v", err)
	}
	if res["requeued"] != 1 {
		t.Fatalf("requeued = %v, want 1", res["requeued"])
	}
	// Setelah diproses lagi (masih belum login) harus gagal lagi dan tetap 1 baris.
	waitFor(t, 3*time.Second, func() bool { return m.QueueStats().Failed >= 2 })
	items, total := m.ListMessages(10, 0, "", "", "")
	if total != 1 || items[0].Seq != seq || items[0].Status != "failed" {
		t.Fatalf("riwayat setelah retry = total %d items %+v", total, items)
	}

	// Retry seq yang tidak ada -> error.
	if _, err := m.RetryQueue(99999); err == nil {
		t.Fatalf("RetryQueue seq tidak ada harus error")
	}
	// Retry semua failed (seq 0).
	res, err = m.RetryQueue(0)
	if err != nil {
		t.Fatalf("RetryQueue(0) error: %v", err)
	}
	if res["requeued"] != 1 {
		t.Fatalf("RetryQueue(0) requeued = %v, want 1", res["requeued"])
	}
	waitFor(t, 3*time.Second, func() bool { return m.QueueStats().Failed >= 3 })
}

func TestQueueRetryNoFailedReturnsZero(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	res, err := m.RetryQueue(0)
	if err != nil {
		t.Fatalf("RetryQueue error: %v", err)
	}
	if res["requeued"] != 0 {
		t.Fatalf("requeued = %v, want 0", res["requeued"])
	}
}

// ---- Fitur 3: audit log ----

func TestAuditLogStoreAndFilters(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()

	m.AuditLog(AuditEntry{Method: "GET", Path: "/api/status", KeyName: "admin1", Role: "admin", Status: 200, IP: "127.0.0.1", DurationMS: 1})
	m.AuditLog(AuditEntry{Method: "POST", Path: "/api/send/text", Query: "x=1", KeyName: "reader", Role: "readonly", Status: 403, IP: "10.0.0.2", DurationMS: 2})
	m.AuditLog(AuditEntry{Method: "POST", Path: "/api/send/text", KeyName: "admin1", Role: "admin", Status: 409, IP: "127.0.0.1", DurationMS: 3})

	items, total := m.ListAuditLogs(AuditFilter{Limit: 10})
	if total != 3 || len(items) != 3 {
		t.Fatalf("total=%d items=%d, want 3", total, len(items))
	}
	// terbaru dulu
	if items[0].Status != 409 || items[2].Status != 200 {
		t.Fatalf("urutan audit log salah: %+v", items)
	}
	if items[0].Time == "" {
		t.Fatalf("time audit log harus terisi otomatis")
	}

	byMethod, total := m.ListAuditLogs(AuditFilter{Method: "post"})
	if total != 2 || len(byMethod) != 2 {
		t.Fatalf("filter method=post total=%d", total)
	}
	byStatus, total := m.ListAuditLogs(AuditFilter{Status: 403})
	if total != 1 || byStatus[0].KeyName != "reader" {
		t.Fatalf("filter status=403 = %+v total=%d", byStatus, total)
	}
	byKey, total := m.ListAuditLogs(AuditFilter{Key: "admin1"})
	if total != 2 || len(byKey) != 2 {
		t.Fatalf("filter key=admin1 total=%d", total)
	}
	byPath, total := m.ListAuditLogs(AuditFilter{Path: "/api/send"})
	if total != 2 || len(byPath) != 2 {
		t.Fatalf("filter path=/api/send total=%d items=%d", total, len(byPath))
	}

	got, found := m.GetAuditLog(byStatus[0].Seq)
	if !found || got.Path != "/api/send/text" || got.Query != "x=1" {
		t.Fatalf("GetAuditLog = %+v found=%v", got, found)
	}
	if _, found := m.GetAuditLog(99999); found {
		t.Fatalf("seq tidak ada harus false")
	}

	deleted, err := m.ClearAuditLogs()
	if err != nil || deleted != 3 {
		t.Fatalf("ClearAuditLogs = %d, %v", deleted, err)
	}
	if _, total := m.ListAuditLogs(AuditFilter{}); total != 0 {
		t.Fatalf("setelah clear total = %d", total)
	}
}

func TestAuditLogPrune(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	m.SetAuditMaxRows(3)
	for i := 0; i < 6; i++ {
		m.AuditLog(AuditEntry{Method: "GET", Path: "/x", Status: 200})
	}
	items, total := m.ListAuditLogs(AuditFilter{Limit: 10})
	if total != 3 || len(items) != 3 {
		t.Fatalf("pemangkasan audit log gagal: total=%d", total)
	}
	// yang tersisa harus 3 baris terakhir (seq terbesar)
	if items[2].Seq < 4 {
		t.Fatalf("baris lama harus dipangkas, seq terkecil tersisa = %d", items[2].Seq)
	}
}

// ---- Fitur 4: webhook events filter + deliveries/dead-letter + retry ----

func TestParseWebhookEvents(t *testing.T) {
	if got := ParseWebhookEvents(""); len(got) != 0 {
		t.Fatalf("kosong = %v, want nil/kosong", got)
	}
	if got := ParseWebhookEvents("*"); len(got) != 0 {
		t.Fatalf("\"*\" = %v, want kosong (semua)", got)
	}
	got := ParseWebhookEvents(" Message , Receipt,, ")
	if len(got) != 2 || got[0] != "message" || got[1] != "receipt" {
		t.Fatalf("ParseWebhookEvents = %v", got)
	}
	if got := ParseWebhookEvents("message,*"); len(got) != 0 {
		t.Fatalf("campuran * harus berarti semua: %v", got)
	}
}

func TestWebhookEventsFilter(t *testing.T) {
	ch := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		ch <- string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := NewWebhookDispatcherWithEvents(srv.URL, "", "message")
	if !d.Allows("message") || d.Allows("receipt") {
		t.Fatalf("Allows filter salah")
	}
	if d.Enqueue(Event{Type: "receipt", Text: "diabaikan", Time: time.Now().Format(time.RFC3339)}) {
		t.Fatalf("event receipt harus disaring")
	}
	if !d.Enqueue(Event{Type: "message", Text: "dikirim", Time: time.Now().Format(time.RFC3339)}) {
		t.Fatalf("event message harus lolos")
	}
	select {
	case got := <-ch:
		if !strings.Contains(got, `"type":"message"`) || !strings.Contains(got, "dikirim") {
			t.Fatalf("payload = %s", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("webhook tidak menerima event message")
	}
	waitFor(t, 2*time.Second, func() bool {
		st := d.Stats()
		return st.Sent == 1 && st.Skipped == 1
	})
	if st := d.Stats(); len(st.Events) != 1 || st.Events[0] != "message" {
		t.Fatalf("stats.Events = %v", st.Events)
	}
}

func TestWebhookDeliveriesDeadLetterAndRetry(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	ch := make(chan struct{}, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		ch <- struct{}{}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	d := NewWebhookDispatcher(srv.URL, "rahasia")
	d.delays = []time.Duration{5 * time.Millisecond}
	m.SetWebhookDispatcher(d)

	m.RecordEvent("message", "halo")
	waitFor(t, 3*time.Second, func() bool {
		logs, total := m.ListWebhookLogs(10, 0, "dead", "")
		return total == 1 && len(logs) == 1
	})
	dead, _ := m.ListWebhookLogs(10, 0, "dead", "")
	row := dead[0]
	if row.EventID == "" || row.Error == "" || row.HTTPStatus != http.StatusInternalServerError || row.Attempts != 2 {
		t.Fatalf("baris dead-letter = %+v", row)
	}
	if row.Type != "message" || row.Text != "halo" || row.Payload == "" {
		t.Fatalf("isi dead-letter = %+v", row)
	}
	if got, found := m.GetWebhookLog(row.EventID); !found || got.Seq != row.Seq {
		t.Fatalf("GetWebhookLog(event_id) = %+v found=%v", got, found)
	}
	if got, found := m.GetWebhookLog("1"); !found || got.EventID != row.EventID {
		t.Fatalf("GetWebhookLog(seq) = %+v found=%v", got, found)
	}

	// Server webhook sudah pulih: retry dead-letter harus terkirim.
	fail.Store(false)
	n, err := m.RetryWebhook(row.Seq)
	if err != nil || n != 1 {
		t.Fatalf("RetryWebhook = %d, %v", n, err)
	}
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatalf("webhook retry tidak terkirim")
	}
	waitFor(t, 3*time.Second, func() bool {
		got, found := m.GetWebhookLog(row.EventID)
		return found && got.Status == "sent"
	})
	if _, total := m.ListWebhookLogs(10, 0, "dead", ""); total != 0 {
		t.Fatalf("dead-letter harus kosong setelah retry berhasil, total=%d", total)
	}

	// Retry saat tidak ada dead-letter -> ErrWebhookLogNotFound.
	if _, err := m.RetryWebhook(0); err == nil {
		t.Fatalf("RetryWebhook tanpa dead-letter harus error")
	}
}

func TestRetryWebhookDisabled(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	if _, err := m.RetryWebhook(0); err == nil || !strings.Contains(err.Error(), "webhook nonaktif") {
		t.Fatalf("error = %v, want webhook nonaktif", err)
	}
}

// ---- Fitur 7: validasi fitur pesan tambahan ----

func TestPresenceAndReadValidation(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	ctx := t.Context()

	if _, err := m.SendReadReceipt(ctx, "", []string{"X"}, ""); err == nil {
		t.Fatalf("to kosong harus error")
	}
	if _, err := m.SendReadReceipt(ctx, "628111", nil, ""); err == nil {
		t.Fatalf("message_id kosong harus error")
	}
	if _, err := m.SendReadReceipt(ctx, "628111", []string{"X"}, ""); err != ErrNotLoggedIn {
		t.Fatalf("belum login harus ErrNotLoggedIn, got %v", err)
	}

	if _, err := m.SendTyping(ctx, "", "composing"); err == nil {
		t.Fatalf("to kosong harus error")
	}
	if _, err := m.SendTyping(ctx, "628111", "ngawur"); err == nil {
		t.Fatalf("state tidak didukung harus error")
	}
	if _, err := m.SendTyping(ctx, "628111", "composing"); err != ErrNotLoggedIn {
		t.Fatalf("belum login harus ErrNotLoggedIn, got %v", err)
	}

	if _, err := m.SetOnline(ctx, true); err != ErrNotLoggedIn {
		t.Fatalf("belum login harus ErrNotLoggedIn, got %v", err)
	}

	if _, err := m.SendTextWithPreview(ctx, "628111", "halo", nil, nil); err == nil {
		t.Fatalf("preview nil harus error")
	}
	if _, err := m.SendTextWithPreview(ctx, "628111", "halo", &LinkPreview{}, nil); err == nil {
		t.Fatalf("preview kosong harus error")
	}
	if _, err := m.SendTextWithPreview(ctx, "628111", "halo", &LinkPreview{Title: "Judul"}, nil); err != ErrNotLoggedIn {
		t.Fatalf("belum login harus ErrNotLoggedIn, got %v", err)
	}
	if _, err := m.SendTextWithPreview(ctx, "628111", "", &LinkPreview{URL: "https://example.com"}, nil); err != ErrNotLoggedIn {
		t.Fatalf("message kosong + URL harus diterima sampai cek login, got %v", err)
	}
}

func TestBulkValidationAndMediaAlias(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "wa.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()

	typ, err := validateBulkItem(BulkItem{To: "628111", Message: "halo", ReplyTo: "ABC"})
	if err != nil || typ != "text" {
		t.Fatalf("validateBulkItem teks = %q, %v", typ, err)
	}
	typ, err = validateBulkItem(BulkItem{To: "628111", Type: "video", URL: "https://example.com/a.mp4"})
	if err != nil || typ != "video" {
		t.Fatalf("validateBulkItem video = %q, %v", typ, err)
	}
	if _, err := validateBulkItem(BulkItem{To: "628111", Type: "video"}); err == nil {
		t.Fatalf("item media tanpa url/base64 harus error")
	}
	if _, err := validateBulkItem(BulkItem{To: "628111"}); err == nil {
		t.Fatalf("item teks tanpa message harus error")
	}
	if _, err := validateBulkItem(BulkItem{Message: "x"}); err == nil {
		t.Fatalf("item tanpa to harus error")
	}

	// SendBulk memvalidasi semua item sebelum cek koneksi.
	_, err = m.SendBulk(t.Context(), []BulkItem{{To: "628111", Message: "halo"}, {To: "628222", Type: "audio"}}, 0)
	if err == nil || !strings.Contains(err.Error(), "item 1") {
		t.Fatalf("error validasi bulk = %v", err)
	}
	if _, err := m.SendBulk(t.Context(), []BulkItem{{To: "628111", Message: "halo"}}, 0); err != ErrNotLoggedIn {
		t.Fatalf("bulk belum login = %v, want ErrNotLoggedIn", err)
	}

	// Aliasing media video/audio/document sampai cek login.
	if _, err := m.SendVideo(t.Context(), "628111", "https://example.com/a.mp4", "", "", nil); err != ErrNotLoggedIn {
		t.Fatalf("SendVideo belum login = %v", err)
	}
	if _, err := m.SendAudio(t.Context(), "628111", "https://example.com/a.mp3", "", nil); err != ErrNotLoggedIn {
		t.Fatalf("SendAudio belum login = %v", err)
	}
	if _, err := m.SendDocument(t.Context(), "628111", "https://example.com/a.pdf", "", "a.pdf", "", nil); err != ErrNotLoggedIn {
		t.Fatalf("SendDocument belum login = %v", err)
	}
}

// ---- Fitur 8: multi akun ----

func TestMultiManagerAccounts(t *testing.T) {
	base := filepath.Join(t.TempDir(), "wa.db")
	mgr, err := NewManager(base, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	mm := NewMultiManagerFrom(mgr, base)
	defer mm.Close()

	if names := mm.Names(); len(names) != 1 || names[0] != "default" {
		t.Fatalf("names awal = %v", names)
	}
	if _, err := mm.Get("tidak-ada"); err == nil {
		t.Fatalf("akun tidak ada harus error")
	}

	cs, created, err := mm.Create("CS")
	if err != nil || !created || cs.AccountName() != "cs" {
		t.Fatalf("Create = %v, %v, %v", cs, created, err)
	}
	// membuat ulang akun yang sama -> bukan created
	if again, created2, err := mm.Create("cs"); err != nil || created2 || again != cs {
		t.Fatalf("Create ulang = %v, %v, %v", again, created2, err)
	}
	if _, _, err := mm.Create("nama tidak valid"); err == nil {
		t.Fatalf("nama tidak valid harus error")
	}
	if _, _, err := mm.Create(""); err == nil {
		t.Fatalf("nama kosong harus error")
	}

	got, err := mm.Get("cs")
	if err != nil || got != cs {
		t.Fatalf("Get(cs) = %v, %v", got, err)
	}
	list := mm.List()
	if len(list) != 2 || list[0].Name != "default" || !list[0].Default || list[1].Name != "cs" {
		t.Fatalf("List = %+v", list)
	}
	if list[1].DBPath == base || !strings.Contains(list[1].DBPath, "accounts") {
		t.Fatalf("db path akun cs = %q", list[1].DBPath)
	}

	if err := mm.Delete("default"); err == nil {
		t.Fatalf("akun default tidak boleh dihapus")
	}
	if err := mm.Delete("cs"); err != nil {
		t.Fatalf("Delete cs error: %v", err)
	}
	if err := mm.Delete("cs"); err == nil {
		t.Fatalf("Delete akun yang sudah dihapus harus error")
	}
	if names := mm.Names(); len(names) != 1 || names[0] != "default" {
		t.Fatalf("names setelah delete = %v", names)
	}
}

func TestMultiManagerDiscoverAccounts(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "wa.db")
	mgr, err := NewManager(base, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	mm := NewMultiManagerFrom(mgr, base)
	if _, _, err := mm.Create("sales"); err != nil {
		t.Fatalf("Create error: %v", err)
	}
	mm.Close()

	// Buka ulang: akun sales harus ditemukan otomatis dari folder accounts/
	mgr2, err := NewManager(base, "")
	if err != nil {
		t.Fatalf("NewManager reopen error: %v", err)
	}
	mm2 := NewMultiManagerFrom(mgr2, base)
	defer mm2.Close()
	mm2.DiscoverAccounts()
	names := mm2.Names()
	if len(names) != 2 || names[0] != "default" || names[1] != "sales" {
		t.Fatalf("names setelah discover = %v", names)
	}
}
