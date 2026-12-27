// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func waitFor(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("kondisi tidak terpenuhi dalam %s", timeout)
}

func TestSignAndVerifyPayload(t *testing.T) {
	body := []byte(`{"type":"message","text":"halo"}`)
	sig := SignPayload("rahasia", body)
	if len(sig) != 64 {
		t.Fatalf("panjang signature = %d, want 64 hex", len(sig))
	}
	if sig != SignPayload("rahasia", body) {
		t.Fatalf("signature tidak deterministik")
	}
	if !VerifyWebhookSignature("rahasia", body, "sha256="+sig) {
		t.Fatalf("verifikasi signature valid gagal")
	}
	if !VerifyWebhookSignature("rahasia", body, sig) {
		t.Fatalf("verifikasi tanpa prefix sha256= seharusnya berhasil")
	}
	if VerifyWebhookSignature("salah", body, "sha256="+sig) {
		t.Fatalf("secret salah tidak boleh lolos")
	}
	if VerifyWebhookSignature("rahasia", []byte(`{"type":"message"}`), "sha256="+sig) {
		t.Fatalf("body berbeda tidak boleh lolos")
	}
}

func TestWebhookDisabledWhenURLEmpty(t *testing.T) {
	d := NewWebhookDispatcher("", "secret")
	if d.Enabled() {
		t.Fatalf("webhook harus nonaktif bila URL kosong")
	}
	if d.Enqueue(Event{Type: "message", Text: "x"}) {
		t.Fatalf("Enqueue harus false saat nonaktif")
	}
	st := d.Stats()
	if st.Enabled {
		t.Fatalf("stats salah: %+v", st)
	}
	if !st.Signed {
		t.Fatalf("secret diisi, Signed seharusnya true: %+v", st)
	}
	if NewWebhookDispatcher("", "").Stats().Signed {
		t.Fatalf("tanpa secret, Signed harus false")
	}
}

func TestWebhookSendsJSONWithSignature(t *testing.T) {
	type received struct {
		body []byte
		sig  string
		ct   string
	}
	ch := make(chan received, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		ch <- received{body: b, sig: r.Header.Get("X-WA-Signature"), ct: r.Header.Get("Content-Type")}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := NewWebhookDispatcher(srv.URL, "rahasia")
	if !d.Enabled() {
		t.Fatalf("webhook harus aktif")
	}
	ev := Event{Type: "message", Text: "628123: halo", Time: time.Now().Format(time.RFC3339)}
	if !d.Enqueue(ev) {
		t.Fatalf("Enqueue gagal")
	}

	var got received
	select {
	case got = <-ch:
	case <-time.After(3 * time.Second):
		t.Fatalf("webhook tidak pernah dipanggil")
	}

	if got.ct != "application/json" {
		t.Fatalf("Content-Type = %q", got.ct)
	}
	if !VerifyWebhookSignature("rahasia", got.body, got.sig) {
		t.Fatalf("signature tidak valid: %q", got.sig)
	}
	var payload WebhookPayload
	if err := json.Unmarshal(got.body, &payload); err != nil {
		t.Fatalf("body bukan JSON valid: %v", err)
	}
	if payload.Type != "message" || payload.Text != "628123: halo" {
		t.Fatalf("payload = %+v", payload)
	}
	if payload.EventID == "" || payload.Timestamp == 0 {
		t.Fatalf("event_id/timestamp kosong: %+v", payload)
	}

	waitFor(t, 2*time.Second, func() bool {
		st := d.Stats()
		return st.Sent == 1 && st.Failed == 0 && st.LastStatus == http.StatusOK
	})
}

func TestWebhookRetriesThenFails(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		attempts++
		mu.Unlock()
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := NewWebhookDispatcher(srv.URL, "")
	d.delays = []time.Duration{5 * time.Millisecond, 5 * time.Millisecond}
	if !d.Enqueue(Event{Type: "receipt", Text: "x", Time: time.Now().Format(time.RFC3339)}) {
		t.Fatalf("Enqueue gagal")
	}

	waitFor(t, 3*time.Second, func() bool {
		st := d.Stats()
		return st.Failed == 1
	})
	st := d.Stats()
	if st.Sent != 0 || st.Retried != 2 || st.LastStatus != http.StatusInternalServerError {
		t.Fatalf("stats setelah gagal = %+v", st)
	}
	mu.Lock()
	got := attempts
	mu.Unlock()
	if got != 3 {
		t.Fatalf("jumlah percobaan = %d, want 3 (1 awal + 2 retry)", got)
	}
	if st.LastError == "" {
		t.Fatalf("last_error harus terisi")
	}
	// Tanpa WEBHOOK_SECRET, signature tidak dikirim.
	if st.Signed {
		t.Fatalf("signed harus false tanpa secret")
	}
}

func TestWebhookRetryThenSuccess(t *testing.T) {
	attempt := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt++
		if attempt < 2 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	d := NewWebhookDispatcher(srv.URL, "")
	d.delays = []time.Duration{5 * time.Millisecond}
	d.Enqueue(Event{Type: "message", Text: "retry", Time: time.Now().Format(time.RFC3339)})

	waitFor(t, 3*time.Second, func() bool {
		st := d.Stats()
		return st.Sent == 1
	})
	st := d.Stats()
	if st.Failed != 0 || st.Retried != 1 || st.LastStatus != http.StatusNoContent {
		t.Fatalf("stats = %+v", st)
	}
}

func TestManagerRecordEventForwardsToWebhook(t *testing.T) {
	ch := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var p WebhookPayload
		_ = json.Unmarshal(b, &p)
		ch <- p.Type
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	m, err := NewManager(t.TempDir()+"/test.db", "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	d := NewWebhookDispatcher(srv.URL, "")
	m.SetWebhookDispatcher(d)

	if m.WebhookDispatcher() != d {
		t.Fatalf("dispatcher tidak terpasang")
	}
	ev := m.RecordEvent("message", "halo")
	if ev.Type != "message" || ev.Time == "" {
		t.Fatalf("event = %+v", ev)
	}
	if len(m.Events()) != 1 {
		t.Fatalf("buffer harus berisi 1 event, got %d", len(m.Events()))
	}

	select {
	case typ := <-ch:
		if typ != "message" {
			t.Fatalf("webhook menerima tipe %q", typ)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("webhook tidak menerima event")
	}

	waitFor(t, 2*time.Second, func() bool { return m.WebhookStats().Sent == 1 })
}

func TestEventBufferAddReturnsEvent(t *testing.T) {
	b := NewEventBuffer(2)
	ev := b.Add("qr", "QR baru dibuat")
	if ev.Type != "qr" || ev.Text != "QR baru dibuat" || ev.Time == "" {
		t.Fatalf("event = %+v", ev)
	}
}
