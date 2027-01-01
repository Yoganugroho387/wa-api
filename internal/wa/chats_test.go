// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"google.golang.org/protobuf/proto"
)

func TestChatsFromInboxAndOutgoing(t *testing.T) {
	m := newTestManager(t)
	now := time.Now()
	if _, err := m.insertInbox(InboxMessage{
		MessageID: "M1", Chat: "628111@s.whatsapp.net", Sender: "628111@s.whatsapp.net",
		PushName: "Budi", Timestamp: now.Add(-2 * time.Minute).Format(time.RFC3339),
		MessageType: "text", Text: "halo dari budi",
	}, &waE2E.Message{Conversation: proto.String("halo dari budi")}); err != nil {
		t.Fatalf("insertInbox: %v", err)
	}
	if _, err := m.insertInbox(InboxMessage{
		MessageID: "G1", Chat: "12345@g.us", Sender: "628222@s.whatsapp.net",
		PushName: "Sari", Timestamp: now.Add(-time.Minute).Format(time.RFC3339),
		IsGroup: true, MessageType: "text", Text: "rapat jam 3",
	}, &waE2E.Message{Conversation: proto.String("rapat jam 3")}); err != nil {
		t.Fatalf("insertInbox group: %v", err)
	}
	m.recordSent("628333", "628333@s.whatsapp.net", "text", "balasan saya", "", "", "OUT1", now)
	// Status broadcast bukan percakapan dan harus diabaikan.
	if _, err := m.insertInbox(InboxMessage{
		MessageID: "S1", Chat: "status@broadcast", Sender: "77219368038461@lid",
		PushName: "Yoga", Timestamp: now.Format(time.RFC3339), MessageType: "text", Text: "[unknown]",
	}, nil); err != nil {
		t.Fatalf("insertInbox status: %v", err)
	}
	m.touchChat("status@broadcast", "77219368038461@lid", "Yoga", "text", "status baru", now.Format(time.RFC3339), false, 1)

	chats, err := m.ListChats(context.Background(), "", 50)
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if len(chats) != 3 {
		t.Fatalf("expected 3 chats, got %d: %+v", len(chats), chats)
	}
	for _, c := range chats {
		if c.JID == "status@broadcast" {
			t.Fatalf("status@broadcast should be hidden: %+v", c)
		}
	}
	// Chat terbaru (pesan keluar) harus di urutan pertama.
	if chats[0].JID != "628333@s.whatsapp.net" || !chats[0].LastFromMe || chats[0].LastMessage != "balasan saya" {
		t.Fatalf("unexpected first chat: %+v", chats[0])
	}
	var group *ChatSummary
	for i := range chats {
		if chats[i].JID == "12345@g.us" {
			group = &chats[i]
		}
	}
	if group == nil || !group.IsGroup || group.LastMessage != "rapat jam 3" {
		t.Fatalf("unexpected group chat: %+v", group)
	}

	// Pencarian nama dan pesan.
	found, err := m.ListChats(context.Background(), "budi", 50)
	if err != nil || len(found) != 1 || found[0].JID != "628111@s.whatsapp.net" {
		t.Fatalf("search budi = %+v, err=%v", found, err)
	}
	if found[0].LastSenderName != "Budi" || found[0].LastMessage != "halo dari budi" {
		t.Fatalf("unexpected DM summary: %+v", found[0])
	}

	// Pesan per chat digabung dan urut lama ke baru.
	msgs, err := m.GetChatMessages(context.Background(), "628333@s.whatsapp.net", 20)
	if err != nil || len(msgs) != 1 || !msgs[0].FromMe || msgs[0].Text != "balasan saya" {
		t.Fatalf("outgoing messages = %+v, err=%v", msgs, err)
	}
	msgs, err = m.GetChatMessages(context.Background(), "12345@g.us", 20)
	if err != nil || len(msgs) != 1 || msgs[0].SenderName != "Sari" || !msgs[0].IsGroup {
		t.Fatalf("group messages = %+v, err=%v", msgs, err)
	}
}

