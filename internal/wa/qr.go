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

var (
	qrMu     sync.Mutex
	activeQR *QRSession
)

// QRLogin memulai proses login via QR. Mengembalikan channel QR.
// QR pertama bisa diambil lewat GetQR() setelah event masuk.
func (m *Manager) QRLogin() (<-chan whatsmeow.QRChannelItem, error) {
	if m.client.Store.ID != nil {
		return nil, ErrAlreadyLoggedIn
	}

	qrMu.Lock()
	defer qrMu.Unlock()

	if activeQR != nil {
		activeQR.cancel()
		m.client.Disconnect()
		time.Sleep(100 * time.Millisecond)
		activeQR = nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	ch, err := m.client.GetQRChannel(ctx)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("gagal membuat QR channel: %w", err)
	}
	// Koneksi ke WhatsApp harus dimulai setelah channel dibuat,
	// kalau tidak, whatsmeow tidak pernah mengirim event QR.
	if err := m.client.Connect(); err != nil {
		cancel()
		return nil, fmt.Errorf("gagal connect: %w", err)
	}
	sess := &QRSession{cancel: cancel, ch: ch}
	activeQR = sess

	m.setState("qr", "")
	go m.consumeQR(ctx, sess)
	return ch, nil
}

// consumeQR membaca channel QR dari whatsmeow, menyimpan QR terbaru + PNG, lalu mengklaim state.
func (m *Manager) consumeQR(ctx context.Context, sess *QRSession) {
	defer func() {
		qrMu.Lock()
		if activeQR == sess {
			activeQR = nil
		}
		qrMu.Unlock()
	}()

	for item := range sess.ch {
		switch item.Event {
		case whatsmeow.QRChannelEventCode:
			m.mu.Lock()
			m.qrCode = item.Code
			m.qrPNG = renderQRPNG(item.Code, 256)
			m.state = "qr"
			m.lastEvent = time.Now()
			m.mu.Unlock()
			m.recordEvent("qr", "QR baru dibuat")
		case whatsmeow.QRChannelEventError:
			msg := "error"
			if item.Error != nil {
				msg = item.Error.Error()
			}
			m.setState("error", msg)
			m.recordEvent("qr_error", msg)
		default:
			// success / timeout / err-*
			m.mu.Lock()
			m.qrCode = ""
			m.qrPNG = nil
			m.mu.Unlock()
			if item.Event == whatsmeow.QRChannelSuccess.Event {
				m.setState("connected", "")
				m.recordEvent("pair_success", "Perangkat berhasil ditautkan")
			} else {
				m.setState("disconnected", "QR selesai: "+item.Event)
				m.recordEvent("qr_"+item.Event, "Sesi QR selesai: "+item.Event)
			}
		}
	}
}

// CurrentQR mengembalikan QR terakhir yang tersedia.
func (m *Manager) CurrentQR() QRResult {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.qrCode == "" {
		return QRResult{Event: "none", Error: "QR belum tersedia, panggil POST /api/login/qr terlebih dahulu"}
	}
	res := QRResult{
		Event: "code",
		Code:  m.qrCode,
	}
	if len(m.qrPNG) > 0 {
		res.QRImage = "data:image/png;base64," + base64.StdEncoding.EncodeToString(m.qrPNG)
	}
	return res
}

// QRPNG mengembalikan gambar PNG QR terakhir.
func (m *Manager) QRPNG() []byte {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]byte, len(m.qrPNG))
	copy(out, m.qrPNG)
	return out
}

// PairPhone meminta kode pairing 8 digit untuk menautkan lewat nomor telepon.
func (m *Manager) PairPhone(ctx context.Context, phone string) (string, error) {
	if m.client.Store.ID != nil {
		return "", ErrAlreadyLoggedIn
	}
	if phone == "" {
		return "", errors.New("nomor telepon wajib diisi")
	}

	qrMu.Lock()
	if activeQR != nil {
		activeQR.cancel()
		m.client.Disconnect()
		time.Sleep(100 * time.Millisecond)
		activeQR = nil
	}
	qrMu.Unlock()

	m.setState("pair", "")
	if err := m.client.Connect(); err != nil {
		m.setState("error", err.Error())
		return "", fmt.Errorf("gagal connect: %w", err)
	}

	// Tunggu event QR pertama agar koneksi pre-login siap.
	ready := make(chan struct{})
	id := m.client.AddEventHandler(func(evt any) {
		if _, ok := evt.(*events.QR); ok {
			select {
			case <-ready:
			default:
				close(ready)
			}
		}
	})
	defer m.client.RemoveEventHandler(id)

	select {
	case <-ready:
	case <-time.After(15 * time.Second):
		m.setState("error", "timeout menunggu koneksi")
		return "", errors.New("timeout menunggu koneksi WhatsApp")
	case <-ctx.Done():
		return "", ctx.Err()
	}

	code, err := m.client.PairPhone(ctx, phone, true, whatsmeow.PairClientChrome, "Chrome (Windows)")
	if err != nil {
		m.setState("error", err.Error())
		return "", fmt.Errorf("gagal membuat kode pairing: %w", err)
	}

	m.mu.Lock()
	m.pairCode = code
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
	m.connected = false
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
