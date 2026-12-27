// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"wa-api/internal/config"
	"wa-api/internal/wa"
)

func newTestServerWithConfig(t *testing.T, cfg config.Config) (*Server, func()) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	mgr, err := wa.NewManager(dbPath, cfg.APIToken)
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	cfg.Port = "0"
	cfg.DBPath = dbPath
	srv := New(mgr, cfg)
	return srv, mgr.Close
}

func TestParseAPIKeys(t *testing.T) {
	keys := ParseAPIKeys("admin1:tokA:admin, sender1:tokB:sender,reader:tokC:readonly,tokD")
	if len(keys) != 4 {
		t.Fatalf("len keys = %d, want 4: %+v", len(keys), keys)
	}
	want := []apiKey{
		{Name: "admin1", Role: "admin", Key: "tokA"},
		{Name: "sender1", Role: "sender", Key: "tokB"},
		{Name: "reader", Role: "readonly", Key: "tokC"},
		{Name: "key", Role: "admin", Key: "tokD"},
	}
	for i, w := range want {
		if keys[i] != w {
			t.Fatalf("keys[%d] = %+v, want %+v", i, keys[i], w)
		}
	}
	// token yang mengandung titik dua
	keys = ParseAPIKeys("svc:abc:def:admin")
	if len(keys) != 1 || keys[0].Key != "abc:def" || keys[0].Role != "admin" {
		t.Fatalf("token dengan titik dua = %+v", keys)
	}
	if len(ParseAPIKeys(" , , ")) != 0 {
		t.Fatalf("input kosong harus menghasilkan slice kosong")
	}
}

