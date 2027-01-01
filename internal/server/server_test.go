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
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "SwaggerUIBundle") {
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
	if rec := doRequest(h, http.MethodGet, "/openapi.json", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("/openapi.json should be public, got %d", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/swagger-ui/swagger-ui.css", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("/swagger-ui/swagger-ui.css should be public, got %d", rec.Code)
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

func TestDocsUsesSwaggerUI(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodGet, "/docs", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /docs = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"SwaggerUIBundle", "/swagger-ui/swagger-ui.css", "/swagger-ui/swagger-ui-bundle.js", "/openapi.json"} {
		if !strings.Contains(body, want) {
			t.Fatalf("/docs tidak memuat %q", want)
		}
	}

	for file, ct := range map[string]string{
		"swagger-ui.css":                  "text/css",
		"swagger-ui-bundle.js":            "javascript",
		"swagger-ui-standalone-preset.js": "javascript",
	} {
		rec := doRequest(h, http.MethodGet, "/swagger-ui/"+file, "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /swagger-ui/%s = %d, want 200", file, rec.Code)
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), ct) {
			t.Fatalf("Content-Type %s = %q, want mengandung %q", file, rec.Header().Get("Content-Type"), ct)
		}
		if rec.Body.Len() == 0 {
			t.Fatalf("aset %s kosong", file)
		}
	}

	if rec := doRequest(h, http.MethodGet, "/swagger-ui/tidak-ada.js", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("aset tidak dikenal = %d, want 404", rec.Code)
	}
	// Path traversal ditolak: ServeMux membersihkan path (307) atau handler menolak (404).
	if rec := doRequest(h, http.MethodGet, "/swagger-ui/..%2Fdocs.go", "", nil); rec.Code == http.StatusOK {
		t.Fatalf("path traversal aset tidak boleh 200, got %d", rec.Code)
	}
}

