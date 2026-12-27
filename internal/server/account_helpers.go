// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"net/http"
	"strings"

	"wa-api/internal/wa"
)

// accountFromRequest membaca nama akun dari header X-Account atau query ?account=.
// Kosong berarti akun default.
func accountFromRequest(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("X-Account")); v != "" {
		return v
	}
	if v := strings.TrimSpace(r.URL.Query().Get("account")); v != "" {
		return v
	}
	return "default"
}

// managerForRequest mengembalikan Manager untuk akun yang diminta.
// Bila akun tidak ditemukan, menulis response 404 dan mengembalikan nil.
func (s *Server) managerForRequest(w http.ResponseWriter, r *http.Request) *wa.Manager {
	name := accountFromRequest(r)
	// Akun default selalu dilayani langsung (lebih cepat & aman bila multi nil).
	if strings.EqualFold(name, "default") {
		if s.mgr != nil {
			return s.mgr
		}
	}
	if s.multi != nil {
		m, err := s.multi.Get(name)
		if err == nil && m != nil {
			return m
		}
		fail(w, http.StatusNotFound, "akun tidak ditemukan: "+name)
		return nil
	}
	if s.mgr != nil && strings.EqualFold(name, "default") {
		return s.mgr
	}
	fail(w, http.StatusNotFound, "akun tidak ditemukan: "+name)
	return nil
}
