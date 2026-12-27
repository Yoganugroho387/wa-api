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
	"testing"
	"time"

	"wa-api/internal/config"
	"wa-api/internal/wa"
)

func TestWebhookStatusDisabledByDefault(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/api/webhook", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/webhook = %d, want 200", rec.Code)
	}
	var resp struct {
		Status bool            `json:"status"`
		Data   wa.WebhookStats `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if !resp.Status || resp.Data.Enabled {
		t.Fatalf("webhook harus nonaktif: %+v", resp)
	}

	rec = doRequest(srv.Handler(), http.MethodPost, "/api/webhook/test", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/webhook/test tanpa WEBHOOK_URL = %d, want 400", rec.Code)
	}
}

func TestWebhookRequiresAuth(t *testing.T) {
	srv, cleanup := newTestServer(t, "rahasia123")
	defer cleanup()
	h := srv.Handler()
	if rec := doRequest(h, http.MethodGet, "/api/webhook", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/webhook tanpa token = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodPost, "/api/webhook/test", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /api/webhook/test tanpa token = %d, want 401", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/webhook", "", map[string]string{"X-API-Key": "rahasia123"}); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/webhook dengan token = %d, want 200", rec.Code)
	}
}

func TestWebhookTestEndpointSendsEvent(t *testing.T) {
	gotCh := make(chan []byte, 1)
	sigCh := make(chan string, 1)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotCh <- b
		sigCh <- r.Header.Get("X-WA-Signature")
		w.WriteHeader(http.StatusOK)
	}))
	defer hook.Close()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	mgr, err := wa.NewManager(dbPath, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer mgr.Close()
	srv := New(mgr, config.Config{
		Port:          "0",
		DBPath:        dbPath,
		WebhookURL:    hook.URL,
		WebhookSecret: "rahasia",
	})
	h := srv.Handler()

	// Dispatcher harus dipasang otomatis dari config.
	rec := doRequest(h, http.MethodGet, "/api/webhook", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/webhook = %d", rec.Code)
	}
	var status struct {
		Data struct {
			Enabled bool   `json:"enabled"`
			URL     string `json:"url"`
			Signed  bool   `json:"signed"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if !status.Data.Enabled || status.Data.URL != hook.URL || !status.Data.Signed {
		t.Fatalf("status webhook salah: %+v", status.Data)
	}
	if strings.Contains(rec.Body.String(), "rahasia") {
		t.Fatalf("response /api/webhook tidak boleh membocorkan secret")
	}

	rec = doRequest(h, http.MethodPost, "/api/webhook/test", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/webhook/test = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	select {
	case body := <-gotCh:
		var payload wa.WebhookPayload
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("payload bukan JSON valid: %v", err)
		}
		if payload.Type != "test" || payload.EventID == "" || payload.Timestamp == 0 {
			t.Fatalf("payload = %+v", payload)
		}
		if sig := <-sigCh; !wa.VerifyWebhookSignature("rahasia", body, sig) {
			t.Fatalf("signature tidak valid: %q", sig)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("webhook tidak menerima event test")
	}

	// Event test juga tercatat di /api/events.
	rec = doRequest(h, http.MethodGet, "/api/events", "", nil)
	if !strings.Contains(rec.Body.String(), `"type":"test"`) {
		t.Fatalf("/api/events tidak memuat event test: %s", rec.Body.String())
	}
}
