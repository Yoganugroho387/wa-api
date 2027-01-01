// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"wa-api/internal/config"
	"wa-api/internal/wa"
)

// ---- Fitur 3: audit log endpoint ----

func TestAuditLogEndpoint(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{
		APIKeys:  "admin1:tokA:admin,reader:tokR:readonly",
		AuditLog: true,
	})
	defer cleanup()
	h := srv.Handler()

	// Panggil beberapa endpoint dengan key berbeda.
	if rec := doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-API-Key": "tokA"}); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/status = %d", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/send/text", `{"to":"6281","message":"x"}`, map[string]string{"X-API-Key": "tokR", "Content-Type": "application/json"}); rec.Code != http.StatusForbidden {
		t.Fatalf("POST readonly = %d, want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token = %d, want 401", rec.Code)
	}

	rec := doRequest(h, http.MethodGet, "/api/logs?limit=50", "", map[string]string{"X-API-Key": "tokA"})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/logs = %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Status bool `json:"status"`
		Data   struct {
			Total int             `json:"total"`
			Items []wa.AuditEntry `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || !resp.Status {
		t.Fatalf("response /api/logs tidak valid: %s", rec.Body.String())
	}
	if resp.Data.Total < 3 {
		t.Fatalf("total audit log = %d, want >= 3: %s", resp.Data.Total, rec.Body.String())
	}
	// Semua baris harus punya method, path, status; 403 milik reader; 401 masih
	// tercatat dengan key_name "anonymous" (karena auth berjalan setelah logging?
	// tidak: logging membungkus auth sehingga request 401 juga tercatat).
	foundForbidden, foundUnauthorized := false, false
	for _, it := range resp.Data.Items {
		if it.Time == "" || it.Method == "" || it.Path == "" {
			t.Fatalf("audit log tidak lengkap: %+v", it)
		}
		if it.Status == http.StatusForbidden && it.KeyName == "reader" && it.Role == "readonly" {
			foundForbidden = true
		}
		if it.Status == http.StatusUnauthorized {
			foundUnauthorized = true
		}
	}
	if !foundForbidden {
		t.Fatalf("audit log tidak memuat 403 key reader: %+v", resp.Data.Items)
	}
	if !foundUnauthorized {
		t.Fatalf("audit log tidak memuat 401: %+v", resp.Data.Items)
	}
	// Request /api/logs sebelumnya tercatat setelah response selesai; panggilan
	// berikutnya harus melihatnya dengan key admin1.
	recNext := doRequest(h, http.MethodGet, "/api/logs?path=/api/logs&key=admin1", "", map[string]string{"X-API-Key": "tokA"})
	if recNext.Code != http.StatusOK || !strings.Contains(recNext.Body.String(), `"status":200`) {
		t.Fatalf("audit log request /api/logs sebelumnya tidak tercatat: %s", recNext.Body.String())
	}
	// Token asli tidak boleh muncul di audit log.
	if strings.Contains(rec.Body.String(), "tokA") || strings.Contains(rec.Body.String(), "tokR") {
		t.Fatalf("audit log tidak boleh memuat token asli: %s", rec.Body.String())
	}

	// Filter berdasarkan key dan method.
	rec = doRequest(h, http.MethodGet, "/api/logs?key=reader&method=POST", "", map[string]string{"X-API-Key": "tokA"})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total":1`) {
		t.Fatalf("filter audit key=reader method=POST = %d: %s", rec.Code, rec.Body.String())
	}

	// Detail satu baris.
	recDetail := doRequest(h, http.MethodGet, "/api/logs/"+strconvItoa(resp.Data.Items[0].Seq), "", map[string]string{"X-API-Key": "tokA"})
	if recDetail.Code != http.StatusOK {
		t.Fatalf("GET /api/logs/{id} = %d: %s", recDetail.Code, recDetail.Body.String())
	}
	if recBad := doRequest(h, http.MethodGet, "/api/logs/abc", "", map[string]string{"X-API-Key": "tokA"}); recBad.Code != http.StatusBadRequest {
		t.Fatalf("GET /api/logs/abc = %d, want 400", recBad.Code)
	}
	if recNotFound := doRequest(h, http.MethodGet, "/api/logs/999999", "", map[string]string{"X-API-Key": "tokA"}); recNotFound.Code != http.StatusNotFound {
		t.Fatalf("GET /api/logs/999999 = %d, want 404", recNotFound.Code)
	}

	// readonly boleh GET /api/logs tetapi tidak boleh DELETE.
	if rec := doRequest(h, http.MethodGet, "/api/logs", "", map[string]string{"X-API-Key": "tokR"}); rec.Code != http.StatusOK {
		t.Fatalf("readonly GET /api/logs = %d", rec.Code)
	}
	if rec := doRequest(h, http.MethodDelete, "/api/logs", "", map[string]string{"X-API-Key": "tokR"}); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly DELETE /api/logs = %d, want 403", rec.Code)
	}
	rec = doRequest(h, http.MethodDelete, "/api/logs", "", map[string]string{"X-API-Key": "tokA"})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deleted"`) {
		t.Fatalf("DELETE /api/logs = %d: %s", rec.Code, rec.Body.String())
	}
	// Setelah clear, hanya ada 1 baris baru (request DELETE itu sendiri;
	// request GET berikutnya dicatat setelah response dikirim).
	rec = doRequest(h, http.MethodGet, "/api/logs", "", map[string]string{"X-API-Key": "tokA"})
	if !strings.Contains(rec.Body.String(), `"total":1`) {
		t.Fatalf("total setelah clear = %s, want 1 (DELETE saja)", rec.Body.String())
	}
}

