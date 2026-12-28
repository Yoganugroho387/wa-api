// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"wa-api/internal/config"
)

// checkResponse memastikan status code dan bentuk JSON standar {status, data/error}.
func checkResponse(t *testing.T, label, method, path, body string, h http.Handler, headers map[string]string, wantCode int) map[string]any {
	t.Helper()
	rec := doRequest(h, method, path, body, headers)
	if rec.Code != wantCode {
		t.Fatalf("%s %s = %d, want %d (body: %s)", method, path, rec.Code, wantCode, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%s %s: body bukan JSON valid: %v (%s)", method, path, err, rec.Body.String())
	}
	if wantCode >= 400 {
		if resp["status"] != false {
			t.Fatalf("%s %s: status harus false: %s", method, path, rec.Body.String())
		}
		if _, ok := resp["error"].(string); !ok {
			t.Fatalf("%s %s: error harus berupa string: %s", method, path, rec.Body.String())
		}
	} else {
		if resp["status"] != true {
			t.Fatalf("%s %s: status harus true: %s", method, path, rec.Body.String())
		}
		if _, ok := resp["data"]; !ok {
			t.Fatalf("%s %s: data tidak ada: %s", method, path, rec.Body.String())
		}
	}
	if got := doRequest(h, method, path, body, headers).Header().Get("X-Powered-By"); got != "WA API by Yoganugroho387" {
		t.Fatalf("%s %s: X-Powered-By = %q", method, path, got)
	}
	return resp
}

func TestAdditionalSendEndpointsHTTP(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	jsonHeader := map[string]string{"Content-Type": "application/json"}

	cases := []struct {
		path string
		body string
		want int
	}{
		// stiker
		{"/api/send/sticker", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/sticker", `{"to":"6281","url":"https://example.com/a.webp"}`, http.StatusConflict},
		{"/api/send/sticker", `{"to":"6281","sticker_base64":"aGVsbG8="}`, http.StatusConflict},
		// poll
		{"/api/send/poll", `{"to":"6281","name":"Pilihan?","options":["A"]}`, http.StatusBadRequest},
		{"/api/send/poll", `{"to":"6281","name":"Pilihan?","options":["A","B"],"selectable_count":3}`, http.StatusBadRequest},
		{"/api/send/poll", `{"to":"6281","name":"Pilihan?","options":["A","B"]}`, http.StatusConflict},
		{"/api/send/poll", `{"to":"6281","question":"Pilihan?","options":["A","B"],"selectable_count":2}`, http.StatusConflict},
		// poll vote
		{"/api/send/poll-vote", `{"to":"6281"}`, http.StatusBadRequest},
		{"/api/send/poll-vote", `{"to":"6281","poll_id":"POLL1"}`, http.StatusBadRequest},
		{"/api/send/poll-vote", `{"to":"6281","poll_id":"POLL1","options":["A"]}`, http.StatusConflict},
		{"/api/send/poll-vote", `{"to":"6281","poll_id":"POLL1","option":"A"}`, http.StatusConflict},
		// pesan sementara
		{"/api/send/disappearing", `{"to":"6281","timer":"kadang"}`, http.StatusBadRequest},
		{"/api/send/disappearing", `{"to":"6281","timer":"7d"}`, http.StatusConflict},
		{"/api/send/disappearing", `{"to":"6281"}`, http.StatusConflict},
		{"/api/send/disappearing/default", `{"timer":"kadang"}`, http.StatusBadRequest},
		{"/api/send/disappearing/default", `{"timer":"1d"}`, http.StatusConflict},
		// panggilan & presence
		{"/api/call/reject", `{"from":"6281"}`, http.StatusBadRequest},
		{"/api/call/reject", `{"from":"6281","call_id":"CALL1"}`, http.StatusConflict},
		{"/api/presence/subscribe", `{}`, http.StatusBadRequest},
		{"/api/presence/subscribe", `{"jid":"6281"}`, http.StatusConflict},
		// komentar & reaksi terenkripsi
		{"/api/send/comment", `{"chat":"6281","message_id":"M1"}`, http.StatusBadRequest},
		{"/api/send/comment", `{"chat":"6281","message_id":"M1","text":"Komentar"}`, http.StatusConflict},
		{"/api/send/encrypted-reaction", `{"chat":"6281","message_id":"M1","emoji":"123456789"}`, http.StatusBadRequest},
		{"/api/send/encrypted-reaction", `{"chat":"6281","message_id":"M1","emoji":"👍"}`, http.StatusConflict},
	}
	for _, c := range cases {
		checkResponse(t, "send", http.MethodPost, c.path, c.body, h, jsonHeader, c.want)
	}

	// POST /api/status tidak boleh ada (yang ada hanya GET /api/status dan POST /api/status-message).
	if rec := doRequest(h, http.MethodPost, "/api/status", `{"text":"Halo"}`, jsonHeader); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/status = %d, want 405: %s", rec.Code, rec.Body.String())
	}
}

func TestPrivacyAndAccountEndpointsHTTP(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	jsonHeader := map[string]string{"Content-Type": "application/json"}

	// GET tanpa login -> 409
	for _, path := range []string{
		"/api/privacy", "/api/status-privacy", "/api/contact-qr",
		"/api/business/profile?jid=6281", "/api/devices?jid=6281",
		"/api/bots", "/api/bots/profiles", "/api/push/config", "/api/blocklist",
	} {
		checkResponse(t, "account", http.MethodGet, path, "", h, nil, http.StatusConflict)
	}
	// GET validasi query
	checkResponse(t, "account", http.MethodGet, "/api/business/profile", "", h, nil, http.StatusBadRequest)
	checkResponse(t, "account", http.MethodGet, "/api/devices", "", h, nil, http.StatusBadRequest)

	postCases := []struct {
		path string
		body string
		want int
	}{
		{"/api/privacy", `{"name":"ngawur","value":"all"}`, http.StatusBadRequest},
		{"/api/privacy", `{"name":"last_seen","value":""}`, http.StatusBadRequest},
		{"/api/privacy", `{"name":"last_seen","value":"all"}`, http.StatusConflict},
		{"/api/privacy", `{"key":"read_receipts","value":"contacts"}`, http.StatusConflict},
		{"/api/status-message", `{}`, http.StatusBadRequest},
		{"/api/status-message", `{"text":"Halo status"}`, http.StatusConflict},
		{"/api/status-message", `{"emoji":"😀"}`, http.StatusConflict},
		{"/api/contact-qr/resolve", `{}`, http.StatusBadRequest},
		{"/api/contact-qr/resolve", `{"code":"abc"}`, http.StatusConflict},
		{"/api/business/resolve-link", `{}`, http.StatusBadRequest},
		{"/api/business/resolve-link", `{"code":"abc"}`, http.StatusConflict},
		{"/api/orders/details", `{"order_id":"O1"}`, http.StatusBadRequest},
		{"/api/orders/details", `{"order_id":"O1","token":"T"}`, http.StatusConflict},
		{"/api/push/register", `{"type":"ngawur"}`, http.StatusBadRequest},
		{"/api/push/register", `{"type":"fcm"}`, http.StatusBadRequest},
		{"/api/push/register", `{"type":"web"}`, http.StatusBadRequest},
		{"/api/push/register", `{"type":"fcm","token":"abc"}`, http.StatusConflict},
		{"/api/push/register", `{"type":"web","endpoint":"https://x","auth":"a","p256dh":"b"}`, http.StatusConflict},
		{"/api/send/receipt", `{}`, http.StatusBadRequest},
		{"/api/send/receipt", `{"message_id":"M1","type":"ngawur"}`, http.StatusBadRequest},
		{"/api/send/receipt", `{"message_id":"M1","type":"read"}`, http.StatusConflict},
		{"/api/blocklist", `{}`, http.StatusBadRequest},
		{"/api/blocklist", `{"jid":"6281","action":"ngawur"}`, http.StatusBadRequest},
		{"/api/blocklist", `{"jid":"6281","action":"block"}`, http.StatusConflict},
		{"/api/blocklist", `{"to":"6281","action":"unblock"}`, http.StatusConflict},
	}
	for _, c := range postCases {
		checkResponse(t, "account", http.MethodPost, c.path, c.body, h, jsonHeader, c.want)
	}

	// force-active tidak butuh koneksi
	resp := checkResponse(t, "account", http.MethodPost, "/api/receipt/force-active", `{}`, h, jsonHeader, http.StatusOK)
	data, _ := resp["data"].(map[string]any)
	if data["force_active_delivery_receipts"] != true {
		t.Fatalf("force-active default = %v, want true", data)
	}
	resp = checkResponse(t, "account", http.MethodPost, "/api/receipt/force-active", `{"active":false}`, h, jsonHeader, http.StatusOK)
	data, _ = resp["data"].(map[string]any)
	if data["force_active_delivery_receipts"] != false {
		t.Fatalf("force-active false = %v", data)
	}
}

func TestGroupExtraEndpointsHTTP(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	jsonHeader := map[string]string{"Content-Type": "application/json"}

	getCases := []struct {
		path string
		want int
	}{
		{"/api/groups/info-from-link", http.StatusBadRequest},
		{"/api/groups/info-from-link?link=https://chat.whatsapp.com/ABC", http.StatusConflict},
		{"/api/groups/sub-groups", http.StatusBadRequest},
		{"/api/groups/sub-groups?jid=6281", http.StatusBadRequest},
		{"/api/groups/sub-groups?jid=123@g.us", http.StatusConflict},
		{"/api/groups/linked-participants", http.StatusBadRequest},
		{"/api/groups/linked-participants?community=123@g.us", http.StatusConflict},
	}
	for _, c := range getCases {
		checkResponse(t, "group", http.MethodGet, c.path, "", h, nil, c.want)
	}

	postCases := []struct {
		path string
		body string
		want int
	}{
		{"/api/groups/member-add-mode", `{"jid":"6281","mode":"admin"}`, http.StatusBadRequest},
		{"/api/groups/member-add-mode", `{"jid":"123@g.us","mode":"ngawur"}`, http.StatusBadRequest},
		{"/api/groups/member-add-mode", `{"jid":"123@g.us","mode":"admin"}`, http.StatusConflict},
		{"/api/groups/description", `{"jid":"123@g.us","description":""}`, http.StatusBadRequest},
		{"/api/groups/description", `{"jid":"123@g.us","description":"Deskripsi"}`, http.StatusConflict},
		{"/api/groups/info-from-invite", `{"jid":"123@g.us","inviter":"6281","code":"CODE"}`, http.StatusConflict},
		{"/api/groups/info-from-invite", `{"jid":"6281","inviter":"6281","code":"CODE"}`, http.StatusBadRequest},
		{"/api/groups/join-invite", `{"jid":"123@g.us","inviter":"6281","code":"CODE"}`, http.StatusConflict},
		{"/api/groups/join-invite", `{"jid":"123@g.us","inviter":"6281"}`, http.StatusBadRequest},
		{"/api/groups/link", `{"parent":"6281","child":"456@g.us"}`, http.StatusBadRequest},
		{"/api/groups/link", `{"parent":"123@g.us","child":"456@g.us"}`, http.StatusConflict},
		{"/api/groups/unlink", `{"parent":"123@g.us","child":"456@g.us"}`, http.StatusConflict},
	}
	for _, c := range postCases {
		checkResponse(t, "group", http.MethodPost, c.path, c.body, h, jsonHeader, c.want)
	}
}

func TestMediaAndInboxEndpointsHTTP(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	jsonHeader := map[string]string{"Content-Type": "application/json"}

	// media download: validasi, proto invalid, id tidak ada
	checkResponse(t, "media", http.MethodPost, "/api/media/download", `{}`, h, jsonHeader, http.StatusBadRequest)
	checkResponse(t, "media", http.MethodPost, "/api/media/download", `{"proto_base64":"!!!"}`, h, jsonHeader, http.StatusBadRequest)
	rec := doRequest(h, http.MethodPost, "/api/media/download", `{"proto_base64":"////"}`, jsonHeader)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "protobuf") {
		t.Fatalf("POST /api/media/download proto invalid = %d: %s", rec.Code, rec.Body.String())
	}
	checkResponse(t, "media", http.MethodPost, "/api/media/download", `{"id":"tidak-ada"}`, h, jsonHeader, http.StatusNotFound)
	// protobuf valid (kosong) -> lanjut cek koneksi -> 409
	checkResponse(t, "media", http.MethodPost, "/api/media/download", `{"proto_base64":"CgA="}`, h, jsonHeader, http.StatusConflict)
	// pesan tanpa thumbnail -> 400 (validasi sebelum cek koneksi)
	checkResponse(t, "media", http.MethodPost, "/api/media/download", `{"proto_base64":"CgA=","thumbnail":true}`, h, jsonHeader, http.StatusBadRequest)

	// media path & delete & retry
	checkResponse(t, "media", http.MethodPost, "/api/media/download-path", `{}`, h, jsonHeader, http.StatusBadRequest)
	checkResponse(t, "media", http.MethodPost, "/api/media/download-path", `{"direct_path":"/a"}`, h, jsonHeader, http.StatusConflict)
	checkResponse(t, "media", http.MethodPost, "/api/media/delete", `{"media_type":"ngawur","direct_path":"/a","file_enc_sha256":"aGVsbG8="}`, h, jsonHeader, http.StatusBadRequest)
	checkResponse(t, "media", http.MethodPost, "/api/media/delete", `{"media_type":"image","direct_path":"/a","file_enc_sha256":"!!!"}`, h, jsonHeader, http.StatusBadRequest)
	checkResponse(t, "media", http.MethodPost, "/api/media/delete", `{"media_type":"image","direct_path":"/a","file_enc_sha256":"aGVsbG8="}`, h, jsonHeader, http.StatusConflict)
	checkResponse(t, "media", http.MethodPost, "/api/media/retry", `{"chat":"6281","media_key":"aGVsbG8="}`, h, jsonHeader, http.StatusBadRequest)
	checkResponse(t, "media", http.MethodPost, "/api/media/retry", `{"chat":"6281","message_id":"M1","media_key":"!!!"}`, h, jsonHeader, http.StatusBadRequest)
	checkResponse(t, "media", http.MethodPost, "/api/media/retry", `{"chat":"6281","message_id":"M1","media_key":"aGVsbG8="}`, h, jsonHeader, http.StatusConflict)

	// inbox kosong
	resp := checkResponse(t, "inbox", http.MethodGet, "/api/inbox", "", h, nil, http.StatusOK)
	data, _ := resp["data"].(map[string]any)
	if data["total"] != float64(0) || data["limit"] != float64(50) || data["offset"] != float64(0) {
		t.Fatalf("GET /api/inbox data = %v", data)
	}
	items, ok := data["items"].([]any)
	if !ok || len(items) != 0 {
		t.Fatalf("GET /api/inbox items = %v, want []", data["items"])
	}
	// inbox tidak ada -> 404
	for _, c := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/inbox/tidak-ada"},
		{http.MethodGet, "/api/inbox/999"},
		{http.MethodDelete, "/api/inbox/999"},
		{http.MethodPost, "/api/inbox/999/download"},
	} {
		rec := doRequest(h, c.method, c.path, "", nil)
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "pesan masuk tidak ditemukan") {
			t.Fatalf("%s %s = %d: %s", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}

func TestInfraEndpointsHTTP(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	h := srv.Handler()
	jsonHeader := map[string]string{"Content-Type": "application/json"}

	postCases := []struct {
		path string
		body string
		want int
	}{
		{"/api/history/sync", `{"count":200}`, http.StatusBadRequest},
		{"/api/history/sync", `{"count":10}`, http.StatusConflict},
		{"/api/appstate/fetch", `{"name":"ngawur"}`, http.StatusBadRequest},
		{"/api/appstate/fetch", `{"name":"regular"}`, http.StatusConflict},
		{"/api/appstate/not-dirty", `{}`, http.StatusBadRequest},
		{"/api/appstate/not-dirty", `{"clean_type":"regular_low"}`, http.StatusConflict},
		{"/api/passive", `{}`, http.StatusConflict},
		{"/api/decrypt/event", `{"chat":"6281","message_id":"M1","type":"ngawur","proto":"aGVsbG8="}`, http.StatusBadRequest},
		{"/api/decrypt/event", `{"chat":"6281","message_id":"M1","proto":"!!!"}`, http.StatusBadRequest},
		{"/api/decrypt/event", `{"chat":"6281","message_id":"M1","proto":"////"}`, http.StatusBadRequest},
		{"/api/decrypt/event", `{"chat":"6281","message_id":"M1","proto":"CgJoaQ=="}`, http.StatusConflict},
		{"/api/decrypt/event", `{"chat":"6281","message_id":"M1"}`, http.StatusBadRequest},
	}
	for _, c := range postCases {
		checkResponse(t, "infra", http.MethodPost, c.path, c.body, h, jsonHeader, c.want)
	}

	// sticker pack
	checkResponse(t, "infra", http.MethodGet, "/api/sticker-pack", "", h, nil, http.StatusBadRequest)
	checkResponse(t, "infra", http.MethodGet, "/api/sticker-pack?pack_id=abc", "", h, nil, http.StatusConflict)

	// proxy dinamis
	resp := checkResponse(t, "infra", http.MethodGet, "/api/proxy", "", h, nil, http.StatusOK)
	data, _ := resp["data"].(map[string]any)
	if data["proxy"] != "" {
		t.Fatalf("proxy awal = %v, want kosong", data["proxy"])
	}
	checkResponse(t, "infra", http.MethodPost, "/api/proxy", `{"proxy":"ftp://127.0.0.1:21"}`, h, jsonHeader, http.StatusBadRequest)
	checkResponse(t, "infra", http.MethodPost, "/api/proxy", `{"proxy":"socks5://127.0.0.1:1080","no_media":true}`, h, jsonHeader, http.StatusOK)
	resp = checkResponse(t, "infra", http.MethodGet, "/api/proxy", "", h, nil, http.StatusOK)
	data, _ = resp["data"].(map[string]any)
	if data["proxy"] != "socks5://127.0.0.1:1080" {
		t.Fatalf("proxy setelah set = %v", data["proxy"])
	}
	// status ikut menampilkan proxy
	resp = checkResponse(t, "infra", http.MethodGet, "/api/status", "", h, nil, http.StatusOK)
	data, _ = resp["data"].(map[string]any)
	if data["proxy"] != "socks5://127.0.0.1:1080" {
		t.Fatalf("status.proxy = %v", data["proxy"])
	}
	checkResponse(t, "infra", http.MethodPost, "/api/proxy", `{}`, h, jsonHeader, http.StatusOK)
	resp = checkResponse(t, "infra", http.MethodGet, "/api/proxy", "", h, nil, http.StatusOK)
	data, _ = resp["data"].(map[string]any)
	if data["proxy"] != "" {
		t.Fatalf("proxy setelah reset = %v, want kosong", data["proxy"])
	}

	// reset koneksi tidak butuh koneksi aktif
	resp = checkResponse(t, "infra", http.MethodPost, "/api/connection/reset", "", h, nil, http.StatusOK)
	data, _ = resp["data"].(map[string]any)
	if data["reset"] != true {
		t.Fatalf("connection/reset = %v", data)
	}
}

func TestProxyConfigAppliedToServer(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{
		ProxyURL:     "socks5://127.0.0.1:1080",
		ProxyNoMedia: true,
	})
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodGet, "/api/proxy", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"proxy":"socks5://127.0.0.1:1080"`) {
		t.Fatalf("GET /api/proxy = %d: %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodGet, "/api/status", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"proxy":"socks5://127.0.0.1:1080"`) {
		t.Fatalf("GET /api/status = %d: %s", rec.Code, rec.Body.String())
	}

	// proxy tidak valid di konfigurasi tidak boleh membuat server gagal jalan
	srvBad, cleanupBad := newTestServerWithConfig(t, config.Config{ProxyURL: "ftp://salah"})
	defer cleanupBad()
	rec = doRequest(srvBad.Handler(), http.MethodGet, "/api/proxy", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"proxy":""`) {
		t.Fatalf("GET /api/proxy proxy invalid = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRootVersionAndNewFeatures(t *testing.T) {
	srv, cleanup := newTestServer(t, "")
	defer cleanup()
	rec := doRequest(srv.Handler(), http.MethodGet, "/", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	var resp struct {
		Status bool `json:"status"`
		Data   struct {
			Version  string   `json:"version"`
			Features []string `json:"features"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("root bukan JSON valid: %v", err)
	}
	if !resp.Status || resp.Data.Version != "1.2.0" {
		t.Fatalf("root version = %q, want 1.2.0", resp.Data.Version)
	}
	seen := map[string]bool{}
	for _, f := range resp.Data.Features {
		seen[f] = true
	}
	for _, want := range []string{
		"send_sticker", "send_poll", "send_poll_vote", "send_disappearing_timer",
		"incoming_inbox", "download_incoming_media", "delete_media", "media_retry",
		"reject_call", "subscribe_presence", "privacy_settings", "status_privacy",
		"set_status", "contact_qr_link", "business_profile", "business_link",
		"order_details", "user_devices", "bot_list", "bot_profiles", "push_notifications",
		"blocklist", "history_sync", "appstate_fetch", "sticker_pack", "proxy",
		"encrypted_reaction", "encrypted_comment", "decrypt_event_message", "groups_extra",
	} {
		if !seen[want] {
			t.Fatalf("root features tidak memuat %q", want)
		}
	}
}

