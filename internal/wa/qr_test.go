// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import "testing"

func TestNormalizePhoneNumber(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"081234567890", "6281234567890"},
		{"0812-3456-7890", "6281234567890"},
		{"+62 812 3456 7890", "6281234567890"},
		{"6281234567890", "6281234567890"},
		{"8123456789", "628123456789"},
		{"006281234567890", "6281234567890"},
	}
	for _, c := range cases {
		got, err := NormalizePhoneNumber(c.in)
		if err != nil {
			t.Fatalf("NormalizePhoneNumber(%q) error: %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("NormalizePhoneNumber(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	bad := []string{"", "abc", "0812", "12345", "0812345678901234567"}
	for _, in := range bad {
		if got, err := NormalizePhoneNumber(in); err == nil {
			t.Fatalf("NormalizePhoneNumber(%q) expected error, got %q", in, got)
		}
	}
}

func TestSetStateClearsLastError(t *testing.T) {
	m := newTestManager(t)
	m.setState("error", "nomor salah")
	if st := m.GetStatus(); st.LastError != "nomor salah" {
		t.Fatalf("expected last error recorded, got %q", st.LastError)
	}
	m.setState("connected", "")
	if st := m.GetStatus(); st.LastError != "" {
		t.Fatalf("expected last error cleared after connect, got %q", st.LastError)
	}
}

func TestCurrentQRReportsEvent(t *testing.T) {
	m := newTestManager(t)
	if res := m.CurrentQR(); res.Event != "none" {
		t.Fatalf("fresh QR event = %q, want none", res.Event)
	}

	m.mu.Lock()
	m.qrEvent = "timeout"
	m.qrMessage = "QR kedaluwarsa"
	m.mu.Unlock()
	res := m.CurrentQR()
	if res.Event != "timeout" || res.Error != "QR kedaluwarsa" {
		t.Fatalf("timeout QR = %+v", res)
	}

	// Event code dengan QR tersimpan tidak boleh mengembalikan gambar lama
	// setelah QR dihapus (mis. timeout).
	m.mu.Lock()
	m.qrCode = "2@abc"
	m.qrPNG = renderQRPNG("2@abc", 64)
	m.qrEvent = "code"
	m.mu.Unlock()
	if res := m.CurrentQR(); res.Event != "code" || res.Code != "2@abc" || res.QRImage == "" {
		t.Fatalf("code QR = %+v", res)
	}
	m.mu.Lock()
	m.qrCode = ""
	m.qrPNG = nil
	m.qrEvent = "timeout"
	m.qrMessage = "QR kedaluwarsa"
	m.mu.Unlock()
	if res := m.CurrentQR(); res.Code != "" || res.QRImage != "" || res.Event != "timeout" {
		t.Fatalf("stale QR should be cleared, got %+v", res)
	}
}
