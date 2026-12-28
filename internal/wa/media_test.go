// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestNormalizeMediaType(t *testing.T) {
	cases := map[string]string{
		"image":    "image",
		"Gambar":   "image",
		"video":    "video",
		"audio":    "audio",
		"document": "document",
		"dokumen":  "document",
	}
	for in, want := range cases {
		got, err := normalizeMediaType(in)
		if err != nil {
			t.Fatalf("normalizeMediaType(%q) error: %v", in, err)
		}
		if got != want {
			t.Fatalf("normalizeMediaType(%q) = %q, want %q", in, got, want)
		}
	}
	if _, err := normalizeMediaType(""); err == nil {
		t.Fatalf("empty type should error")
	}
	if _, err := normalizeMediaType("sticker"); err == nil {
		t.Fatalf("sticker harus lewat SendSticker, bukan SendMedia")
	}
	for in, want := range map[string]string{"stiker": "sticker", "STICKER": "sticker"} {
		if got := normalizeInboxMediaType(in); got != want {
			t.Fatalf("normalizeInboxMediaType(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDecodeBase64Media(t *testing.T) {
	raw := base64.StdEncoding.EncodeToString([]byte("halo"))
	data, mime, err := decodeBase64Media(raw)
	if err != nil || string(data) != "halo" || mime != "" {
		t.Fatalf("raw base64: data=%q mime=%q err=%v", data, mime, err)
	}

	data, mime, err = decodeBase64Media("data:image/png;base64," + raw)
	if err != nil || string(data) != "halo" || mime != "image/png" {
		t.Fatalf("data URL: data=%q mime=%q err=%v", data, mime, err)
	}

	if _, _, err := decodeBase64Media("data:image/png,abc"); err == nil {
		t.Fatalf("data URL without base64 marker should error")
	}
	if _, _, err := decodeBase64Media("!!!bukan base64!!!"); err == nil {
		t.Fatalf("invalid base64 should error")
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestLoadMediaFromBase64PNG(t *testing.T) {
	data := pngBytes(t, 7, 5)
	b64 := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	p, err := loadMedia(t.Context(), "", b64, "", "", true)
	if err != nil {
		t.Fatalf("loadMedia error: %v", err)
	}
	if p.mime != "image/png" {
		t.Fatalf("mime = %q, want image/png", p.mime)
	}
	if p.width != 7 || p.height != 5 {
		t.Fatalf("dimensi = %dx%d, want 7x5", p.width, p.height)
	}
	if len(p.data) != len(data) {
		t.Fatalf("data len = %d, want %d", len(p.data), len(data))
	}
	if p.filename == "" {
		t.Fatalf("filename should have default")
	}
}

func TestLoadMediaValidation(t *testing.T) {
	if _, err := loadMedia(t.Context(), "", "", "", "", false); err == nil {
		t.Fatalf("empty url and base64 should error")
	}
	if _, err := loadMedia(t.Context(), "http://example.com/a.jpg", "aGVsbG8=", "", "", false); err == nil {
		t.Fatalf("both url and base64 should error")
	}
	if _, err := loadMedia(t.Context(), "", "aGVsbG8=", "", "", true); err == nil {
		t.Fatalf("non-image data with needImageDim should error")
	}
}

func TestDefaultMediaFilename(t *testing.T) {
	if got := defaultMediaFilename("laporan.pdf", "", "application/pdf"); got != "laporan.pdf" {
		t.Fatalf("explicit filename = %q", got)
	}
	if got := defaultMediaFilename("", "https://example.com/img/foto%20akhir.jpg?x=1", "image/jpeg"); got != "foto akhir.jpg" {
		t.Fatalf("from URL = %q", got)
	}
	if got := defaultMediaFilename("", "", "video/mp4"); got != "file.mp4" {
		t.Fatalf("from mime = %q", got)
	}
	if got := defaultMediaFilename("", "", "application/x-unknown"); got != "file" {
		t.Fatalf("fallback = %q", got)
	}
}

func TestReplyContextInfo(t *testing.T) {
	var nilReply *ReplyInfo
	if nilReply.contextInfo() != nil {
		t.Fatalf("nil reply should give nil context")
	}
	if (&ReplyInfo{}).contextInfo() != nil {
		t.Fatalf("empty reply should give nil context")
	}
	ci := (&ReplyInfo{MessageID: "ABC123", Participant: "628111@s.whatsapp.net", Text: "halo"}).contextInfo()
	if ci == nil {
		t.Fatalf("reply should give context")
	}
	if ci.GetStanzaID() != "ABC123" || ci.GetParticipant() != "628111@s.whatsapp.net" {
		t.Fatalf("unexpected context: %+v", ci)
	}
	if ci.GetQuotedMessage().GetConversation() != "halo" {
		t.Fatalf("unexpected quoted message: %+v", ci.GetQuotedMessage())
	}
}
