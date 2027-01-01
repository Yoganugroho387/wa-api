// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// dashCookieName adalah nama cookie sesi login dashboard web.
	dashCookieName = "wa_dash_session"
	// dashSessionTTL adalah masa berlaku sesi dashboard (12 jam).
	dashSessionTTL = 12 * time.Hour
)

// dashboardSession adalah satu sesi login dashboard di memori server.
type dashboardSession struct {
	User    string
	Expires time.Time
}

// dashboardSessionStore menyimpan sesi login dashboard yang aktif.
type dashboardSessionStore struct {
	mu       sync.Mutex
	ttl      time.Duration
	sessions map[string]dashboardSession
}

func newDashboardSessionStore(ttl time.Duration) *dashboardSessionStore {
	if ttl <= 0 {
		ttl = dashSessionTTL
	}
	return &dashboardSessionStore{
		ttl:      ttl,
		sessions: make(map[string]dashboardSession),
	}
}

// Create membuat sesi baru dan mengembalikan ID sesi serta waktu kedaluwarsa.
func (st *dashboardSessionStore) Create(user string) (string, time.Time, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", time.Time{}, err
	}
	id := hex.EncodeToString(buf)
	now := time.Now()
	expires := now.Add(st.ttl)

	st.mu.Lock()
	defer st.mu.Unlock()
	for k, sess := range st.sessions {
		if now.After(sess.Expires) {
			delete(st.sessions, k)
		}
	}
	st.sessions[id] = dashboardSession{User: user, Expires: expires}
	return id, expires, nil
}

// Get mengembalikan nama user bila sesi masih valid.
func (st *dashboardSessionStore) Get(id string) (string, bool) {
	if id == "" {
		return "", false
	}
	now := time.Now()
	st.mu.Lock()
	defer st.mu.Unlock()
	sess, ok := st.sessions[id]
	if !ok {
		return "", false
	}
	if now.After(sess.Expires) {
		delete(st.sessions, id)
		return "", false
	}
	return sess.User, true
}

// Delete menghapus sesi (logout).
func (st *dashboardSessionStore) Delete(id string) {
	if id == "" {
		return
	}
	st.mu.Lock()
	delete(st.sessions, id)
	st.mu.Unlock()
}

// dashboardSessionUser membaca cookie sesi dan mengembalikan user bila valid.
func (s *Server) dashboardSessionUser(r *http.Request) (string, bool) {
	if s.dashSessions == nil {
		return "", false
	}
	c, err := r.Cookie(dashCookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	return s.dashSessions.Get(c.Value)
}

// dashboardLoginConfigured melaporkan apakah login dashboard sudah diatur lewat env.
func (s *Server) dashboardLoginConfigured() bool {
	return strings.TrimSpace(s.cfg.DashboardPassword) != ""
}

// handleDashboardLogin memproses POST /api/dashboard/login (username & password dari env).
func (s *Server) handleDashboardLogin(w http.ResponseWriter, r *http.Request) {
	if !s.dashboardLoginConfigured() {
		fail(w, http.StatusServiceUnavailable, "login dashboard belum dikonfigurasi: atur DASHBOARD_USERNAME dan DASHBOARD_PASSWORD di environment")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	userOK := subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.Username)), []byte(s.cfg.DashboardUsername)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(s.cfg.DashboardPassword)) == 1
	if !userOK || !passOK {
		fail(w, http.StatusUnauthorized, "username atau password salah")
		return
	}
	id, expires, err := s.dashSessions.Create(s.cfg.DashboardUsername)
	if err != nil {
		fail(w, http.StatusInternalServerError, "gagal membuat sesi login")
		return
	}
	setAuthInfo(r, authInfo{KeyName: "dashboard:" + s.cfg.DashboardUsername, Role: "admin"})
	http.SetCookie(w, &http.Cookie{
		Name:     dashCookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.dashSessions.ttl.Seconds()),
		Expires:  expires,
	})
	ok(w, map[string]any{
		"user":       s.cfg.DashboardUsername,
		"expires_at": expires.Format(time.RFC3339),
	})
}

// handleDashboardLogout memproses POST /api/dashboard/logout.
func (s *Server) handleDashboardLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(dashCookieName); err == nil && c.Value != "" {
		if s.dashSessions != nil {
			s.dashSessions.Delete(c.Value)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     dashCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
	ok(w, map[string]any{"message": "keluar dari dashboard"})
}

// handleDashboardSession memproses GET /api/dashboard/session untuk cek status login.
func (s *Server) handleDashboardSession(w http.ResponseWriter, r *http.Request) {
	user, authed := s.dashboardSessionUser(r)
	data := map[string]any{
		"authenticated": authed,
		"configured":    s.dashboardLoginConfigured(),
	}
	if authed {
		data["user"] = user
	}
	ok(w, data)
}