func TestAPIKeysRoles(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{
		APIKeys: "admin1:tokA:admin,reader:tokC:readonly",
	})
	defer cleanup()
	h := srv.Handler()

	if rec := doRequest(h, http.MethodGet, "/api/status", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-API-Key": "salah"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token salah = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-API-Key": "tokA"}); rec.Code != http.StatusOK {
		t.Fatalf("admin GET = %d, want 200", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-API-Key": "tokC"}); rec.Code != http.StatusOK {
		t.Fatalf("readonly GET = %d, want 200", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/send/text", `{"to":"6281","message":"x"}`, map[string]string{"X-API-Key": "tokC", "Content-Type": "application/json"}); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly POST = %d, want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/send/text", `{"to":"6281","message":"x"}`, map[string]string{"X-API-Key": "tokA", "Content-Type": "application/json"}); rec.Code != http.StatusConflict {
		t.Fatalf("admin POST tanpa login = %d, want 409", rec.Code)
	}
	// API_TOKEN juga tetap bisa dipakai bersamaan
	srv2, cleanup2 := newTestServerWithConfig(t, config.Config{APIToken: "single", APIKeys: "reader:tokC:readonly"})
	defer cleanup2()
	if rec := doRequest(srv2.Handler(), http.MethodGet, "/api/status", "", map[string]string{"Authorization": "Bearer single"}); rec.Code != http.StatusOK {
		t.Fatalf("API_TOKEN GET = %d, want 200", rec.Code)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{RateLimitPerMin: 2})
	defer cleanup()
	h := srv.Handler()

	for i := 0; i < 2; i++ {
		rec := doRequest(h, http.MethodGet, "/health", "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d, want 200", i+1, rec.Code)
		}
		if rec.Header().Get("X-RateLimit-Limit") != "2" {
			t.Fatalf("X-RateLimit-Limit = %q", rec.Header().Get("X-RateLimit-Limit"))
		}
	}
	rec := doRequest(h, http.MethodGet, "/health", "", nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request ke-3 = %d, want 429", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "rate limit") {
		t.Fatalf("body 429 = %s", rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatalf("Retry-After harus diisi")
	}
}

func TestRateLimitSeparateKeys(t *testing.T) {
	l := newRateLimiter(1)
	if ok, _, _ := l.Allow("ip:1.1.1.1"); !ok {
		t.Fatalf("kunci pertama harus allowed")
	}
	if ok, _, _ := l.Allow("ip:1.1.1.1"); ok {
		t.Fatalf("kunci pertama request kedua harus ditolak")
	}
	if ok, _, _ := l.Allow("ip:2.2.2.2"); !ok {
		t.Fatalf("kunci berbeda harus allowed")
	}
	// limiter nonaktif
	if ok, _, _ := newRateLimiter(0).Allow("x"); !ok {
		t.Fatalf("limit 0 = nonaktif")
	}
}

func TestBodyLimitMiddleware(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{MaxBodyBytes: 16})
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodPost, "/api/send/text", `{"to":"6281","message":"`+strings.Repeat("a", 64)+`"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("body terlalu besar = %d, want 413", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "melebihi batas") {
		t.Fatalf("body 413 = %s", rec.Body.String())
	}
	// body kecil tetap diteruskan ke handler
	rec = doRequest(h, http.MethodGet, "/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want 200", rec.Code)
	}
}

func TestBodyLimitChunkedRequest(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{MaxBodyBytes: 16})
	defer cleanup()
	h := srv.Handler()
	// ContentLength = -1 (chunked): MaxBytesReader membaca maksimal 16 byte
	req := httptest.NewRequest(http.MethodPost, "/api/send/text", strings.NewReader(`{"to":"6281","message":"`+strings.Repeat("a", 64)+`"}`))
	req.ContentLength = -1
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("chunked body terlalu besar = %d, want 400 (decode gagal)", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "terlalu besar") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestNewActionEndpointsValidation(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	headers := map[string]string{"Content-Type": "application/json"}

	cases := []struct {
		path string
		body string
		want int
	}{
		{"/api/send/reaction", `{"to":"","message_id":"X"}`, http.StatusBadRequest},
		{"/api/send/reaction", `{"to":"6281","message_id":""}`, http.StatusBadRequest},
		{"/api/send/reaction", `{"to":"6281","message_id":"X","emoji":"ok"}`, http.StatusConflict},
		{"/api/send/delete", `{"to":"","message_id":"X"}`, http.StatusBadRequest},
		{"/api/send/delete", `{"to":"6281","message_id":"X"}`, http.StatusConflict},
		{"/api/send/edit", `{"to":"6281","message_id":"X","message":""}`, http.StatusBadRequest},
		{"/api/send/edit", `{"to":"6281","message_id":"X","message":"baru"}`, http.StatusConflict},
		{"/api/send/location", `{"to":"6281","latitude":91,"longitude":0}`, http.StatusBadRequest},
		{"/api/send/location", `{"to":"6281","latitude":-6.2,"longitude":106.8,"name":"Jakarta"}`, http.StatusConflict},
		{"/api/send/contact", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/contact", `{"to":"6281","display_name":"Budi","phone":"628123"}`, http.StatusConflict},
		{"/api/groups/create", `{"name":"","participants":["6281"]}`, http.StatusBadRequest},
		{"/api/groups/create", `{"name":"Terlalu Panjang Nama Grup Sekali Ya","participants":["6281"]}`, http.StatusBadRequest},
		{"/api/groups/create", `{"name":"Grup","participants":[]}`, http.StatusBadRequest},
		{"/api/groups/create", `{"name":"Grup","participants":["6281"]}`, http.StatusConflict},
		{"/api/groups/participants", `{"jid":"6281","action":"add","participants":["6282"]}`, http.StatusBadRequest},
		{"/api/groups/participants", `{"jid":"123@g.us","action":"add","participants":["6282"]}`, http.StatusConflict},
		{"/api/groups/name", `{"jid":"123@g.us","name":"Baru"}`, http.StatusConflict},
		{"/api/groups/topic", `{"jid":"123@g.us","topic":"Topik"}`, http.StatusConflict},
		{"/api/groups/settings", `{"jid":"123@g.us"}`, http.StatusBadRequest},
		{"/api/groups/settings", `{"jid":"123@g.us","is_locked":true}`, http.StatusConflict},
		{"/api/groups/photo", `{"jid":"123@g.us","url":"https://example.com/a.jpg"}`, http.StatusConflict},
		{"/api/groups/invite-link", `{"jid":"123@g.us"}`, http.StatusConflict},
		{"/api/groups/join", `{"link":""}`, http.StatusBadRequest},
		{"/api/groups/join", `{"link":"https://chat.whatsapp.com/abc"}`, http.StatusConflict},
		{"/api/groups/leave", `{"jid":"123@g.us"}`, http.StatusConflict},
		{"/api/send/async", `{"to":"","message":"x"}`, http.StatusBadRequest},
		{"/api/send/async", `{"to":"6281","message":""}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		rec := doRequest(h, http.MethodPost, c.path, c.body, headers)
		if rec.Code != c.want {
			t.Fatalf("POST %s %s = %d, want %d (body: %s)", c.path, c.body, rec.Code, c.want, rec.Body.String())
		}
	}
}

