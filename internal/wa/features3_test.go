// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	m, err := NewManager(filepath.Join(t.TempDir(), "test.db"), "")
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	t.Cleanup(m.Close)
	return m
}

// newTestMessageInfo membuat events.Message minimal untuk pengujian parsing.
func newTestMessageInfo(id, chat, sender string, isGroup bool, ts time.Time) events.Message {
	chatJID, _ := parseJID(chat)
	senderJID, _ := parseJID(sender)
	return events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     chatJID,
				Sender:   senderJID,
				IsGroup:  isGroup,
				IsFromMe: false,
			},
			ID:        types.MessageID(id),
			Timestamp: ts,
			PushName:  "Tester",
		},
	}
}

func TestWebpDimensions(t *testing.T) {
	// VP8X: RIFF + size + WEBP + VP8X + chunk size(4) + flags(4) + width-1(3) + height-1(3)
	buf := make([]byte, 40)
	copy(buf[0:4], "RIFF")
	copy(buf[8:12], "WEBP")
	copy(buf[12:16], "VP8X")
	buf[24], buf[25], buf[26] = 0x1f, 0x01, 0x00 // width = 0x11f + 1 = 288
	buf[27], buf[28], buf[29] = 0x5f, 0x00, 0x00 // height = 0x5f + 1 = 96
	w, h := webpDimensions(buf)
	if w != 288 || h != 96 {
		t.Fatalf("webpDimensions VP8X = %dx%d, want 288x96", w, h)
	}
	if w, h := webpDimensions([]byte("bukan webp")); w != 0 || h != 0 {
		t.Fatalf("non-webp harus 0,0: %d,%d", w, h)
	}
	// VP8L: bits width = (bits & 0x3FFF) + 1, height = ((bits >> 14) & 0x3FFF) + 1
	l := make([]byte, 32)
	copy(l[0:4], "RIFF")
	copy(l[8:12], "WEBP")
	copy(l[12:16], "VP8L")
	l[20] = 0x2f
	bits := uint32(511-1) | uint32(255-1)<<14
	l[21], l[22], l[23], l[24] = byte(bits), byte(bits>>8), byte(bits>>16), byte(bits>>24)
	if w, h := webpDimensions(l); w != 511 || h != 255 {
		t.Fatalf("webpDimensions VP8L = %dx%d, want 511x255", w, h)
	}
}

func TestParseDisappearingDuration(t *testing.T) {
	valid := map[string]time.Duration{
		"":    7 * 24 * time.Hour,
		"0":   0,
		"off": 0,
		"1d":  24 * time.Hour,
		"7d":  7 * 24 * time.Hour,
		"90d": 90 * 24 * time.Hour,
		"24h": 24 * time.Hour,
		"1":   24 * time.Hour,
	}
	for in, want := range valid {
		got, ok := ParseDisappearingDuration(in)
		if !ok || got != want {
			t.Fatalf("ParseDisappearingDuration(%q) = %v, %v; want %v, true", in, got, ok, want)
		}
	}
	if _, ok := ParseDisappearingDuration("kadang"); ok {
		t.Fatalf("timer tidak valid harus false")
	}
}

func TestParseIncomingMessageTextAndMedia(t *testing.T) {
	base := newTestMessageInfo("MSG1", "628111", "628111", false, time.Now())
	base.Message = &waE2E.Message{Conversation: proto.String("Halo dunia")}
	res := parseIncomingMessage(&base)
	if res.MessageType != "text" || res.Text != "Halo dunia" {
		t.Fatalf("text parse = %+v", res)
	}
	base.Message = &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
		Caption:  proto.String("foto kucing"),
		Mimetype: proto.String("image/jpeg"),
		URL:      proto.String("https://mmg.whatsapp.net/a"),
	}}
	res = parseIncomingMessage(&base)
	if res.MessageType != "image" || res.Caption != "foto kucing" || res.MimeType != "image/jpeg" {
		t.Fatalf("image parse = %+v", res)
	}
	if res.Detail["media_type"] != "image" {
		t.Fatalf("detail media_type = %v", res.Detail["media_type"])
	}
	base.Message = &waE2E.Message{StickerMessage: &waE2E.StickerMessage{
		Mimetype: proto.String("image/webp"),
	}}
	res = parseIncomingMessage(&base)
	if res.MessageType != "sticker" || res.Detail["media_type"] != "sticker" {
		t.Fatalf("sticker parse = %+v", res)
	}
}

