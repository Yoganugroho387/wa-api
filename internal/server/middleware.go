// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wa-api/internal/wa"
)

// authInfo disimpan di context request setelah autentikasi berhasil.
type authInfo struct {
	KeyName string
	Role    string
}

type authCtxKey struct{}

// authInfoHolder dipakai sebagai pointer di context agar authMiddleware bisa
// mengisi info token yang dibaca oleh loggingMiddleware (yang berada di luar auth).
type authInfoHolder struct {
	info authInfo
}

// authFromContext mengambil info token dari context request.
func authFromContext(r *http.Request) authInfo {
	if v, ok := r.Context().Value(authCtxKey{}).(*authInfoHolder); ok && v != nil {
		return v.info
	}
	if v, ok := r.Context().Value(authCtxKey{}).(authInfo); ok {
		return v
	}
	return authInfo{}
}

// setAuthInfo mengisi info autentikasi yang dibaca loggingMiddleware (audit log).
func setAuthInfo(r *http.Request, info authInfo) {
	if holder, ok := r.Context().Value(authCtxKey{}).(*authInfoHolder); ok && holder != nil {
		holder.info = info
	}
}

// clientIP mengambil IP klien dari RemoteAddr (tanpa port).
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// brandingMiddleware menambahkan header watermark aplikasi di setiap response.
func (s *Server) brandingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Powered-By", s.cfg.Watermark())
		next.ServeHTTP(w, r)
	})
}

// corsMiddleware menambahkan header CORS agar bisa dipanggil dari frontend/Postman.
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key, X-Account")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// extractToken membaca API token dari header X-API-Key atau Authorization: Bearer.
func extractToken(r *http.Request) string {
	token := r.Header.Get("X-API-Key")
	if token == "" {
		auth := r.Header.Get("Authorization")
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			token = strings.TrimSpace(auth[7:])
		}
	}
	return token
}

// rateLimitKey memilih kunci rate limit: token API bila ada, selain itu IP klien.
func rateLimitKey(r *http.Request) string {
	if tok := extractToken(r); tok != "" {
		return "token:" + tok
	}
	return "ip:" + clientIP(r)
}

// rateLimitMiddleware membatasi jumlah request per menit per token/IP.
// Nonaktif bila RATE_LIMIT_PER_MIN kosong/0.
func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.limiter == nil || s.limiter.Limit() <= 0 {
			next.ServeHTTP(w, r)
			return
		}
		allowed, remaining, resetAt := s.limiter.Allow(rateLimitKey(r))
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(s.limiter.Limit()))
		if remaining >= 0 {
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		}
		if !resetAt.IsZero() {
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetAt.Unix(), 10))
		}
		if !allowed {
			retryAfter := int(time.Until(resetAt).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			fail(w, http.StatusTooManyRequests, "rate limit tercapai, coba lagi dalam "+strconv.Itoa(retryAfter)+" detik")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// apiKey adalah satu token API terdaftar beserta nama dan perannya.
type apiKey struct {
	Name string
	Role string
	Key  string
}

// roleAllows menentukan hak akses per role.
// admin / sender = semua method; readonly / read / viewer = hanya GET/HEAD/OPTIONS.
func roleAllows(role, method string) bool {
	switch role {
	case "admin", "":
		return true
	case "sender":
		return true
	case "readonly", "read", "viewer":
		return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
	default:
		return false
	}
}

// authMiddleware memeriksa API token (API_TOKEN / API_KEYS) atau sesi cookie dashboard.
// Endpoint publik: /, /health, /docs, /dashboard, /openapi.json, /login (redirect ke /dashboard),
// aset /swagger-ui/*, /dashboard/*, dan endpoint login/logout/session dashboard /api/dashboard/*.
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(s.keys) == 0 && s.cfg.APIToken == "" {
			next.ServeHTTP(w, r)
			return
		}
		p := r.URL.Path
		if p == "/" || p == "/health" || p == "/docs" || p == "/dashboard" || p == "/openapi.json" || p == "/login" || p == "/login/" ||
			strings.HasPrefix(p, "/swagger-ui/") || strings.HasPrefix(p, "/dashboard/") ||
			strings.HasPrefix(p, "/api/dashboard/") || strings.HasPrefix(p, "/api/public") {
			next.ServeHTTP(w, r)
			return
		}

		// Sesi login dashboard (cookie HttpOnly) berlaku sebagai admin.
		if user, ok := s.dashboardSessionUser(r); ok {
			setAuthInfo(r, authInfo{KeyName: "dashboard:" + user, Role: "admin"})
			next.ServeHTTP(w, r)
			return
		}

		token := extractToken(r)
		if token == "" {
			fail(w, http.StatusUnauthorized, "API token tidak valid (kirim header X-API-Key atau Authorization: Bearer <token>)")
			return
		}

		matched := false
		role := "admin"
		name := "API_TOKEN"
		for _, k := range s.keys {
			if subtle.ConstantTimeCompare([]byte(token), []byte(k.Key)) == 1 {
				matched = true
				role = k.Role
				name = k.Name
				break
			}
		}
		if !matched && s.cfg.APIToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.APIToken)) == 1 {
			matched = true
			role = "admin"
			name = "API_TOKEN"
		}
		if !matched {
			fail(w, http.StatusUnauthorized, "API token tidak valid (kirim header X-API-Key atau Authorization: Bearer <token>)")
			return
		}
		info := authInfo{KeyName: name, Role: role}
		setAuthInfo(r, info)
		if !roleAllows(role, r.Method) {
			fail(w, http.StatusForbidden, "token dengan role "+role+" tidak boleh mengakses "+r.Method+" "+p)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// bodyLimitMiddleware membatasi ukuran body request (default 32 MB, atur lewat MAX_BODY_MB).
func (s *Server) bodyLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > s.maxBodyBytes() {
			fail(w, http.StatusRequestEntityTooLarge, "ukuran body melebihi batas "+formatBytes(s.maxBodyBytes()))
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, s.maxBodyBytes())
		}
		next.ServeHTTP(w, r)
	})
}

// statusRecorder menangkap status code untuk logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Write(b []byte) (int, error) {
	n, err := sr.ResponseWriter.Write(b)
	sr.bytes += n
	return n, err
}

// loggingMiddleware mencatat setiap request ke log dan ke audit_logs (bila AUDIT_LOG aktif).
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		// Holder dipasang lebih dulu agar authMiddleware bisa mengisi nama & role token
		// tanpa membuat context baru yang tidak terlihat oleh loggingMiddleware.
		holder := &authInfoHolder{}
		r = r.WithContext(context.WithValue(r.Context(), authCtxKey{}, holder))
		next.ServeHTTP(rec, r)
		dur := time.Since(start)
		logf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, dur.Round(time.Millisecond))
		if s.cfg.AuditLog && s.mgr != nil {
			info := authFromContext(r)
			if info.KeyName == "" {
				info.KeyName = "anonymous"
				info.Role = "public"
			}
			s.mgr.AuditLog(wa.AuditEntry{
				Method:     r.Method,
				Path:       r.URL.Path,
				Query:      r.URL.RawQuery,
				KeyName:    info.KeyName,
				Role:       info.Role,
				Status:     rec.status,
				IP:         clientIP(r),
				DurationMS: dur.Milliseconds(),
				Bytes:      int64(rec.bytes),
				UserAgent:  r.UserAgent(),
			})
		}
	})
}
