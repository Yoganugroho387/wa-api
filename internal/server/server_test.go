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
