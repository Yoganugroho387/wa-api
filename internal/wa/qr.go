// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// ErrAlreadyLoggedIn berarti sesi sudah tertaut; QR tidak diperlukan.
var ErrAlreadyLoggedIn = errors.New("sudah login")

// QRSession menampung channel QR aktif.
type QRSession struct {
	cancel context.CancelFunc
	ch     <-chan whatsmeow.QRChannelItem
}

// detachQR melepaskan sesi QR aktif dari Manager. Pemanggil wajib memegang qrMu.
func (m *Manager) detachQR() *QRSession {
	sess := m.activeQR
	m.activeQR = nil
	return sess
}

// NormalizePhoneNumber membersihkan input nomor WhatsApp dan mengubah format
// lokal Indonesia (08xx / 8xx) menjadi format internasional 628xx.
func NormalizePhoneNumber(input string) (string, error) {
	var b strings.Builder
	for _, r := range input {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	phone := b.String()
	if phone == "" {
		return "", errors.New("nomor WhatsApp wajib diisi")
	}
	if strings.HasPrefix(phone, "00") {
		phone = strings.TrimLeft(phone, "0")
	} else if strings.HasPrefix(phone, "0") {
		phone = "62" + strings.TrimLeft(phone, "0")
	} else if strings.HasPrefix(phone, "8") {
		phone = "62" + phone
	}
	if len(phone) < 8 || len(phone) > 15 {
		return "", errors.New("nomor WhatsApp tidak valid. Contoh yang benar: 081234567890 atau 6281234567890")
	}
	return phone, nil
}

// QRLogin memulai proses login via QR. Mengembalikan channel QR.
// QR pertama bisa diambil lewat GetQR() setelah event masuk.
func (m *Manager) QRLogin() (<-chan whatsmeow.QRChannelItem, error) {
	if m.client.Store.ID != nil {
		return nil, ErrAlreadyLoggedIn
	}

	m.qrMu.Lock()
	defer m.qrMu.Unlock()

	// Bersihkan sesi lama: websocket pra-login yang masih tersambung membuat
	// GetQRChannel mengembalikan "already connected", jadi harus diputus dulu.
	if old := m.detachQR(); old != nil {
		old.cancel()
	}
	if m.client.IsConnected() {
		m.client.Disconnect()
		time.Sleep(150 * time.Millisecond)
	}

	m.mu.Lock()
	m.qrCode = ""
	m.qrPNG = nil
	m.pairCode = ""
	m.qrEvent = "waiting"
	m.qrMessage = "Menyiapkan QR…"
	m.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	ch, err := m.client.GetQRChannel(ctx)
	if err != nil {
		cancel()
		m.mu.Lock()
		m.qrEvent = "error"
		m.qrMessage = err.Error()
		m.mu.Unlock()
		return nil, fmt.Errorf("gagal membuat QR channel: %w", err)
	}
	// Koneksi ke WhatsApp harus dimulai setelah channel dibuat,
	// kalau tidak, whatsmeow tidak pernah mengirim event QR.
	if err := m.client.Connect(); err != nil {
		cancel()
		m.mu.Lock()
		m.qrEvent = "error"
		m.qrMessage = err.Error()
		m.mu.Unlock()
		return nil, fmt.Errorf("gagal connect: %w", err)
	}
	sess := &QRSession{cancel: cancel, ch: ch}
	m.activeQR = sess

	m.setState("qr", "")
	go m.consumeQR(ctx, sess)
	return ch, nil
}

// consumeQR membaca channel QR dari whatsmeow, menyimpan QR terbaru + PNG, lalu mengklaim state.
func (m *Manager) consumeQR(ctx context.Context, sess *QRSession) {
	defer func() {
		m.qrMu.Lock()
		current := m.activeQR == sess
		if current {
			m.activeQR = nil
		}
		m.qrMu.Unlock()
		if !current {
			// Sesi sudah digantikan alur lain; jangan sentuh state global.
			return
		}
		m.mu.Lock()
		if m.qrEvent == "waiting" || m.qrEvent == "code" {
			m.qrCode = ""
			m.qrPNG = nil
			m.qrEvent = "timeout"
			m.qrMessage = "QR kedaluwarsa. Minta QR baru untuk mencoba lagi."
		}
		m.mu.Unlock()
	}()

	for item := range sess.ch {
		// Periksa dan terapkan event di bawah qrMu agar event QR yang sudah
		// terantre tidak menghidupkan lagi state setelah sesi dibatalkan/diganti.
		m.qrMu.Lock()
		if m.activeQR != sess {
			m.qrMu.Unlock()
			return
		}
		switch item.Event {
		case whatsmeow.QRChannelEventCode:
			m.mu.Lock()
			m.qrCode = item.Code
			m.qrPNG = renderQRPNG(item.Code, 512)
			m.qrEvent = "code"
			m.qrMessage = ""
			m.state = "qr"
			m.lastError = ""
			m.lastEvent = time.Now()
			m.mu.Unlock()
			m.recordEvent("qr", "QR baru dibuat")
		case whatsmeow.QRChannelEventError:
			msg := "Gagal membuat QR"
			if item.Error != nil {
				msg = item.Error.Error()
			}
			m.mu.Lock()
			m.qrCode = ""
			m.qrPNG = nil
			m.qrEvent = "error"
			m.qrMessage = msg
			m.mu.Unlock()
			m.setState("error", msg)
			m.recordEvent("qr_error", msg)
		default:
			// success / timeout / err-*
			m.mu.Lock()
			m.qrCode = ""
			m.qrPNG = nil
			m.mu.Unlock()
			if item.Event == whatsmeow.QRChannelSuccess.Event {
				m.mu.Lock()
				m.qrEvent = "success"
				m.qrMessage = "Perangkat berhasil ditautkan"
				m.pairCode = ""
				m.mu.Unlock()
				m.setState("connected", "")
				m.recordEvent("pair_success", "Perangkat berhasil ditautkan")
			} else {
				msg := "QR kedaluwarsa. Minta QR baru untuk mencoba lagi."
				if item.Event != whatsmeow.QRChannelTimeout.Event {
					msg = "Sesi QR selesai: " + item.Event
				}
				m.mu.Lock()
				m.qrEvent = "timeout"
				m.qrMessage = msg
				m.mu.Unlock()
				m.setState("disconnected", msg)
				m.recordEvent("qr_"+item.Event, "Sesi QR selesai: "+item.Event)
			}
		}
		m.qrMu.Unlock()
	}
}

// CurrentQR mengembalikan QR terakhir yang tersedia beserta status alur QR.
func (m *Manager) CurrentQR() QRResult {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.qrCode != "" {
		res := QRResult{
			Event: "code",
			Code:  m.qrCode,
		}
		if len(m.qrPNG) > 0 {
			res.QRImage = "data:image/png;base64," + base64.StdEncoding.EncodeToString(m.qrPNG)
		}
		return res
	}
	ev := m.qrEvent
	if ev == "" || ev == "code" {
		ev = "none"
	}
	msg := m.qrMessage
	if msg == "" && ev == "none" {
		msg = "QR belum tersedia, minta QR terlebih dahulu"
	}
	return QRResult{Event: ev, Error: msg}
}

// QRPNG mengembalikan gambar PNG QR terakhir.
func (m *Manager) QRPNG() []byte {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]byte, len(m.qrPNG))
	copy(out, m.qrPNG)
	return out
}

