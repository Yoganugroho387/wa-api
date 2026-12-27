// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseGroupJID(t *testing.T) {
	jid, err := parseGroupJID("120363012345678901@g.us")
	if err != nil || jid.String() != "120363012345678901@g.us" {
		t.Fatalf("parseGroupJID grup valid: jid=%v err=%v", jid, err)
	}
	if _, err := parseGroupJID("6281234567890"); err == nil {
		t.Fatalf("JID user bukan grup harus error")
	}
	if _, err := parseGroupJID(""); err == nil {
		t.Fatalf("JID kosong harus error")
	}
}

func TestParseParticipants(t *testing.T) {
	ids, err := parseParticipants([]string{"6281234567890", "", " 6289876543210@s.whatsapp.net "})
	if err != nil {
		t.Fatalf("parseParticipants error: %v", err)
	}
	if len(ids) != 2 || ids[0].String() != "6281234567890@s.whatsapp.net" || ids[1].String() != "6289876543210@s.whatsapp.net" {
		t.Fatalf("hasil = %v", ids)
	}
	if _, err := parseParticipants([]string{"", "  "}); err == nil {
		t.Fatalf("daftar kosong harus error")
	}
}

func TestBuildVcard(t *testing.T) {
	v := buildVcard("Budi; Santoso", "+6281234567890")
	for _, want := range []string{"BEGIN:VCARD", "VERSION:3.0", "FN:Budi  Santoso", "waid=6281234567890", "+6281234567890", "END:VCARD"} {
		if !strings.Contains(v, want) {
			t.Fatalf("vcard tidak memuat %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "Budi;") {
		t.Fatalf("karakter ; harus di-escape dari nama")
	}
	if got := escapeVcard("a:b\r\nc"); strings.ContainsAny(got, "\r\n:") {
		t.Fatalf("escapeVcard = %q", got)
	}
}

func TestReceiptRank(t *testing.T) {
	if !(receiptRank["delivered"] < receiptRank["read"] && receiptRank["read"] <= receiptRank["played"]) {
		t.Fatalf("urutan receipt salah: %v", receiptRank)
	}
	if receiptRank[""] != 0 {
		t.Fatalf("receipt kosong harus rank 0")
	}
}

func TestMessageStoreLifecycle(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "test.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()

	// recordSent
	m.recordSent("628111", "628111@s.whatsapp.net", "text", "Halo", "REPLY1", "batch-a", "MSG1", time.Now())
	m.recordSent("628222", "628222@s.whatsapp.net", "text", "Hai", "", "batch-a", "MSG2", time.Now())
	m.recordFailed("628333", "", "text", "Gagal", "", "batch-b", "tujuan tidak valid")

	items, total := m.ListMessages(10, 0, "", "", "")
	if total != 3 || len(items) != 3 {
		t.Fatalf("ListMessages: total=%d len=%d", total, len(items))
	}
	// urut terbaru dulu
	if items[0].Status != "failed" || items[0].Error != "tujuan tidak valid" {
		t.Fatalf("item terbaru = %+v", items[0])
	}
	if items[2].ID != "MSG1" || items[2].ReplyTo != "REPLY1" || items[2].Content != "Halo" {
		t.Fatalf("item tertua = %+v", items[2])
	}

	// filter status
	failed, total := m.ListMessages(10, 0, "failed", "", "")
	if total != 1 || len(failed) != 1 || failed[0].To != "628333" {
		t.Fatalf("filter status: total=%d items=%+v", total, failed)
	}
	// filter batch
	batch, total := m.ListMessages(10, 0, "", "batch-a", "")
	if total != 2 || len(batch) != 2 {
		t.Fatalf("filter batch: total=%d items=%+v", total, batch)
	}
	// filter to (JID)
	byJID, total := m.ListMessages(10, 0, "", "", "628222@s.whatsapp.net")
	if total != 1 || len(byJID) != 1 || byJID[0].ID != "MSG2" {
		t.Fatalf("filter to: total=%d items=%+v", total, byJID)
	}

	// GetMessage by ID dan seq
	got, found := m.GetMessage("MSG1")
	if !found || got.Seq != items[2].Seq || got.Content != "Halo" {
		t.Fatalf("GetMessage(MSG1) = %+v found=%v", got, found)
	}
	if _, found := m.GetMessage("TIDAK-ADA"); found {
		t.Fatalf("GetMessage id tidak ada seharusnya false")
	}

	// updateReceiptStatus naik bertahap, tidak turun
	m.updateReceiptStatus([]string{"MSG1"}, "read")
	if got, _ := m.GetMessage("MSG1"); got.Receipt != "read" || got.ReceiptAt == "" {
		t.Fatalf("receipt setelah read = %+v", got)
	}
	m.updateReceiptStatus([]string{"MSG1"}, "delivered")
	if got, _ := m.GetMessage("MSG1"); got.Receipt != "read" {
		t.Fatalf("receipt tidak boleh turun: %+v", got)
	}
	m.updateReceiptStatus([]string{"MSG2"}, "delivered")
	if got, _ := m.GetMessage("MSG2"); got.Receipt != "delivered" {
		t.Fatalf("receipt MSG2 = %+v", got)
	}
}

func TestMessageQueueEnqueueValidation(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "test.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()

	if m.queue == nil {
		t.Fatalf("queue harus diinisialisasi")
	}
	if _, err := m.SendAsync("", "halo", ""); err == nil {
		t.Fatalf("to kosong harus error")
	}
	if _, err := m.SendAsync("628111", "  ", ""); err == nil {
		t.Fatalf("message kosong harus error")
	}

	// Enqueue saat belum login: item diterima antrean lalu gagal dengan status failed.
	m.queue.SetDelay(10 * time.Millisecond)
	res, err := m.SendAsync("628111", "Halo", "")
	if err != nil {
		t.Fatalf("SendAsync error: %v", err)
	}
	if res["queued"] != true || res["status"] != "pending" {
		t.Fatalf("response SendAsync = %+v", res)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st := m.QueueStats()
		if st.Failed == 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	st := m.QueueStats()
	if st.Failed != 1 || st.Sent != 0 || !strings.Contains(st.LastError, "belum login") {
		t.Fatalf("stats antrean = %+v", st)
	}

	items, total := m.ListMessages(10, 0, "", "", "")
	if total != 1 || items[0].Status != "failed" {
		t.Fatalf("riwayat async = %+v total=%d", items, total)
	}
}

func TestPendingRowUpdatedNotDuplicated(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "test.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()

	seq, err := m.insertPending("628111", "text", "Halo", "", "")
	if err != nil {
		t.Fatalf("insertPending error: %v", err)
	}
	if seq == 0 {
		t.Fatalf("seq pending harus > 0")
	}
	// Simulasikan antrean selesai mengirim: baris pending yang sama di-update jadi sent.
	m.markMessageSent(seq, "MSG-Q1", "628111@s.whatsapp.net", "")

	items, total := m.ListMessages(10, 0, "", "", "")
	if total != 1 || len(items) != 1 {
		t.Fatalf("harus tetap 1 baris, total=%d items=%+v", total, items)
	}
	if items[0].Seq != seq || items[0].Status != "sent" || items[0].ID != "MSG-Q1" || items[0].SentAt == "" {
		t.Fatalf("baris antrean setelah terkirim = %+v", items[0])
	}
	// Receipt dari event WhatsApp meng-update baris yang sama.
	m.updateReceiptStatus([]string{"MSG-Q1"}, "read")
	got, found := m.GetMessage("MSG-Q1")
	if !found || got.Receipt != "read" || got.Seq != seq {
		t.Fatalf("receipt pada baris antrean = %+v found=%v", got, found)
	}
	// Gagal kirim meng-update baris pending yang sama menjadi failed.
	seq2, _ := m.insertPending("628222", "text", "Gagal", "", "")
	m.markMessageSent(seq2, "", "", "belum login")
	_, total = m.ListMessages(10, 0, "failed", "", "")
	if total != 1 {
		t.Fatalf("total failed = %d, want 1", total)
	}
}

func TestRecordEventUpdatesReceiptInStore(t *testing.T) {
	m, err := NewManager(filepath.Join(t.TempDir(), "test.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	defer m.Close()
	m.recordSent("628111", "628111@s.whatsapp.net", "text", "Halo", "", "", "M1", time.Now())
	m.updateReceiptStatus([]string{"M1"}, "played")
	got, found := m.GetMessage("M1")
	if !found || got.Receipt != "played" {
		t.Fatalf("receipt = %+v found=%v", got, found)
	}
}
