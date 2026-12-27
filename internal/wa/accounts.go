// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ErrAccountNotFound dikembalikan bila akun yang diminta tidak terdaftar.
var ErrAccountNotFound = errors.New("akun tidak ditemukan")

// AccountInfo adalah ringkasan satu akun WhatsApp di MultiManager.
type AccountInfo struct {
	Name      string `json:"name"`
	DBPath    string `json:"db_path"`
	LoggedIn  bool   `json:"logged_in"`
	Connected bool   `json:"connected"`
	State     string `json:"state"`
	JID       string `json:"jid,omitempty"`
	PushName  string `json:"push_name,omitempty"`
	Default   bool   `json:"default,omitempty"`
}

// MultiManager mengelola beberapa sesi WhatsApp (multi-akun) dalam satu server.
// Akun default memakai DB_PATH; akun lain memakai <dir DB_PATH>/<nama>/<file>.
type MultiManager struct {
	mu       sync.RWMutex
	accounts map[string]*Manager
	order    []string
	def      string
	basePath string
}

// NewMultiManager membuat MultiManager dengan akun default dari dbPath.
// Nama akun default adalah "default".
func NewMultiManager(dbPath string) (*MultiManager, *Manager, error) {
	mgr, err := NewManager(dbPath, "")
	if err != nil {
		return nil, nil, err
	}
	return NewMultiManagerFrom(mgr, dbPath), mgr, nil
}

// NewMultiManagerFrom membuat MultiManager memakai Manager yang sudah ada sebagai akun default.
func NewMultiManagerFrom(mgr *Manager, dbPath string) *MultiManager {
	if mgr != nil {
		mgr.SetAccountName("default")
	}
	return &MultiManager{
		accounts: map[string]*Manager{"default": mgr},
		order:    []string{"default"},
		def:      "default",
		basePath: dbPath,
	}
}

// normalizeAccountName memvalidasi nama akun: huruf kecil, angka, '-', '_' (1-32 char).
func normalizeAccountName(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return "", errors.New("nama akun wajib diisi")
	}
	if len(name) > 32 {
		return "", errors.New("nama akun maksimal 32 karakter")
	}
	for _, ch := range name {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			continue
		}
		return "", fmt.Errorf("nama akun hanya boleh huruf, angka, '-' dan '_': %s", name)
	}
	return name, nil
}

// accountDBPath menentukan lokasi database untuk akun.
// Akun default memakai basePath; akun lain memakai folder <dir(basePath)>/accounts/<nama>/<nama file base>.
func (mm *MultiManager) accountDBPath(name string) string {
	if name == "default" {
		return mm.basePath
	}
	dir := filepath.Dir(mm.basePath)
	base := filepath.Base(mm.basePath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if stem == "" {
		stem = "wa"
	}
	return filepath.Join(dir, "accounts", name, stem+ext)
}

// Get mengembalikan Manager untuk akun tertentu. Nama kosong = akun default.
func (mm *MultiManager) Get(name string) (*Manager, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		name = mm.def
	}
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	m, ok := mm.accounts[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrAccountNotFound, name)
	}
	return m, nil
}

// Default mengembalikan Manager akun default.
func (mm *MultiManager) Default() *Manager {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	return mm.accounts[mm.def]
}

// Names mengembalikan daftar nama akun (default selalu pertama).
func (mm *MultiManager) Names() []string {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	out := append([]string(nil), mm.order...)
	return out
}

// Create mendaftarkan akun baru (sesi belum login; login lalu dengan QR/pairing).
// Bila akun sudah ada, mengembalikan Manager yang ada.
func (mm *MultiManager) Create(name string) (*Manager, bool, error) {
	name, err := normalizeAccountName(name)
	if err != nil {
		return nil, false, err
	}
	mm.mu.RLock()
	if m, ok := mm.accounts[name]; ok {
		mm.mu.RUnlock()
		return m, false, nil
	}
	mm.mu.RUnlock()

	dbPath := mm.accountDBPath(name)
	mgr, err := NewManager(dbPath, "")
	if err != nil {
		return nil, false, err
	}
	mgr.SetAccountName(name)

	mm.mu.Lock()
	defer mm.mu.Unlock()
	// Bisa saja sudah dibuat goroutine lain saat kita membuka DB.
	if existing, ok := mm.accounts[name]; ok {
		mgr.Close()
		return existing, false, nil
	}
	mm.accounts[name] = mgr
	mm.order = append(mm.order, name)
	if len(mm.order) > 2 {
		sort.Strings(mm.order[1:])
	}
	return mgr, true, nil
}

// Delete menghapus akun non-default dari registry dan menutup database-nya.
// File database di disk tidak dihapus.
func (mm *MultiManager) Delete(name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return errors.New("nama akun wajib diisi")
	}
	if name == mm.def {
		return errors.New("akun default tidak bisa dihapus")
	}
	mm.mu.Lock()
	m, ok := mm.accounts[name]
	if !ok {
		mm.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrAccountNotFound, name)
	}
	delete(mm.accounts, name)
	for i, n := range mm.order {
		if n == name {
			mm.order = append(mm.order[:i], mm.order[i+1:]...)
			break
		}
	}
	mm.mu.Unlock()
	if m != nil {
		m.Close()
	}
	return nil
}

// List mengembalikan info semua akun (terurut nama, default pertama).
func (mm *MultiManager) List() []AccountInfo {
	mm.mu.RLock()
	names := append([]string(nil), mm.order...)
	mgrMap := make(map[string]*Manager, len(mm.accounts))
	for k, v := range mm.accounts {
		mgrMap[k] = v
	}
	mm.mu.RUnlock()

	out := make([]AccountInfo, 0, len(names))
	for _, name := range names {
		m, ok := mgrMap[name]
		if !ok || m == nil {
			continue
		}
		st := m.GetStatus()
		out = append(out, AccountInfo{
			Name:      name,
			DBPath:    mm.accountDBPath(name),
			LoggedIn:  st.LoggedIn,
			Connected: st.Connected,
			State:     st.State,
			JID:       st.JID,
			PushName:  st.PushName,
			Default:   name == mm.def,
		})
	}
	return out
}

// Close menutup semua akun.
func (mm *MultiManager) Close() {
	mm.mu.Lock()
	mgrs := make([]*Manager, 0, len(mm.accounts))
	for _, m := range mm.accounts {
		mgrs = append(mgrs, m)
	}
	mm.mu.Unlock()
	for _, m := range mgrs {
		if m != nil {
			m.Close()
		}
	}
}

// DiscoverAccounts memindai folder accounts di samping database default dan
// mendaftarkan akun yang sudah pernah login (memiliki database).
func (mm *MultiManager) DiscoverAccounts() {
	dir := filepath.Join(filepath.Dir(mm.basePath), "accounts")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name, err := normalizeAccountName(e.Name())
		if err != nil || name == "default" {
			continue
		}
		if _, _, err := mm.Create(name); err != nil {
			continue
		}
	}
}
