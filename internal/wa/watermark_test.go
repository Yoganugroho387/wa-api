// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import "testing"

func TestApplyWatermark(t *testing.T) {
	m := &Manager{}

	// watermark nonaktif secara default
	if got := m.applyWatermark("Halo"); got != "Halo" {
		t.Fatalf("tanpa watermark = %q, want %q", got, "Halo")
	}

	m.SetWatermark("Dikirim via WA API by Yoganugroho387")
	if got, want := m.applyWatermark("Halo"), "Halo\n\nDikirim via WA API by Yoganugroho387"; got != want {
		t.Fatalf("dengan watermark = %q, want %q", got, want)
	}
	if got, want := m.applyWatermark("Halo\n"), "Halo\n\nDikirim via WA API by Yoganugroho387"; got != want {
		t.Fatalf("trailing newline = %q, want %q", got, want)
	}
	if got, want := m.applyWatermark(""), "Dikirim via WA API by Yoganugroho387"; got != want {
		t.Fatalf("teks kosong = %q, want %q", got, want)
	}

	m.SetWatermark("")
	if got := m.applyWatermark("Halo"); got != "Halo" {
		t.Fatalf("setelah dimatikan = %q, want %q", got, "Halo")
	}
}
