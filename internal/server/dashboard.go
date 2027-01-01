// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// dashboardAssets menyimpan aset dashboard web (HTML, CSS, JS) yang di-embed
// ke dalam binary sehingga tidak butuh build frontend atau CDN.
//
//go:embed dashboard/index.html dashboard/app.css dashboard/app.js
var dashboardAssets embed.FS

// handleDashboard menyajikan halaman dashboard web di /dashboard.
// Halaman bersifat publik (seperti /docs), tetapi login dashboard memakai
// username & password dari environment dan sesi cookie HttpOnly; pengguna
// tidak pernah memasukkan atau menyimpan token API di browser.
func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	data, err := dashboardAssets.ReadFile("dashboard/index.html")
	if err != nil {
		fail(w, http.StatusInternalServerError, "gagal membaca halaman dashboard")
		return
	}
	html := strings.NewReplacer(
		"{{APP_NAME}}", s.cfg.AppName,
		"{{APP_AUTHOR}}", s.cfg.AppAuthor,
		"{{WATERMARK}}", s.cfg.Watermark(),
		"{{REPO_URL}}", s.cfg.RepoURL,
	).Replace(string(data))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(html))
}

// handleDashboardAsset menyajikan aset statis dashboard (app.css / app.js).
func (s *Server) handleDashboardAsset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	contentTypes := map[string]string{
		"app.css": "text/css; charset=utf-8",
		"app.js":  "application/javascript; charset=utf-8",
	}
	ct, allowed := contentTypes[name]
	if !allowed {
		fail(w, http.StatusNotFound, "aset dashboard tidak ditemukan")
		return
	}
	data, err := fs.ReadFile(dashboardAssets, "dashboard/"+name)
	if err != nil {
		fail(w, http.StatusInternalServerError, "gagal membaca aset dashboard")
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