func TestAuditLogCanBeDisabled(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{AuditLog: false})
	defer cleanup()
	h := srv.Handler()
	for i := 0; i < 3; i++ {
		doRequest(h, http.MethodGet, "/health", "", nil)
	}
	rec := doRequest(h, http.MethodGet, "/api/logs", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/logs = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"total":0`) {
		t.Fatalf("AUDIT_LOG=false harus tidak mencatat apa pun: %s", rec.Body.String())
	}
}

// ---- Fitur 5: /login dialihkan ke /dashboard ----

func TestLoginRedirectsToDashboard(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{APIToken: "rahasia123"})
	defer cleanup()
	h := srv.Handler()

	for _, path := range []string{"/login", "/login/"} {
		rec := doRequest(h, http.MethodGet, path, "", nil)
		if rec.Code != http.StatusFound {
			t.Fatalf("GET %s = %d, want 302", path, rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/dashboard" {
			t.Fatalf("GET %s Location = %q, want /dashboard", path, loc)
		}
		// Halaman login publik tidak lagi boleh mengirim QR/status/logout atau token.
		body := rec.Body.String()
		for _, banned := range []string{"/api/qr.png", "/api/login/pair", "/api/login/qr", "/api/logout", "rahasia123"} {
			if strings.Contains(body, banned) {
				t.Fatalf("/login tidak boleh memuat %q", banned)
			}
		}
	}

	// API tetap wajib token/sesi meski /login publik.
	for _, path := range []string{"/api/status", "/api/qr.png", "/api/logout"} {
		rec := doRequest(h, http.MethodGet, path, "", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s tanpa token = %d, want 401", path, rec.Code)
		}
	}
}

// ---- Fitur 7: endpoint pesan tambahan ----

func TestAdditionalMessageEndpointsValidation(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	headers := map[string]string{"Content-Type": "application/json"}

	cases := []struct {
		path string
		body string
		want int
	}{
		// alias media
		{"/api/send/video", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/video", `{"to":"6281","url":"https://example.com/a.mp4"}`, http.StatusConflict},
		{"/api/send/video", `{"to":"6281","video_url":"https://example.com/a.mp4","caption":"v"}`, http.StatusConflict},
		{"/api/send/audio", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/audio", `{"to":"6281","url":"https://example.com/a.mp3"}`, http.StatusConflict},
		{"/api/send/audio", `{"to":"6281","audio_base64":"aGVsbG8="}`, http.StatusConflict},
		{"/api/send/document", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/document", `{"to":"6281","url":"https://example.com/a.pdf","filename":"a.pdf"}`, http.StatusConflict},
		{"/api/send/document", `{"to":"6281","document_base64":"aGVsbG8="}`, http.StatusConflict},
		// link preview
		{"/api/send/link-preview", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/link-preview", `{"to":"6281","message":"cek"}`, http.StatusBadRequest},
		{"/api/send/link-preview", `{"to":"6281","message":"cek https://example.com","url":"https://example.com","title":"Contoh"}`, http.StatusConflict},
		// bulk media/reply per item
		{"/api/send/bulk", `{"items":[{"to":"6281","type":"video"}]}`, http.StatusBadRequest},
		{"/api/send/bulk", `{"items":[{"to":"6281","type":"image","url":"https://example.com/a.jpg"}]}`, http.StatusConflict},
		{"/api/send/bulk", `{"items":[{"to":"6281","message":"balas","reply_to":"ABC"}]}`, http.StatusConflict},
		// read / typing / presence
		{"/api/send/read", `{"to":"","message_ids":["X"]}`, http.StatusBadRequest},
		{"/api/send/read", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/read", `{"to":"6281","message_ids":["X"]}`, http.StatusConflict},
		{"/api/send/read", `{"to":"6281","message_id":"X"}`, http.StatusConflict},
		{"/api/send/typing", `{"to":""}`, http.StatusBadRequest},
		{"/api/send/typing", `{"to":"6281","state":"ngawur"}`, http.StatusBadRequest},
		{"/api/send/typing", `{"to":"6281","state":"composing"}`, http.StatusConflict},
		{"/api/send/typing", `{"to":"6281"}`, http.StatusConflict},
		{"/api/send/presence", `{"online":true}`, http.StatusConflict},
		{"/api/send/presence", `{"state":"unavailable"}`, http.StatusConflict},
		// grup join request
		{"/api/groups/requests", `{"jid":"6281","action":"approve","participants":["6282"]}`, http.StatusBadRequest},
		{"/api/groups/requests", `{"jid":"123@g.us","action":"ngawur","participants":["6282"]}`, http.StatusBadRequest},
		{"/api/groups/requests", `{"jid":"123@g.us","action":"approve","participants":[]}`, http.StatusBadRequest},
		{"/api/groups/requests", `{"jid":"123@g.us","action":"approve","participants":["6282"]}`, http.StatusConflict},
		{"/api/groups/requests", `{"jid":"123@g.us","action":"reject","participants":["6282"]}`, http.StatusConflict},
		{"/api/groups/approval-mode", `{"jid":"123@g.us"}`, http.StatusBadRequest},
		{"/api/groups/approval-mode", `{"jid":"6281","enabled":true}`, http.StatusBadRequest},
		{"/api/groups/approval-mode", `{"jid":"123@g.us","enabled":true}`, http.StatusConflict},
		{"/api/groups/approval-mode", `{"jid":"123@g.us","required":false}`, http.StatusConflict},
	}
	for _, c := range cases {
		rec := doRequest(h, http.MethodPost, c.path, c.body, headers)
		if rec.Code != c.want {
			t.Fatalf("POST %s %s = %d, want %d (body: %s)", c.path, c.body, rec.Code, c.want, rec.Body.String())
		}
	}

	if rec := doRequest(h, http.MethodGet, "/api/groups/requests?jid=6281", "", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /api/groups/requests jid bukan grup = %d, want 400", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/groups/requests?jid=123@g.us", "", nil); rec.Code != http.StatusConflict {
		t.Fatalf("GET /api/groups/requests belum login = %d, want 409", rec.Code)
	}
}

// ---- Fitur 1: endpoint retry antrean ----

func TestQueueRetryEndpoint(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	headers := map[string]string{"Content-Type": "application/json"}

	rec := doRequest(h, http.MethodPost, "/api/send/async", `{"to":"6281234567890","message":"Halo"}`, headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/send/async = %d: %s", rec.Code, rec.Body.String())
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		rec = doRequest(h, http.MethodGet, "/api/queue", "", nil)
		if strings.Contains(rec.Body.String(), `"failed":1`) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(rec.Body.String(), `"failed":1`) {
		t.Fatalf("antrean tidak gagal: %s", rec.Body.String())
	}

	// retry semua failed dengan body kosong
	rec = doRequest(h, http.MethodPost, "/api/queue/retry", "", headers)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"requeued":1`) {
		t.Fatalf("POST /api/queue/retry = %d: %s", rec.Code, rec.Body.String())
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		rec = doRequest(h, http.MethodGet, "/api/queue", "", nil)
		if strings.Contains(rec.Body.String(), `"failed":2`) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(rec.Body.String(), `"failed":2`) {
		t.Fatalf("retry tidak diproses ulang: %s", rec.Body.String())
	}

	// seq yang tidak ada -> 400
	rec = doRequest(h, http.MethodPost, "/api/queue/retry", `{"seq":99999}`, headers)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/queue/retry seq tidak ada = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	// retry satu seq valid
	rec = doRequest(h, http.MethodPost, "/api/queue/retry", `{"seq":1}`, headers)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"requeued":1`) {
		t.Fatalf("POST /api/queue/retry seq=1 = %d: %s", rec.Code, rec.Body.String())
	}
}

// ---- Fitur 4: endpoint webhook deliveries & retry ----

func TestWebhookDeliveriesEndpoint(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer hook.Close()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	mgr, err := wa.NewManager(dbPath, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer mgr.Close()
	// Delay retry kecil agar test cepat.
	d := wa.NewWebhookDispatcherWithEvents(hook.URL, "rahasia", "message,test")
	d.SetRetryDelays([]time.Duration{5 * time.Millisecond})
	mgr.SetWebhookDispatcher(d)
	srv := New(mgr, config.Config{Port: "0", DBPath: dbPath, WebhookURL: hook.URL, WebhookSecret: "rahasia", WebhookEvents: "message,test"})
	h := srv.Handler()

	// status menampilkan filter events
	rec := doRequest(h, http.MethodGet, "/api/webhook", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"events":["message","test"]`) {
		t.Fatalf("GET /api/webhook = %d: %s", rec.Code, rec.Body.String())
	}

	// event test dipaksa lewat meski filter -> masuk antrean
	rec = doRequest(h, http.MethodPost, "/api/webhook/test", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/webhook/test = %d: %s", rec.Code, rec.Body.String())
	}

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		rec = doRequest(h, http.MethodGet, "/api/webhook/deliveries?status=dead", "", nil)
		if strings.Contains(rec.Body.String(), `"total":1`) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(rec.Body.String(), `"total":1`) {
		t.Fatalf("riwayat webhook dead tidak ditemukan: %s", rec.Body.String())
	}
	var list struct {
		Status bool `json:"status"`
		Data   struct {
			Total int             `json:"total"`
			Items []wa.WebhookLog `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || !list.Status || len(list.Data.Items) != 1 {
		t.Fatalf("response deliveries tidak valid: %s", rec.Body.String())
	}
	item := list.Data.Items[0]
	if item.Status != "dead" || item.Type != "test" || item.HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("item dead-letter = %+v", item)
	}

	// detail berdasarkan seq dan event_id
	if rec := doRequest(h, http.MethodGet, "/api/webhook/deliveries/"+strconvItoa(item.Seq), "", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/webhook/deliveries/{seq} = %d", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/webhook/deliveries/"+item.EventID, "", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/webhook/deliveries/{event_id} = %d", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/webhook/deliveries/tidak-ada", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/webhook/deliveries/tidak-ada = %d, want 404", rec.Code)
	}

	// retry dead-letter setelah server webhook pulih
	fail.Store(false)
	rec = doRequest(h, http.MethodPost, "/api/webhook/retry", `{"seq":`+strconvItoa(item.Seq)+`}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"requeued":1`) {
		t.Fatalf("POST /api/webhook/retry = %d: %s", rec.Code, rec.Body.String())
	}
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		rec = doRequest(h, http.MethodGet, "/api/webhook/deliveries?status=sent", "", nil)
		if strings.Contains(rec.Body.String(), `"total":1`) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(rec.Body.String(), `"total":1`) {
		t.Fatalf("webhook retry tidak terkirim: %s", rec.Body.String())
	}

	// retry ketika tidak ada dead-letter -> 404
	rec = doRequest(h, http.MethodPost, "/api/webhook/retry", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST /api/webhook/retry tanpa dead-letter = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

func TestWebhookEventFilterOnRecordEvent(t *testing.T) {
	ch := make(chan string, 2)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		ch <- string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer hook.Close()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	mgr, err := wa.NewManager(dbPath, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer mgr.Close()
	mgr.SetWebhookDispatcher(wa.NewWebhookDispatcherWithEvents(hook.URL, "", "message"))
	srv := New(mgr, config.Config{Port: "0", DBPath: dbPath})
	_ = srv

	mgr.RecordEvent("receipt", "tidak dikirim")
	mgr.RecordEvent("message", "dikirim")

	select {
	case body := <-ch:
		if !strings.Contains(body, `"type":"message"`) || strings.Contains(body, "receipt") {
			t.Fatalf("payload = %s", body)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("webhook tidak menerima event message")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := mgr.WebhookStats()
		if st.Sent == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st := mgr.WebhookStats(); st.Skipped != 1 || st.Sent != 1 {
		t.Fatalf("stats = %+v", st)
	}
}

// ---- Fitur 8: endpoint multi akun ----

func TestAccountsEndpoints(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	headers := map[string]string{"Content-Type": "application/json"}

	rec := doRequest(h, http.MethodGet, "/api/accounts", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"default"`) {
		t.Fatalf("GET /api/accounts = %d: %s", rec.Code, rec.Body.String())
	}

	// validasi nama
	for _, body := range []string{`{"name":""}`, `{"name":"nama tidak valid"}`, `{"name":"` + strings.Repeat("a", 33) + `"}`} {
		rec = doRequest(h, http.MethodPost, "/api/accounts", body, headers)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST /api/accounts %s = %d, want 400: %s", body, rec.Code, rec.Body.String())
		}
	}

	rec = doRequest(h, http.MethodPost, "/api/accounts", `{"name":"cs"}`, headers)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"created":true`) {
		t.Fatalf("POST /api/accounts cs = %d: %s", rec.Code, rec.Body.String())
	}
	// akun baru belum login; status via header X-Account berbeda dari default
	rec = doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-Account": "cs"})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"account":"cs"`) {
		t.Fatalf("GET /api/status X-Account cs = %d: %s", rec.Code, rec.Body.String())
	}
	// query ?account= juga didukung
	rec = doRequest(h, http.MethodGet, "/api/status?account=cs", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"account":"cs"`) {
		t.Fatalf("GET /api/status ?account=cs = %d: %s", rec.Code, rec.Body.String())
	}
	// akun tidak dikenal -> 404
	rec = doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-Account": "tidakada"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/status akun tidak ada = %d, want 404: %s", rec.Code, rec.Body.String())
	}
	// kirim pesan via akun cs -> 409 belum login
	rec = doRequest(h, http.MethodPost, "/api/send/text", `{"to":"6281","message":"x"}`, map[string]string{"Content-Type": "application/json", "X-Account": "cs"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /api/send/text X-Account cs = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	// create ulang -> created false
	rec = doRequest(h, http.MethodPost, "/api/accounts", `{"name":"cs"}`, headers)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"created":false`) {
		t.Fatalf("POST /api/accounts cs ulang = %d: %s", rec.Code, rec.Body.String())
	}
	// list berisi 2 akun
	rec = doRequest(h, http.MethodGet, "/api/accounts", "", nil)
	if !strings.Contains(rec.Body.String(), `"total":2`) {
		t.Fatalf("GET /api/accounts total = %s", rec.Body.String())
	}
	// hapus default ditolak
	rec = doRequest(h, http.MethodDelete, "/api/accounts/default", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("DELETE /api/accounts/default = %d, want 400", rec.Code)
	}
	// hapus akun tak dikenal -> 404
	rec = doRequest(h, http.MethodDelete, "/api/accounts/tidakada", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE /api/accounts/tidakada = %d, want 404", rec.Code)
	}
	// hapus cs -> 200
	rec = doRequest(h, http.MethodDelete, "/api/accounts/cs", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/accounts/cs = %d: %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-Account": "cs"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status cs setelah dihapus = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "akun tidak ditemukan") {
		t.Fatalf("pesan akun tidak ditemukan = %s", rec.Body.String())
	}
}

func TestRootListsNewFeatures(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/", "", nil)
	for _, want := range []string{"audit_log", "multi_account", "web_dashboard", "queue_resume", "queue_retry",
		"webhook_events_filter", "webhook_deliveries", "webhook_retry", "group_join_requests",
		"send_link_preview", "send_video", "send_audio", "send_document", "send_read", "send_typing", "send_presence"} {
		if !strings.Contains(rec.Body.String(), `"`+want+`"`) {
			t.Fatalf("root tidak memuat fitur %q: %s", want, rec.Body.String())
		}
	}
}

func strconvItoa(n int64) string {
	return strings.TrimSpace(jsonNumber(n))
}

func jsonNumber(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
