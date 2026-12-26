// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import "testing"

func TestEventBufferKeepsNewest(t *testing.T) {
	b := NewEventBuffer(3)
	for _, s := range []string{"a", "b", "c", "d", "e"} {
		b.Add("message", s)
	}
	got := b.List()
	if len(got) != 3 {
		t.Fatalf("expected 3 events, got %d", len(got))
	}
	want := []string{"c", "d", "e"}
	for i, w := range want {
		if got[i].Text != w {
			t.Fatalf("index %d: expected %q, got %q", i, w, got[i].Text)
		}
	}
}

func TestEventBufferDefaultCapacity(t *testing.T) {
	b := NewEventBuffer(0)
	if b.max != 100 {
		t.Fatalf("expected default max 100, got %d", b.max)
	}
	if len(b.List()) != 0 {
		t.Fatalf("expected empty buffer")
	}
}
