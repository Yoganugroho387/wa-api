// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"wa-api/internal/config"
	"wa-api/internal/wa"
)

func newTestServer(t *testing.T, apiToken string) (*Server, func()) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	mgr, err := wa.NewManager(dbPath, apiToken)
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	srv := New(mgr, config.Config{Port: "0", DBPath: dbPath, APIToken: apiToken})
	return srv, mgr.Close
}

func doRequest(h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthAndRoot(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodGet, "/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want 200", rec.Code)
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if resp["status"] != true {
		t.Fatalf("expected status true, got %v", resp["status"])
	}

	rec = doRequest(h, http.MethodGet, "/", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}

	rec = doRequest(h, http.MethodGet, "/docs", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/api/send/text") {
		t.Fatalf("GET /docs failed: code=%d", rec.Code)
	}
}

func TestStatusEndpoint(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/api/status", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/status = %d, want 200", rec.Code)
	}
	var resp struct {
		Status bool `json:"status"`
		Data   struct {
			LoggedIn  bool   `json:"logged_in"`
			Connected bool   `json:"connected"`
			State     string `json:"state"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if !resp.Status || resp.Data.LoggedIn || resp.Data.Connected || resp.Data.State != "disconnected" {
		t.Fatalf("unexpected status payload: %+v", resp)
	}
}

func TestSendTextRequiresLogin(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodPost, "/api/send/text", `{"to":"6281234567890","message":"hi"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /api/send/text without login = %d, want 409", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "belum login") {
		t.Fatalf("expected not logged in error, got %s", rec.Body.String())
	}
}

func TestSendTextValidation(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodPost, "/api/send/text", `{invalid`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid JSON should return 400, got %d", rec.Code)
	}
}

func TestAuthMiddleware(t *testing.T) {
	srv, cleanup := newTestServer(t, "rahasia123")
	defer cleanup()
	h := srv.Handler()

	// Public endpoints allowed
	if rec := doRequest(h, http.MethodGet, "/health", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("/health should be public, got %d", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/docs", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("/docs should be public, got %d", rec.Code)
	}

	// Protected without token
	if rec := doRequest(h, http.MethodGet, "/api/status", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token should be 401, got %d", rec.Code)
	}
	// Wrong token
	if rec := doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-API-Key": "salah"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token should be 401, got %d", rec.Code)
	}
	// Correct X-API-Key
	if rec := doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"X-API-Key": "rahasia123"}); rec.Code != http.StatusOK {
		t.Fatalf("correct X-API-Key should be 200, got %d", rec.Code)
	}
	// Correct Bearer
	if rec := doRequest(h, http.MethodGet, "/api/status", "", map[string]string{"Authorization": "Bearer rahasia123"}); rec.Code != http.StatusOK {
		t.Fatalf("correct bearer should be 200, got %d", rec.Code)
	}
}

func TestCORSPreflight(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodOptions, "/api/status", "", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS should be 204, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected CORS header")
	}
}

func TestEventsEndpointEmpty(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/api/events", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/events = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"total":0`) {
		t.Fatalf("expected total 0, got %s", rec.Body.String())
	}
}

func TestQRNotFoundBeforeLogin(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/api/qr", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/qr before login = %d, want 404", rec.Code)
	}
	rec = doRequest(srv.Handler(), http.MethodGet, "/api/qr.png", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/qr.png before login = %d, want 404", rec.Code)
	}
}

func TestPairPhoneValidation(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodPost, "/api/login/pair", `{"phone":""}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty phone should be 400, got %d", rec.Code)
	}
}

func TestGroupsRequiresLogin(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/api/groups", "", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("GET /api/groups without login = %d, want 409", rec.Code)
	}
}

func TestSendMediaRequiresLogin(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodPost, "/api/send/media",
		`{"to":"6281234567890","type":"document","url":"https://example.com/a.pdf"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /api/send/media without login = %d, want 409", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "belum login") {
		t.Fatalf("expected not logged in error, got %s", rec.Body.String())
	}
}

func TestSendImageAcceptsBase64Field(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodPost, "/api/send/image",
		`{"to":"6281234567890","image_base64":"aGVsbG8=","caption":"tes","reply_to":"ABC"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /api/send/image with base64 without login = %d, want 409", rec.Code)
	}
}

func TestSendTextWithReplyField(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodPost, "/api/send/text",
		`{"to":"6281234567890","message":"balas","reply_to":"ABC123","reply_text":"halo"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /api/send/text with reply_to without login = %d, want 409", rec.Code)
	}
}

func TestSendBulkValidation(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodPost, "/api/send/bulk", `{"to":[],"message":"halo"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/send/bulk empty to = %d, want 400", rec.Code)
	}

	rec = doRequest(h, http.MethodPost, "/api/send/bulk", `{"to":["6281234567890"],"message":"halo"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /api/send/bulk without login = %d, want 409", rec.Code)
	}

	tooMany := `{"message":"halo","items":[` + strings.Repeat(`{"to":"6281"},`, 101) + `{"to":"6281"}]}`
	rec = doRequest(h, http.MethodPost, "/api/send/bulk", tooMany, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/send/bulk >100 items = %d, want 400", rec.Code)
	}
}

func TestDocsListsNewMediaEndpoints(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/docs", "", nil)
	body := rec.Body.String()
	for _, want := range []string{"/api/send/media", "/api/send/bulk", "image_base64", "reply_to"} {
		if !strings.Contains(body, want) {
			t.Fatalf("/docs missing %q", want)
		}
	}
}

func TestBrandingRootHeaderAndDocs(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodGet, "/", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	var root map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &root); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	data, _ := root["data"].(map[string]any)
	if data["author"] != "Yoganugroho387" {
		t.Fatalf("author = %v, want Yoganugroho387", data["author"])
	}
	if data["watermark"] != "WA API by Yoganugroho387" {
		t.Fatalf("watermark = %v", data["watermark"])
	}
	if data["repo"] != "https://github.com/Yoganugroho387/wa-api" {
		t.Fatalf("repo = %v", data["repo"])
	}
	if got := rec.Header().Get("X-Powered-By"); got != "WA API by Yoganugroho387" {
		t.Fatalf("X-Powered-By = %q", got)
	}

	rec = doRequest(h, http.MethodGet, "/docs", "", nil)
	body := rec.Body.String()
	for _, want := range []string{"WA API by Yoganugroho387", "dibuat oleh Yoganugroho387", "https://github.com/Yoganugroho387/wa-api"} {
		if !strings.Contains(body, want) {
			t.Fatalf("/docs missing branding %q", want)
		}
	}
	if strings.Contains(body, "{{") {
		t.Fatalf("/docs masih mengandung placeholder yang belum diganti")
	}
}

func TestBrandingHeaderOnProtectedEndpoint(t *testing.T) {
	srv, cleanup := newTestServer(t, "rahasia123")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/api/status", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if got := rec.Header().Get("X-Powered-By"); got != "WA API by Yoganugroho387" {
		t.Fatalf("X-Powered-By on 401 = %q", got)
	}
}