func TestReadonlyRoleOnNewEndpoints(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{
		APIKeys: "admin1:tokA:admin,reader:tokR:readonly",
	})
	defer cleanup()
	h := srv.Handler()

	// tanpa token -> 401
	if rec := doRequest(h, http.MethodGet, "/api/inbox", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/inbox tanpa token = %d, want 401", rec.Code)
	}
	// readonly boleh GET
	if rec := doRequest(h, http.MethodGet, "/api/inbox", "", map[string]string{"X-API-Key": "tokR"}); rec.Code != http.StatusOK {
		t.Fatalf("readonly GET /api/inbox = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	// readonly tidak boleh POST/DELETE
	if rec := doRequest(h, http.MethodPost, "/api/send/poll", `{"to":"6281","name":"Q","options":["A","B"]}`, map[string]string{"X-API-Key": "tokR", "Content-Type": "application/json"}); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly POST /api/send/poll = %d, want 403", rec.Code)
	}
	if rec := doRequest(h, http.MethodDelete, "/api/inbox/1", "", map[string]string{"X-API-Key": "tokR"}); rec.Code != http.StatusForbidden {
		t.Fatalf("readonly DELETE /api/inbox/1 = %d, want 403", rec.Code)
	}
	// admin diteruskan ke handler (belum login -> 409)
	if rec := doRequest(h, http.MethodPost, "/api/send/poll", `{"to":"6281","name":"Q","options":["A","B"]}`, map[string]string{"X-API-Key": "tokA", "Content-Type": "application/json"}); rec.Code != http.StatusConflict {
		t.Fatalf("admin POST /api/send/poll = %d, want 409", rec.Code)
	}
}