func TestParseIncomingMessagePollAndVote(t *testing.T) {
	base := newTestMessageInfo("POLL1", "628222", "628222", false, time.Now())
	base.Message = &waE2E.Message{PollCreationMessage: &waE2E.PollCreationMessage{
		Name: proto.String("Warna?"),
		Options: []*waE2E.PollCreationMessage_Option{
			{OptionName: proto.String("Merah")},
			{OptionName: proto.String("Biru")},
		},
		SelectableOptionsCount: proto.Uint32(1),
	}}
	res := parseIncomingMessage(&base)
	if res.MessageType != "poll" {
		t.Fatalf("poll type = %q", res.MessageType)
	}
	if names, ok := res.Detail["options"].([]string); !ok || len(names) != 2 || names[0] != "Merah" || names[1] != "Biru" {
		t.Fatalf("poll options = %#v", res.Detail["options"])
	}

	vote := newTestMessageInfo("VOTE1", "628222", "628333", false, time.Now())
	vote.Message = &waE2E.Message{PollUpdateMessage: &waE2E.PollUpdateMessage{
		PollCreationMessageKey: &waCommon.MessageKey{ID: proto.String("POLL1")},
	}}
	voteRes := parseIncomingMessageWithVote(&vote, &waE2E.PollVoteMessage{
		SelectedOptions: [][]byte{[]byte("hash-1")},
	})
	if voteRes.MessageType != "poll" {
		t.Fatalf("poll vote type = %q", voteRes.MessageType)
	}
	if voteRes.Detail["vote"] != true || voteRes.Detail["decrypted"] != true {
		t.Fatalf("poll vote detail = %#v", voteRes.Detail)
	}
	if hashes, ok := voteRes.Detail["selected_options_hash"].([]string); !ok || len(hashes) != 1 || hashes[0] != "aGFzaC0x" {
		t.Fatalf("selected_options_hash = %#v", voteRes.Detail["selected_options_hash"])
	}
}

func TestInboxLifecycle(t *testing.T) {
	m := newTestManager(t)
	raw := &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: proto.String("foto"), Mimetype: proto.String("image/jpeg")}}
	seq, err := m.insertInbox(InboxMessage{
		MessageID:   "MSG-IN-1",
		Chat:        "628111@s.whatsapp.net",
		Sender:      "628111@s.whatsapp.net",
		PushName:    "Budi",
		Timestamp:   time.Now().Format(time.RFC3339),
		MessageType: "image",
		Caption:     "foto",
		MimeType:    "image/jpeg",
	}, raw)
	if err != nil || seq <= 0 {
		t.Fatalf("insertInbox: seq=%d err=%v", seq, err)
	}
	items, total := m.ListInboxMessages(10, 0, "", "", "")
	if total != 1 || len(items) != 1 || items[0].MessageID != "MSG-IN-1" {
		t.Fatalf("ListInboxMessages: total=%d items=%+v", total, items)
	}
	if got, found := m.GetInboxMessage("MSG-IN-1"); !found || got.Proto == "" || got.Caption != "foto" {
		t.Fatalf("GetInboxMessage = %+v, found=%v", got, found)
	}
	if _, found := m.GetInboxMessage("TIDAK-ADA"); found {
		t.Fatalf("message tidak ada harus false")
	}
	// filter chat & q
	if _, total := m.ListInboxMessages(10, 0, "628111", "image", "foto"); total != 1 {
		t.Fatalf("filter chat/type/q total = %d", total)
	}
	if _, total := m.ListInboxMessages(10, 0, "628999", "", ""); total != 0 {
		t.Fatalf("filter chat lain total = %d", total)
	}
	// download media tanpa koneksi harus ErrNotLoggedIn setelah validasi
	_, err = m.DownloadInboxMedia(context.Background(), InboxDownloadInput{ID: "MSG-IN-1"})
	if !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("DownloadInboxMedia tanpa login error = %v, want ErrNotLoggedIn", err)
	}
	if !m.DeleteInboxMessage("MSG-IN-1") {
		t.Fatalf("DeleteInboxMessage harus true")
	}
	if _, found := m.GetInboxMessage("MSG-IN-1"); found {
		t.Fatalf("pesan harus terhapus")
	}
	if !m.DeleteInboxMessage("MSG-IN-1") == true {
		// sudah dihapus; panggilan kedua harus false
	}
	if m.DeleteInboxMessage("MSG-IN-1") {
		t.Fatalf("hapus kedua harus false")
	}
}

