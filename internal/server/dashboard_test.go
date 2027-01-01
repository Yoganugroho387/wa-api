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

func TestDashboardPublic(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{
		APIToken:          "rahasia123",
		DashboardUsername: "admin",
		DashboardPassword: "sandi456",
	})
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodGet, "/dashboard", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /dashboard = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("Content-Type /dashboard = %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("Cache-Control /dashboard = %q, want no-store", cc)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"WA API", "Dashboard", "/dashboard/app.css", "/dashboard/app.js",
		"Yoganugroho387", "https://github.com/Yoganugroho387/wa-api", "WA API by Yoganugroho387",
		"Masuk", "Username", "Password", "DASHBOARD_USERNAME", "DASHBOARD_PASSWORD", "/docs",
		"accountSelect", `data-page="akun"`, "loginForm", "nav-item",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/dashboard tidak memuat %q", want)
		}
	}
	if strings.Contains(body, "{{") {
		t.Fatalf("/dashboard masih mengandung placeholder")
	}
	for _, secret := range []string{"rahasia123", "sandi456"} {
		if strings.Contains(body, secret) {
			t.Fatalf("/dashboard tidak boleh memuat kredensial (%q)", secret)
		}
	}
	if strings.Contains(body, "data-theme") {
		t.Fatalf("/dashboard harus memakai tema terang")
	}

	// Aset CSS dan JS publik.
	css := doRequest(h, http.MethodGet, "/dashboard/app.css", "", nil)
	if css.Code != http.StatusOK || !strings.Contains(css.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("GET /dashboard/app.css = %d (%q)", css.Code, css.Header().Get("Content-Type"))
	}
	cssBody := css.Body.String()
	for _, want := range []string{"#2c8160", ".sidebar", ".stat", ".panel", ".tbl", ".login-card"} {
		if !strings.Contains(cssBody, want) {
			t.Fatalf("/dashboard/app.css tidak memuat gaya dashboard %q", want)
		}
	}
	js := doRequest(h, http.MethodGet, "/dashboard/app.js", "", nil)
	if js.Code != http.StatusOK || !strings.Contains(js.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("GET /dashboard/app.js = %d (%q)", js.Code, js.Header().Get("Content-Type"))
	}
	jsBody := js.Body.String()
	for _, want := range []string{
		"/api/dashboard/login", "/api/dashboard/logout", "/api/dashboard/session",
		"/api/status", "/api/login/qr", "/api/login/pair", "/api/send/text", "/api/inbox",
		"/api/groups", "/api/chats", "/api/chats/messages", "/api/chats/info", "/api/webhook/deliveries", "/api/logs", "/api/accounts",
	} {
		if !strings.Contains(jsBody, want) {
			t.Fatalf("/dashboard/app.js tidak memanggil %q", want)
		}
	}
	if strings.Contains(jsBody, "X-API-Key") || strings.Contains(jsBody, "setItem('wa-api-dash-token'") || strings.Contains(jsBody, "THEME_KEY") {
		t.Fatalf("/dashboard/app.js tidak boleh memakai token API atau tema gelap lama dari browser")
	}
	for _, secret := range []string{"rahasia123", "sandi456"} {
		if strings.Contains(jsBody, secret) {
			t.Fatalf("/dashboard/app.js tidak boleh memuat kredensial (%q)", secret)
		}
	}

	// Aset tak dikenal 404, bukan 401 (dashboard tetap publik).
	if rec := doRequest(h, http.MethodGet, "/dashboard/tidak-ada", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /dashboard/tidak-ada = %d, want 404", rec.Code)
	}

	// Trailing slash diarahkan ke /dashboard.
	rec = doRequest(h, http.MethodGet, "/dashboard/", "", nil)
	if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/dashboard" {
		t.Fatalf("GET /dashboard/ = %d loc=%q, want 301 /dashboard", rec.Code, rec.Header().Get("Location"))
	}

	// API tetap terproteksi token meski dashboard publik.
	if rec := doRequest(h, http.MethodGet, "/api/status", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/status tanpa token = %d, want 401", rec.Code)
	}

	// Info aplikasi menyebut lokasi dashboard.
	root := doRequest(h, http.MethodGet, "/", "", nil)
	if root.Code != http.StatusOK || !strings.Contains(root.Body.String(), `"dashboard":"/dashboard"`) {
		t.Fatalf("GET / tidak memuat dashboard: %s", root.Body.String())
	}
}