// friendlyPairError mengubah error pairing dari WhatsApp menjadi pesan yang jelas.
func friendlyPairError(err error) string {
	switch {
	case errors.Is(err, whatsmeow.ErrPhoneNumberIsNotInternational):
		return "Nomor WhatsApp harus memakai kode negara. Contoh: 6281234567890 atau 081234567890."
	case errors.Is(err, whatsmeow.ErrPhoneNumberTooShort):
		return "Nomor WhatsApp terlalu pendek. Periksa kembali nomor yang dimasukkan."
	default:
		return "Gagal membuat kode pairing: " + err.Error()
	}
}

// PairPhone meminta kode pairing 8 digit untuk menautkan lewat nomor telepon.
// Nomor boleh ditulis format lokal (08xx) maupun internasional (628xx).
func (m *Manager) PairPhone(ctx context.Context, phone string) (string, error) {
	if m.client.Store.ID != nil {
		return "", ErrAlreadyLoggedIn
	}
	normalized, err := NormalizePhoneNumber(phone)
	if err != nil {
		return "", err
	}
	phone = normalized

	m.qrMu.Lock()
	if old := m.detachQR(); old != nil {
		old.cancel()
	}
	if m.client.IsConnected() {
		m.client.Disconnect()
		time.Sleep(150 * time.Millisecond)
	}
	m.qrMu.Unlock()

	m.mu.Lock()
	m.qrCode = ""
	m.qrPNG = nil
	m.pairCode = ""
	m.qrEvent = "stopped"
	m.qrMessage = "Mode kode pairing aktif"
	m.mu.Unlock()

	// Daftarkan handler sebelum Connect agar event QR pertama tidak terlewat.
	ready := make(chan struct{})
	var once sync.Once
	id := m.client.AddEventHandler(func(evt any) {
		if _, ok := evt.(*events.QR); ok {
			once.Do(func() { close(ready) })
		}
	})
	defer m.client.RemoveEventHandler(id)

	m.setState("pair", "")
	if err := m.client.Connect(); err != nil {
		m.setState("error", err.Error())
		return "", fmt.Errorf("gagal connect: %w", err)
	}

	// Tunggu event QR pertama agar koneksi pre-login siap.
	select {
	case <-ready:
	case <-time.After(15 * time.Second):
		m.setState("error", "timeout menunggu koneksi WhatsApp")
		return "", errors.New("timeout menunggu koneksi WhatsApp")
	case <-ctx.Done():
		return "", ctx.Err()
	}

	code, err := m.client.PairPhone(ctx, phone, true, whatsmeow.PairClientChrome, "Chrome (Windows)")
	if err != nil {
		msg := friendlyPairError(err)
		m.setState("error", msg)
		return "", errors.New(msg)
	}

	m.mu.Lock()
	m.pairCode = code
	m.lastError = ""
	m.lastEvent = time.Now()
	m.mu.Unlock()
	m.recordEvent("pair_code", "Kode pairing dibuat: "+code)
	return code, nil
}