func TestInboxDownloadValidation(t *testing.T) {
	m := newTestManager(t)
	if _, err := m.DownloadInboxMedia(context.Background(), InboxDownloadInput{}); err == nil {
		t.Fatalf("id kosong harus error")
	}
	if _, err := m.DownloadInboxMedia(context.Background(), InboxDownloadInput{ID: "tidak-ada"}); !errors.Is(err, ErrInboxNotFound) {
		t.Fatalf("id tidak ada = %v, want ErrInboxNotFound", err)
	}
	// pesan tanpa media
	if _, err := m.insertInbox(InboxMessage{MessageID: "TXT1", Chat: "628111@s.whatsapp.net", Sender: "628111@s.whatsapp.net", MessageType: "text"}, &waE2E.Message{Conversation: proto.String("halo")}); err != nil {
		t.Fatalf("insert text: %v", err)
	}
	if _, err := m.DownloadInboxMedia(context.Background(), InboxDownloadInput{ID: "TXT1"}); err == nil || !strings.Contains(err.Error(), "tidak memiliki media") {
		t.Fatalf("pesan teks tanpa media error = %v", err)
	}
	// proto_base64 tidak valid
	if _, err := m.DownloadMedia(context.Background(), DownloadMediaInput{ProtoBase64: "!!!bukan-base64"}); err == nil || !strings.Contains(err.Error(), "proto_base64") {
		t.Fatalf("proto_base64 invalid error = %v", err)
	}
	if _, err := m.DownloadMedia(context.Background(), DownloadMediaInput{}); err == nil || !strings.Contains(err.Error(), "wajib diisi") {
		t.Fatalf("id/proto kosong error = %v", err)
	}
}

func TestNewMethodsValidationBeforeLogin(t *testing.T) {
	m := newTestManager(t)
	ctx := context.Background()

	// Validasi input harus mengembalikan error input (bukan ErrNotLoggedIn)
	if _, err := m.SendSticker(ctx, MediaInput{To: "628111"}); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendSticker tanpa url/base64 harus error input, got %v", err)
	}
	if _, err := m.SendSticker(ctx, MediaInput{To: "628111", Base64: "aGVsbG8="}); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendSticker valid tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SendPoll(ctx, PollInput{To: "628111", Name: "Q", Options: []string{"a"}}); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendPoll <2 opsi harus error input, got %v", err)
	}
	if _, err := m.SendPoll(ctx, PollInput{To: "628111", Name: "Q", Options: []string{"a", "b"}, SelectableCount: 3}); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendPoll selectable > opsi harus error input, got %v", err)
	}
	if _, err := m.SendPoll(ctx, PollInput{To: "628111", Name: "Q", Options: []string{"a", "b"}}); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendPoll valid tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SendPollVote(ctx, "628111", "POLL1", "", []string{"a"}, time.Time{}); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendPollVote tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SendPollVote(ctx, "628111", "", "", []string{"a"}, time.Time{}); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendPollVote tanpa poll_id harus error input, got %v", err)
	}
	if _, err := m.SetDisappearingTimer(ctx, "628111", "kadang"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetDisappearingTimer timer invalid harus error input, got %v", err)
	}
	if _, err := m.SetDisappearingTimer(ctx, "628111", "7d"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetDisappearingTimer tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SetDefaultDisappearingTimer(ctx, "invalid"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetDefaultDisappearingTimer invalid harus error input, got %v", err)
	}
	if _, err := m.RejectCall(ctx, "628111", ""); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("RejectCall tanpa call_id harus error input, got %v", err)
	}
	if _, err := m.RejectCall(ctx, "628111", "CALL1"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("RejectCall tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SubscribePresence(ctx, "628111"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SubscribePresence tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetPrivacySettings(ctx, false); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetPrivacySettings tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SetPrivacySetting(ctx, "tidak_ada", "all"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetPrivacySetting nama invalid harus error input, got %v", err)
	}
	if _, err := m.SetPrivacySetting(ctx, "read_receipts", "all"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetPrivacySetting tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetStatusPrivacy(ctx); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetStatusPrivacy tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SetStatusMessage(ctx, StatusInput{}); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetStatusMessage kosong harus error input, got %v", err)
	}
	if _, err := m.SetStatusMessage(ctx, StatusInput{Text: "Halo"}); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetStatusMessage tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetContactQRLink(ctx, false); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetContactQRLink tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.ResolveContactQRLink(ctx, ""); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("ResolveContactQRLink kosong harus error input, got %v", err)
	}
	if _, err := m.GetBusinessProfile(ctx, "628111"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetBusinessProfile tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.ResolveBusinessMessageLink(ctx, "abc"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("ResolveBusinessMessageLink tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetOrderDetails(ctx, "1", ""); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetOrderDetails tanpa token harus error input, got %v", err)
	}
	if _, err := m.GetOrderDetails(ctx, "1", "tok"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetOrderDetails tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetUserDevices(ctx, "628111"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetUserDevices tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetBotList(ctx); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetBotList tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetBotProfiles(ctx); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetBotProfiles tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetServerPushNotificationConfig(ctx); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetServerPushNotificationConfig tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.RegisterPushNotifications(ctx, PushNotificationInput{Type: "fcm"}); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("RegisterPushNotifications tanpa token harus error input, got %v", err)
	}
	if _, err := m.RegisterPushNotifications(ctx, PushNotificationInput{Type: "web", Endpoint: "https://x", Auth: "a", P256DH: "b"}); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("RegisterPushNotifications web tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SendProtocolReceipt(ctx, "", "read"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendProtocolReceipt kosong harus error input, got %v", err)
	}
	if _, err := m.SendProtocolReceipt(ctx, "MSG1", "salah"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendProtocolReceipt type invalid harus error input, got %v", err)
	}
	if _, err := m.SendProtocolReceipt(ctx, "MSG1", "read"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SendProtocolReceipt tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetBlocklist(ctx, ""); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetBlocklist tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.UpdateBlocklist(ctx, "628111", "hapus", ""); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("UpdateBlocklist action invalid harus error input, got %v", err)
	}
	if _, err := m.UpdateBlocklist(ctx, "628111", "block", ""); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("UpdateBlocklist tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.DownloadMedia(ctx, DownloadMediaInput{ProtoBase64: "aGVsbG8="}); err == nil {
		t.Fatalf("proto_base64 bukan protobuf valid harus error")
	}
}