func TestImportHistorySync(t *testing.T) {
	m := newTestManager(t)
	ts := uint64(time.Now().Add(-time.Hour).UnixMilli())
	text := "pesan lama"
	data := &waHistorySync.HistorySync{
		Conversations: []*waHistorySync.Conversation{
			{
				ID:                    proto.String("628444@s.whatsapp.net"),
				DisplayName:           proto.String("Dewi"),
				ConversationTimestamp: proto.Uint64(ts),
				UnreadCount:           proto.Uint32(2),
				Pinned:                proto.Uint32(1),
				Messages: []*waHistorySync.HistorySyncMsg{
					{
						Message: &waWeb.WebMessageInfo{
							Key: &waCommon.MessageKey{
								RemoteJID: proto.String("628444@s.whatsapp.net"),
								FromMe:    proto.Bool(false),
								ID:        proto.String("H1"),
							},
							MessageTimestamp: proto.Uint64(ts / 1000),
							Message:          &waE2E.Message{Conversation: proto.String(text)},
						},
					},
				},
			},
		},
	}
	m.importHistorySync(data)
	// Impor ulang tidak boleh menggandakan pesan.
	m.importHistorySync(data)

	chats, err := m.ListChats(context.Background(), "", 20)
	if err != nil || len(chats) != 1 {
		t.Fatalf("chats after history = %+v, err=%v", chats, err)
	}
	c := chats[0]
	if c.Name != "Dewi" || c.Unread != 2 || !c.Pinned || c.LastMessage != "pesan lama" {
		t.Fatalf("unexpected history chat: %+v", c)
	}
	msgs, err := m.GetChatMessages(context.Background(), c.JID, 20)
	if err != nil || len(msgs) != 1 || msgs[0].ID != "H1" || msgs[0].Text != "pesan lama" {
		t.Fatalf("history messages = %+v, err=%v", msgs, err)
	}
	if err := m.MarkChatRead(c.JID); err != nil {
		t.Fatalf("MarkChatRead: %v", err)
	}
	chats, _ = m.ListChats(context.Background(), "", 20)
	if len(chats) != 1 || chats[0].Unread != 0 {
		t.Fatalf("unread should be cleared: %+v", chats)
	}
}

func TestIncomingDirectMessageAppearsInChats(t *testing.T) {
	m := newTestManager(t)
	msg := newTestMessageInfo("IN-DM-1", "628777", "628777", false, time.Now())
	msg.Message = &waE2E.Message{Conversation: proto.String("halo masuk")}
	m.onMessageEvent(&msg, nil)

	chats, err := m.ListChats(context.Background(), "", 20)
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if len(chats) != 1 {
		t.Fatalf("expected 1 chat, got %d: %+v", len(chats), chats)
	}
	c := chats[0]
	if c.JID != "628777@s.whatsapp.net" || c.IsGroup || c.LastMessage != "halo masuk" || c.LastFromMe || c.Unread != 1 || c.LastSenderName != "Tester" {
		t.Fatalf("unexpected incoming chat: %+v", c)
	}
	msgs, err := m.GetChatMessages(context.Background(), c.JID, 20)
	if err != nil || len(msgs) != 1 || msgs[0].FromMe || msgs[0].Text != "halo masuk" || msgs[0].SenderName != "Tester" {
		t.Fatalf("incoming messages = %+v, err=%v", msgs, err)
	}
	// Pesan baru masuk berikutnya harus menambah unread dan memperbarui preview.
	msg2 := newTestMessageInfo("IN-DM-2", "628777", "628777", false, time.Now().Add(time.Second))
	msg2.Message = &waE2E.Message{Conversation: proto.String("pesan kedua")}
	m.onMessageEvent(&msg2, nil)
	chats, _ = m.ListChats(context.Background(), "", 20)
	if len(chats) != 1 || chats[0].LastMessage != "pesan kedua" || chats[0].Unread != 2 {
		t.Fatalf("setelah pesan kedua: %+v", chats)
	}
}

func TestChatInfoUnknownDM(t *testing.T) {
	m := newTestManager(t)
	info, err := m.GetChatInfo(context.Background(), "628555@s.whatsapp.net")
	if err != nil {
		t.Fatalf("GetChatInfo: %v", err)
	}
	if info["phone"] != "628555" || info["is_group"] != false {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := m.GetChatInfo(context.Background(), "999@g.us"); err == nil {
		t.Fatalf("expected error for unknown group")
	}
}