func TestDashboardLoginSession(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{
		APIToken:          "rahasia123",
		DashboardUsername: "admin",
		DashboardPassword: "sandi456",
	})
	defer cleanup()
	h := srv.Handler()

	// Belum login: session false, API 401.
	rec := doRequest(h, http.MethodGet, "/api/dashboard/session", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"authenticated":false`) || !strings.Contains(rec.Body.String(), `"configured":true`) {
		t.Fatalf("GET /api/dashboard/session = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/status tanpa sesi = %d, want 401", rec.Code)
	}

	// Kredensial salah ditolak.
	bad := doRequest(h, http.MethodPost, "/api/dashboard/login", `{"username":"admin","password":"salah"}`, map[string]string{"Content-Type": "application/json"})
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("login password salah = %d, want 401", bad.Code)
	}
	badUser := doRequest(h, http.MethodPost, "/api/dashboard/login", `{"username":"root","password":"sandi456"}`, map[string]string{"Content-Type": "application/json"})
	if badUser.Code != http.StatusUnauthorized {
		t.Fatalf("login username salah = %d, want 401", badUser.Code)
	}

	// Kredensial benar: dapat cookie sesi HttpOnly.
	rec = doRequest(h, http.MethodPost, "/api/dashboard/login", `{"username":"admin","password":"sandi456"}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusOK {
		t.Fatalf("login benar = %d %s", rec.Code, rec.Body.String())
	}
	var loginResp struct {
		Status bool `json:"status"`
		Data   struct {
			User string `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &loginResp); err != nil || !loginResp.Status || loginResp.Data.User != "admin" {
		t.Fatalf("respons login tidak valid: %s", rec.Body.String())
	}
	var sessionCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == dashCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatalf("cookie sesi %s tidak dikirim", dashCookieName)
	}
	if !sessionCookie.HttpOnly || sessionCookie.Path != "/" {
		t.Fatalf("cookie sesi tidak aman: %+v", sessionCookie)
	}
	cookieHeader := map[string]string{"Cookie": dashCookieName + "=" + sessionCookie.Value}

	// Dengan cookie sesi, API bisa diakses tanpa API token.
	rec = doRequest(h, http.MethodGet, "/api/status", "", cookieHeader)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/status dengan sesi = %d, want 200", rec.Code)
	}
	rec = doRequest(h, http.MethodGet, "/api/dashboard/session", "", cookieHeader)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"authenticated":true`) || !strings.Contains(rec.Body.String(), `"user":"admin"`) {
		t.Fatalf("session dengan cookie = %d %s", rec.Code, rec.Body.String())
	}

	// Cookie palsu ditolak.
	fake := map[string]string{"Cookie": dashCookieName + "=palsu"}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", fake); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/status dengan cookie palsu = %d, want 401", rec.Code)
	}

	// Logout menghapus sesi.
	rec = doRequest(h, http.MethodPost, "/api/dashboard/logout", "", cookieHeader)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/dashboard/logout = %d", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", cookieHeader); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/status setelah logout = %d, want 401", rec.Code)
	}
	rec = doRequest(h, http.MethodGet, "/api/dashboard/session", "", cookieHeader)
	if !strings.Contains(rec.Body.String(), `"authenticated":false`) {
		t.Fatalf("session setelah logout = %s", rec.Body.String())
	}
}

func TestDashboardLoginNotConfigured(t *testing.T) {
	srv, cleanup := newTestServerWithConfig(t, config.Config{APIToken: "rahasia123"})
	defer cleanup()
	h := srv.Handler()

	rec := doRequest(h, http.MethodGet, "/api/dashboard/session", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"configured":false`) {
		t.Fatalf("session tanpa password env = %d %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(h, http.MethodPost, "/api/dashboard/login", `{"username":"admin","password":""}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("login tanpa DASHBOARD_PASSWORD = %d, want 503", rec.Code)
	}
	if rec := doRequest(h, http.MethodGet, "/api/status", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/status tetap 401, dapat %d", rec.Code)
	}
}