func TestGroupExtraValidation(t *testing.T) {
	m := newTestManager(t)
	ctx := context.Background()
	if _, err := m.SetGroupMemberAddMode(ctx, "628111", "all"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetGroupMemberAddMode non-grup harus error input, got %v", err)
	}
	if _, err := m.SetGroupMemberAddMode(ctx, "123@g.us", "salah"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetGroupMemberAddMode mode invalid harus error input, got %v", err)
	}
	if _, err := m.SetGroupMemberAddMode(ctx, "123@g.us", "all"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetGroupMemberAddMode tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SetGroupDescription(ctx, "123@g.us", ""); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetGroupDescription kosong harus error input, got %v", err)
	}
	if _, err := m.SetGroupDescription(ctx, "123@g.us", "desc"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetGroupDescription tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetGroupInfoFromLink(ctx, ""); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetGroupInfoFromLink kosong harus error input, got %v", err)
	}
	if _, err := m.GetGroupInfoFromLink(ctx, "https://chat.whatsapp.com/ABC"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetGroupInfoFromLink tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetGroupInfoFromInvite(ctx, "123@g.us", "628111", "", 0); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetGroupInfoFromInvite code kosong harus error input, got %v", err)
	}
	if _, err := m.JoinGroupWithInvite(ctx, "123@g.us", "628111", "CODE", 0); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("JoinGroupWithInvite tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetSubGroups(ctx, "123@g.us"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetSubGroups tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.GetLinkedGroupsParticipants(ctx, "123@g.us"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("GetLinkedGroupsParticipants tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.LinkGroup(ctx, "123@g.us", "456@g.us"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("LinkGroup tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.UnlinkGroup(ctx, "123@g.us", "456@g.us"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("UnlinkGroup tanpa login = %v, want ErrNotLoggedIn", err)
	}
}

func TestExtractInviteCode(t *testing.T) {
	cases := map[string]string{
		"https://chat.whatsapp.com/ABC123?mode=auto": "ABC123",
		"https://chat.whatsapp.com/XYZ":              "XYZ",
		"https://chat.whatsapp.com/":                 "",
		"  KODE123  ":                                "KODE123",
		"":                                           "",
	}
	for in, want := range cases {
		if got := extractInviteCode(in); got != want {
			t.Fatalf("extractInviteCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestProxyValidationAndStatus(t *testing.T) {
	m := newTestManager(t)
	for _, bad := range []string{"ftp://127.0.0.1:21", "http://", "://rusak"} {
		if err := validateProxyAddress(bad); err == nil {
			t.Fatalf("validateProxyAddress(%q) harus error", bad)
		}
	}
	for _, good := range []string{"http://127.0.0.1:8080", "https://proxy.local:3128", "socks5://user:pass@127.0.0.1:1080"} {
		if err := validateProxyAddress(good); err != nil {
			t.Fatalf("validateProxyAddress(%q) error: %v", good, err)
		}
	}
	// SetProxy tanpa alamat (hapus proxy) harus selalu bisa
	if _, err := m.SetProxy("", ProxyOptions{}); err != nil {
		t.Fatalf("SetProxy kosong error: %v", err)
	}
	if _, err := m.SetProxy("ftp://127.0.0.1:21", ProxyOptions{}); err == nil {
		t.Fatalf("SetProxy skema invalid harus error")
	}
	if _, err := m.SetProxy("socks5://127.0.0.1:1080", ProxyOptions{NoMedia: true}); err != nil {
		t.Fatalf("SetProxy valid error: %v", err)
	}
	if got := m.GetProxy(); got != "socks5://127.0.0.1:1080" {
		t.Fatalf("GetProxy = %q", got)
	}
	if st := m.GetStatus(); st.Proxy != "socks5://127.0.0.1:1080" {
		t.Fatalf("GetStatus().Proxy = %q", st.Proxy)
	}
	if _, err := m.SetProxy("", ProxyOptions{}); err != nil {
		t.Fatalf("SetProxy reset error: %v", err)
	}
	if m.GetProxy() != "" {
		t.Fatalf("GetProxy setelah reset = %q", m.GetProxy())
	}
}

func TestAppstateParsing(t *testing.T) {
	for in, want := range map[string]string{
		"":                     "regular",
		"regular":              "regular",
		"critical_block":       "critical_block",
		"critical_unblock_low": "critical_unblock_low",
		"regular_low":          "regular_low",
		"regular_high":         "regular_high",
	} {
		got, err := parseAppStateName(in)
		if err != nil || string(got) != want {
			t.Fatalf("parseAppStateName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := parseAppStateName("ngawur"); err == nil {
		t.Fatalf("nama appstate invalid harus error")
	}
}

func TestFetchAppStateValidation(t *testing.T) {
	m := newTestManager(t)
	if _, err := m.FetchAppState(context.Background(), "ngawur", false, false); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("FetchAppState nama invalid harus error input, got %v", err)
	}
	if _, err := m.FetchAppState(context.Background(), "regular_high", false, false); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("FetchAppState tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.MarkNotDirty(context.Background(), "", time.Now()); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("MarkNotDirty kosong harus error input, got %v", err)
	}
	if _, err := m.FetchStickerPack(context.Background(), ""); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("FetchStickerPack kosong harus error input, got %v", err)
	}
	if _, err := m.FetchStickerPack(context.Background(), "abc"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("FetchStickerPack tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.SetPassive(context.Background(), true); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("SetPassive tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.RequestHistorySync(context.Background(), "628111", "MSG1", "", false, time.Now(), 200); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("RequestHistorySync count>100 harus error input, got %v", err)
	}
	if _, err := m.RequestHistorySync(context.Background(), "628111", "MSG1", "", false, time.Now(), 20); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("RequestHistorySync tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.DecryptEventMessage(context.Background(), "628111", "", "MSG1", false, "!!!", "reaction"); err == nil {
		t.Fatalf("DecryptEventMessage proto invalid harus error")
	}
	if _, err := m.DecryptEventMessage(context.Background(), "628111", "", "", false, "aGVsbG8=", "reaction"); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("DecryptEventMessage tanpa message_id harus error input, got %v", err)
	}
	if _, err := m.EncryptComment(context.Background(), "628111", "", "MSG1", "", false); err == nil || errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("EncryptComment kosong harus error input, got %v", err)
	}
	if _, err := m.EncryptComment(context.Background(), "628111", "", "MSG1", "hi", false); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("EncryptComment tanpa login = %v, want ErrNotLoggedIn", err)
	}
	if _, err := m.EncryptReaction(context.Background(), "628111", "", "MSG1", "👍", false); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("EncryptReaction tanpa login = %v, want ErrNotLoggedIn", err)
	}
}

func TestEventHandlersRecordEvents(t *testing.T) {
	m := newTestManager(t)

	// Call offer
	m.onCallOffer(&events.CallOffer{
		BasicCallMeta: types.BasicCallMeta{
			CallID:    "CALL1",
			From:      types.NewJID("628111", types.DefaultUserServer),
			Timestamp: time.Now(),
		},
	})
	// Presence & chat presence
	m.onPresence(&events.Presence{
		From:        types.NewJID("628111", types.DefaultUserServer),
		Unavailable: true,
	})
	m.onChatPresence(&events.ChatPresence{
		MessageSource: types.MessageSource{
			Chat:   types.NewJID("628111", types.DefaultUserServer),
			Sender: types.NewJID("628111", types.DefaultUserServer),
		},
		State: types.ChatPresenceComposing,
	})
	// Blocklist change
	m.onBlocklistChange(&events.BlocklistChange{
		JID:    types.NewJID("628111", types.DefaultUserServer),
		Action: events.BlocklistChangeActionBlock,
	})
	// App state sync complete
	m.onAppStateSyncComplete(&events.AppStateSyncComplete{Name: "critical_block", Version: 3, Recovery: true})
	// Temporary ban
	m.onTemporaryBan(&events.TemporaryBan{Code: 402, Expire: time.Hour})
	// Offline sync completed
	m.onOfflineSyncCompleted(&events.OfflineSyncCompleted{Count: 5})

	evs := m.Events()
	typesSeen := map[string]bool{}
	for _, ev := range evs {
		typesSeen[ev.Type] = true
	}
	for _, want := range []string{"call_offer", "presence", "chat_presence", "blocklist_change", "appstate_sync_complete", "temporary_ban", "offline_sync_completed"} {
		if !typesSeen[want] {
			t.Fatalf("event %q tidak tercatat; ada: %v", want, typesSeen)
		}
	}

	// Cek payload metadata pada event presence
	for _, ev := range evs {
		if ev.Type == "presence" {
			if ev.Chat != "628111@s.whatsapp.net" || ev.Payload == nil {
				t.Fatalf("presence event = %+v", ev)
			}
		}
		if ev.Type == "call_offer" {
			if ev.Payload["call_id"] != "CALL1" {
				t.Fatalf("call_offer payload = %+v", ev.Payload)
			}
		}
	}

	// Picture, user about, group info
	m.onPicture(&events.Picture{
		JID:       types.NewJID("628111", types.DefaultUserServer),
		Author:    types.NewJID("628111", types.DefaultUserServer),
		PictureID: "PIC1",
		Remove:    false,
	})
	m.onUserAbout(&events.UserAbout{
		JID:    types.NewJID("628111", types.DefaultUserServer),
		Status: "Halo",
	})
	m.onGroupInfo(&events.GroupInfo{
		JID:       types.NewJID("123", types.GroupServer),
		Sender:    nil,
		Timestamp: time.Now(),
		Name:      &types.GroupName{Name: "Grup Baru"},
	})
	for _, ev := range m.Events() {
		if ev.Type == "picture" && ev.Text == "" {
			t.Fatalf("picture event tanpa teks")
		}
		if ev.Type == "user_about" && ev.Text == "" {
			t.Fatalf("user_about event tanpa teks")
		}
		if ev.Type == "group_info" && ev.Text == "" {
			t.Fatalf("group_info event tanpa teks")
		}
	}
}

func TestOnMessageEventInbox(t *testing.T) {
	m := newTestManager(t)
	msg := newTestMessageInfo("MSG-2", "628111", "628111", false, time.Now())
	msg.Message = &waE2E.Message{Conversation: proto.String("Halo dari inbox")}
	ev := m.onMessageEvent(&msg, nil)
	if ev.Type != "message" || ev.MessageType != "text" || !strings.Contains(ev.Text, "Halo dari inbox") {
		t.Fatalf("onMessageEvent = %+v", ev)
	}
	items, total := m.ListInboxMessages(10, 0, "", "", "")
	if total != 1 || items[0].MessageID != "MSG-2" || items[0].Text != "Halo dari inbox" {
		t.Fatalf("inbox setelah onMessageEvent: total=%d items=%+v", total, items)
	}
	if ev.Payload["inbox_seq"] == nil {
		t.Fatalf("payload harus berisi inbox_seq: %+v", ev.Payload)
	}
}