func TestGroupInfoValidation(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	if rec := doRequest(h, http.MethodGet, "/api/groups/info", "", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("tanpa jid = %d, want 400", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/groups/info?jid=6281234567890", "", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("bukan grup = %d, want 400", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/groups/info?jid=123@g.us", "", nil); rec.Code != http.StatusConflict {
		t.Fatalf("belum login = %d, want 409", rec.Code)
	}
}

func TestMessageHistoryAndQueueEndpoints(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()

	// Riwayat kosong
	rec := doRequest(h, http.MethodGet, "/api/messages", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/messages = %d", rec.Code)
	}
	var list struct {
		Status bool `json:"status"`
		Data   struct {
			Total int                `json:"total"`
			Items []wa.StoredMessage `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || !list.Status || list.Data.Total != 0 {
		t.Fatalf("list kosong = %s", rec.Body.String())
	}

	// Async tanpa login: diterima antrean, lalu gagal.
	rec = doRequest(h, http.MethodPost, "/api/send/async", `{"to":"6281234567890","message":"Halo"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/send/async = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"queued":true`) {
		t.Fatalf("response async = %s", rec.Body.String())
	}
	// tunggu worker selesai (gagal karena belum login)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		rec = doRequest(h, http.MethodGet, "/api/queue", "", nil)
		if strings.Contains(rec.Body.String(), `"failed":1`) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(rec.Body.String(), `"failed":1`) {
		t.Fatalf("queue tidak memproses item: %s", rec.Body.String())
	}

	rec = doRequest(h, http.MethodGet, "/api/messages?limit=10&status=failed", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"failed"`) {
		t.Fatalf("GET /api/messages status=failed = %d: %s", rec.Code, rec.Body.String())
	}
	var one struct {
		Data struct {
			Seq int64 `json:"seq"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &one); err == nil && one.Data.Seq == 0 {
		// ambil seq dari list
		var listFailed struct {
			Data struct {
				Items []wa.StoredMessage `json:"items"`
			} `json:"data"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &listFailed)
		if len(listFailed.Data.Items) == 0 {
			t.Fatalf("item failed tidak ditemukan")
		}
	}

	// GET /api/messages/{id} tidak ditemukan -> 404
	rec = doRequest(h, http.MethodGet, "/api/messages/TIDAKADA", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/messages/TIDAKADA = %d, want 404", rec.Code)
	}
}

func TestGracefulShutdownOnContextCancel(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	mgr, err := wa.NewManager(dbPath, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer mgr.Close()

	port := freePort(t)
	srv := New(mgr, config.Config{Port: port, DBPath: dbPath})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Start(ctx) }()

	// tunggu server siap
	url := "http://127.0.0.1:" + port + "/health"
	ready := false
	for i := 0; i < 50; i++ {
		if resp, err := http.Get(url); err == nil {
			resp.Body.Close()
			ready = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !ready {
		t.Fatalf("server tidak siap di port %s", port)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Start setelah cancel = %v, want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("server tidak berhenti setelah context dibatalkan")
	}
	// setelah berhenti, koneksi harus ditolak
	if resp, err := http.Get(url); err == nil {
		resp.Body.Close()
		t.Fatalf("server masih menerima koneksi setelah shutdown")
	}
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("freePort: %v", err)
	}
	defer ln.Close()
	return strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
}

func TestRootListsFeatures(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/", "", nil)
	for _, want := range []string{"send_async", "message_history", "groups_management", "rate_limit", "api_keys"} {
		if !strings.Contains(rec.Body.String(), `"`+want+`"`) {
			t.Fatalf("root tidak memuat fitur %q: %s", want, rec.Body.String())
		}
	}
}
