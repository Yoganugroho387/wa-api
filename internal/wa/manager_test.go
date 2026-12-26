// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"path/filepath"
	"testing"
)

func TestManagerInitAndClose(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	m, err := NewManager(dbPath, "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()

	st := m.GetStatus()
	if st.LoggedIn {
		t.Fatalf("expected not logged in on fresh db")
	}
	if st.Connected {
		t.Fatalf("expected not connected on fresh db")
	}
	if st.State != "disconnected" {
		t.Fatalf("expected state disconnected, got %q", st.State)
	}
}

func TestParseJID(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"6281234567890", "6281234567890@s.whatsapp.net"},
		{"6281234567890@s.whatsapp.net", "6281234567890@s.whatsapp.net"},
		{"123456789012345678@lid", "123456789012345678@lid"},
	}
	for _, c := range cases {
		jid, err := parseJID(c.in)
		if err != nil {
			t.Fatalf("parseJID(%q) error: %v", c.in, err)
		}
		if jid.String() != c.want {
			t.Fatalf("parseJID(%q) = %q, want %q", c.in, jid.String(), c.want)
		}
	}
	if _, err := parseJID(""); err == nil {
		t.Fatalf("expected error for empty input")
	}
}

func TestRenderQRPNG(t *testing.T) {
	png := renderQRPNG("2@abc,def", 128)
	if len(png) == 0 {
		t.Fatalf("expected non-empty PNG")
	}
	// PNG signature
	if png[0] != 0x89 || png[1] != 'P' || png[2] != 'N' || png[3] != 'G' {
		t.Fatalf("expected PNG signature")
	}
}
