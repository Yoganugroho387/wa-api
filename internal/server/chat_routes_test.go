// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"net/http"
	"testing"
)

func TestChatEndpoints(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()

	resp := checkResponse(t, "chats", http.MethodGet, "/api/chats", "", h, nil, http.StatusOK)
	data := resp["data"].(map[string]any)
	if data["total"] != float64(0) || data["connected"] != false {
		t.Fatalf("GET /api/chats data = %v", data)
	}
	if chats, ok := data["chats"].([]any); !ok || len(chats) != 0 {
		t.Fatalf("GET /api/chats chats = %v, want []", data["chats"])
	}

	resp = checkResponse(t, "chat messages", http.MethodGet, "/api/chats/messages?chat=628111@s.whatsapp.net", "", h, nil, http.StatusOK)
	if resp["data"].(map[string]any)["total"] != float64(0) {
		t.Fatalf("chat messages = %v", resp["data"])
	}

	resp = checkResponse(t, "chat info", http.MethodGet, "/api/chats/info?chat=628111@s.whatsapp.net", "", h, nil, http.StatusOK)
	info := resp["data"].(map[string]any)
	if info["phone"] != "628111" || info["is_group"] != false {
		t.Fatalf("chat info = %v", info)
	}

	checkResponse(t, "chat read", http.MethodPost, "/api/chats/read", `{"chat":"628111@s.whatsapp.net"}`, h, map[string]string{"Content-Type": "application/json"}, http.StatusOK)

	for _, c := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/chats/messages", ""},
		{http.MethodGet, "/api/chats/info", ""},
		{http.MethodPost, "/api/chats/read", `{}`},
	} {
		headers := map[string]string{"Content-Type": "application/json"}
		if rec := doRequest(h, c.method, c.path, c.body, headers); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s = %d, want 400: %s", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}