// Logout menghapus sesi tertaut dari WhatsApp dan database lokal.
func (m *Manager) Logout(ctx context.Context) error {
	if m.client.Store.ID == nil {
		return ErrNotLoggedIn
	}
	err := m.client.Logout(ctx)
	if err != nil {
		return fmt.Errorf("gagal logout: %w", err)
	}
	m.mu.Lock()
	m.connected = false
	m.mu.Unlock()
	m.setState("disconnected", "")
	m.recordEvent("logout", "Berhasil logout")
	return nil
}

func renderQRPNG(content string, size int) []byte {
	q, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return nil
	}
	buf := &bytesBuffer{}
	if err := q.Write(size, buf); err != nil {
		return nil
	}
	return buf.Bytes()
}

// bytesBuffer adalah buffer minimal agar tidak perlu import bytes di file ini.
type bytesBuffer struct {
	data []byte
}

func (b *bytesBuffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

func (b *bytesBuffer) Bytes() []byte { return b.data }

var _ io.Writer = (*bytesBuffer)(nil)

// parseJID membuat JID dari nomor telepon atau JID lengkap.
// "6281234567890" -> "6281234567890@s.whatsapp.net"
func parseJID(input string) (types.JID, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return types.EmptyJID, errors.New("tujuan (to) wajib diisi")
	}
	if !strings.Contains(input, "@") {
		input += "@" + types.DefaultUserServer
	}
	jid, err := types.ParseJID(input)
	if err != nil {
		return types.EmptyJID, fmt.Errorf("JID tidak valid: %w", err)
	}
	return jid, nil
}