func TestOpenAPISpec(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/openapi.json", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /openapi.json = %d, want 200", rec.Code)
	}
	var spec struct {
		OpenAPI string `json:"openapi"`
		Info    struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"info"`
		Paths map[string]map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatalf("spec bukan JSON valid: %v", err)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.0") {
		t.Fatalf("openapi = %q, want 3.0.x", spec.OpenAPI)
	}
	if !strings.Contains(spec.Info.Title, "WA API") {
		t.Fatalf("title = %q", spec.Info.Title)
	}
	if !strings.Contains(spec.Info.Description, "WA API by Yoganugroho387") {
		t.Fatalf("description watermark hilang: %q", spec.Info.Description)
	}
	wantPaths := []string{
		"/", "/health", "/docs", "/openapi.json", "/login",
		"/api/status", "/api/connect", "/api/disconnect", "/api/login/qr", "/api/qr", "/api/qr.png", "/api/login/pair", "/api/logout",
		"/api/accounts", "/api/accounts/{name}",
		"/api/send/text", "/api/send/image", "/api/send/media", "/api/send/video", "/api/send/audio", "/api/send/document", "/api/send/link-preview", "/api/send/bulk", "/api/check",
		"/api/groups", "/api/groups/create", "/api/groups/info", "/api/groups/participants",
		"/api/groups/name", "/api/groups/topic", "/api/groups/settings", "/api/groups/photo",
		"/api/groups/invite-link", "/api/groups/join", "/api/groups/leave",
		"/api/groups/requests", "/api/groups/approval-mode",
		"/api/profile-picture", "/api/user-info", "/api/events",
		"/api/webhook", "/api/webhook/test", "/api/webhook/deliveries", "/api/webhook/deliveries/{id}", "/api/webhook/retry",
		"/api/send/reaction", "/api/send/delete", "/api/send/edit", "/api/send/location", "/api/send/contact",
		"/api/send/read", "/api/send/typing", "/api/send/presence",
		"/api/send/async", "/api/queue", "/api/queue/retry", "/api/messages", "/api/messages/{id}",
		"/api/logs", "/api/logs/{id}",
		"/api/send/sticker", "/api/send/poll", "/api/send/poll-vote", "/api/send/disappearing", "/api/send/disappearing/default",
		"/api/call/reject", "/api/presence/subscribe",
		"/api/privacy", "/api/status-privacy", "/api/status-message", "/api/contact-qr", "/api/contact-qr/resolve",
		"/api/business/profile", "/api/business/resolve-link", "/api/orders/details", "/api/devices",
		"/api/bots", "/api/bots/profiles", "/api/push/config", "/api/push/register",
		"/api/receipt/force-active", "/api/send/receipt", "/api/blocklist",
		"/api/groups/member-add-mode", "/api/groups/description", "/api/groups/info-from-link",
		"/api/groups/info-from-invite", "/api/groups/join-invite", "/api/groups/sub-groups",
		"/api/groups/linked-participants", "/api/groups/link", "/api/groups/unlink",
		"/api/media/download", "/api/media/download-path", "/api/media/delete", "/api/media/retry",
		"/api/inbox", "/api/inbox/{id}", "/api/inbox/{id}/download",
		"/api/chats", "/api/chats/messages", "/api/chats/info", "/api/chats/read",
		"/api/history/sync", "/api/appstate/fetch", "/api/appstate/not-dirty", "/api/sticker-pack",
		"/api/proxy", "/api/passive", "/api/connection/reset", "/api/latest-version",
		"/api/decrypt/event", "/api/send/comment", "/api/send/encrypted-reaction",
	}
	for _, p := range wantPaths {
		if len(spec.Paths[p]) == 0 {
			t.Fatalf("spec tidak memuat path %q", p)
		}
	}
	for _, p := range []string{"/api/send/media", "/api/send/bulk", "/api/send/image", "/api/send/text",
		"/api/send/video", "/api/send/audio", "/api/send/document", "/api/send/link-preview",
		"/api/send/reaction", "/api/send/delete", "/api/send/edit", "/api/send/location", "/api/send/contact",
		"/api/send/read", "/api/send/typing", "/api/send/presence",
		"/api/accounts", "/api/webhook/retry", "/api/queue/retry", "/api/groups/requests", "/api/groups/approval-mode",
		"/api/send/async", "/api/groups/create", "/api/groups/participants",
		"/api/groups/name", "/api/groups/topic", "/api/groups/settings", "/api/groups/photo",
		"/api/groups/invite-link", "/api/groups/join", "/api/groups/leave"} {
		if _, ok := spec.Paths[p]["post"]; !ok {
			t.Fatalf("spec tidak memuat POST %q", p)
		}
	}
	for _, p := range []string{"/api/groups/info", "/api/queue", "/api/messages", "/api/messages/{id}",
		"/api/accounts", "/api/groups/requests", "/api/webhook/deliveries", "/api/webhook/deliveries/{id}",
		"/api/logs", "/api/logs/{id}", "/login"} {
		if _, ok := spec.Paths[p]["get"]; !ok {
			t.Fatalf("spec tidak memuat GET %q", p)
		}
	}
	for _, field := range []string{"image_base64", "reply_to", "reply_participant", "base64", "mime_type", "delay_ms",
		"emoji", "message_id", "display_name", "participants", "batch_id", "receipt", "is_locked", "is_announce",
		"matched_text", "message_ids", "join_approval_required", "event_id",
		"Forbidden", "TooManyRequests", "PayloadTooLarge"} {
		if !strings.Contains(rec.Body.String(), `"`+field+`"`) {
			t.Fatalf("spec tidak memuat field %q", field)
		}
	}
	// Endpoint publik harus tanpa security.
	for _, p := range []string{"/", "/health", "/docs", "/openapi.json", "/login"} {
		sec, ok := spec.Paths[p]["get"]["security"]
		if !ok {
			t.Fatalf("path publik %q tidak punya security: []", p)
		}
		if arr, ok := sec.([]any); !ok || len(arr) != 0 {
			t.Fatalf("security path publik %q = %v, want []", p, sec)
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
