// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// ErrChatNotFound dikembalikan bila chat tidak ditemukan.
var ErrChatNotFound = errors.New("chat tidak ditemukan")

// ChatSummary adalah ringkasan satu percakapan (pribadi atau grup) untuk daftar chat.
type ChatSummary struct {
	JID             string `json:"jid"`
	Name            string `json:"name"`
	IsGroup         bool   `json:"is_group"`
	LastMessage     string `json:"last_message"`
	LastMessageType string `json:"last_message_type,omitempty"`
	LastMessageAt   string `json:"last_message_at,omitempty"`
	LastSenderName  string `json:"last_sender_name,omitempty"`
	LastFromMe      bool   `json:"last_from_me"`
	Unread          int    `json:"unread"`
	Pinned          bool   `json:"pinned"`
	Archived        bool   `json:"archived"`
}

// ChatMessage adalah satu pesan di dalam percakapan.
type ChatMessage struct {
	Seq        int64  `json:"seq,omitempty"`
	ID         string `json:"id"`
	Chat       string `json:"chat"`
	Sender     string `json:"sender,omitempty"`
	SenderName string `json:"sender_name,omitempty"`
	FromMe     bool   `json:"from_me"`
	IsGroup    bool   `json:"is_group"`
	Type       string `json:"type"`
	Text       string `json:"text,omitempty"`
	Caption    string `json:"caption,omitempty"`
	Filename   string `json:"filename,omitempty"`
	MimeType   string `json:"mime_type,omitempty"`
	Timestamp  string `json:"timestamp,omitempty"`
	Status     string `json:"status,omitempty"`
}

// initChatStore membuat tabel ringkasan chat untuk menu Chat.
func (m *Manager) initChatStore() error {
	if m.db == nil {
		return errors.New("database belum terbuka")
	}
	const schema = `
CREATE TABLE IF NOT EXISTS chats (
  jid TEXT PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  is_group INTEGER NOT NULL DEFAULT 0,
  last_message TEXT NOT NULL DEFAULT '',
  last_message_type TEXT NOT NULL DEFAULT '',
  last_message_at TEXT NOT NULL DEFAULT '',
  last_sender TEXT NOT NULL DEFAULT '',
  last_from_me INTEGER NOT NULL DEFAULT 0,
  unread INTEGER NOT NULL DEFAULT 0,
  pinned INTEGER NOT NULL DEFAULT 0,
  archived INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_chats_last_message_at ON chats(last_message_at);
`
	if _, err := m.db.Exec(schema); err != nil {
		return fmt.Errorf("gagal membuat tabel chats: %w", err)
	}
	return nil
}

// touchChat memperbarui ringkasan chat saat ada pesan baru masuk/keluar.
func (m *Manager) touchChat(jid, sender, senderName, msgType, preview, at string, fromMe bool, addUnread int) {
	if m.db == nil || strings.TrimSpace(jid) == "" {
		return
	}
	if msgType == "protocol" || msgType == "reaction" {
		return
	}
	// Status/broadcast bukan percakapan dan tidak ditampilkan di menu Chat.
	if strings.HasPrefix(jid, "status@") || jid == "broadcast" {
		return
	}
	if at == "" {
		at = time.Now().Format(time.RFC3339)
	}
	if addUnread < 0 {
		addUnread = 0
	}
	isGroup := strings.HasSuffix(jid, "@g.us")
	groupFlag := 0
	if isGroup {
		groupFlag = 1
	}
	fromMeFlag := 0
	if fromMe {
		fromMeFlag = 1
	}
	_, err := m.db.Exec(`INSERT INTO chats
(jid, is_group, last_message, last_message_type, last_message_at, last_sender, last_from_me, unread, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(jid) DO UPDATE SET
  last_message = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_message ELSE chats.last_message END,
  last_message_type = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_message_type ELSE chats.last_message_type END,
  last_message_at = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_message_at ELSE chats.last_message_at END,
  last_sender = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_sender ELSE chats.last_sender END,
  last_from_me = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_from_me ELSE chats.last_from_me END,
  unread = CASE WHEN excluded.unread > 0 THEN chats.unread + excluded.unread ELSE chats.unread END,
  updated_at = excluded.updated_at`,
		jid, groupFlag, preview, msgType, at, senderName, fromMeFlag, addUnread, time.Now().Format(time.RFC3339))
	if err != nil {
		m.log.Errorf("gagal memperbarui ringkasan chat: %v", err)
	}
	_ = sender
}

// saveHistoryChat menyimpan ringkasan chat dari sinkronisasi riwayat WhatsApp.
func (m *Manager) saveHistoryChat(c ChatSummary) {
	if m.db == nil || c.JID == "" {
		return
	}
	groupFlag := 0
	if c.IsGroup {
		groupFlag = 1
	}
	fromMeFlag := 0
	if c.LastFromMe {
		fromMeFlag = 1
	}
	pinnedFlag, archivedFlag := 0, 0
	if c.Pinned {
		pinnedFlag = 1
	}
	if c.Archived {
		archivedFlag = 1
	}
	_, err := m.db.Exec(`INSERT INTO chats
(jid, name, is_group, last_message, last_message_type, last_message_at, last_sender, last_from_me, unread, pinned, archived, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(jid) DO UPDATE SET
  name = CASE WHEN excluded.name != '' THEN excluded.name ELSE chats.name END,
  is_group = excluded.is_group,
  last_message = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_message ELSE chats.last_message END,
  last_message_type = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_message_type ELSE chats.last_message_type END,
  last_message_at = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_message_at ELSE chats.last_message_at END,
  last_sender = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_sender ELSE chats.last_sender END,
  last_from_me = CASE WHEN excluded.last_message_at >= chats.last_message_at THEN excluded.last_from_me ELSE chats.last_from_me END,
  unread = CASE WHEN excluded.unread > chats.unread THEN excluded.unread ELSE chats.unread END,
  pinned = excluded.pinned, archived = excluded.archived,
  updated_at = excluded.updated_at`,
		c.JID, c.Name, groupFlag, c.LastMessage, c.LastMessageType, c.LastMessageAt, c.LastSenderName, fromMeFlag,
		c.Unread, pinnedFlag, archivedFlag, time.Now().Format(time.RFC3339))
	if err != nil {
		m.log.Errorf("gagal menyimpan chat riwayat: %v", err)
	}
}

func parseChatTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Time{}
}

func chatTimeFromMs(ms uint64) string {
	if ms == 0 {
		return ""
	}
	return time.UnixMilli(int64(ms)).UTC().Format(time.RFC3339)
}

func jidUserNoDevice(jid string) string {
	user := jid
	if i := strings.Index(user, "@"); i >= 0 {
		user = user[:i]
	}
	if i := strings.Index(user, ":"); i >= 0 {
		user = user[:i]
	}
	return user
}

func jidDisplayName(jid string) string {
	user := jid
	if i := strings.Index(user, ":"); i >= 0 {
		user = user[:i]
	}
	if i := strings.Index(user, "@"); i >= 0 {
		user = user[:i]
	}
	return user
}

// importHistorySync mengimpor chat dan pesan dari sinkronisasi riwayat WhatsApp
// agar menu Chat langsung menampilkan riwayat percakapan seperti di WhatsApp.
func (m *Manager) importHistorySync(data *waHistorySync.HistorySync) {
	if m.db == nil || data == nil {
		return
	}
	pushNames := map[string]string{}
	for _, pn := range data.GetPushnames() {
		id := strings.TrimSpace(pn.GetID())
		name := strings.TrimSpace(pn.GetPushname())
		if id != "" && name != "" {
			pushNames[id] = name
			if !strings.Contains(id, "@") {
				pushNames[id+"@s.whatsapp.net"] = name
			}
		}
	}

	inserted := 0
	const maxInsert = 3000
	for _, conv := range data.GetConversations() {
		if inserted >= maxInsert {
			break
		}
		jid := strings.TrimSpace(conv.GetID())
		if jid == "" || strings.HasPrefix(jid, "status@") {
			continue
		}
		isGroup := strings.HasSuffix(jid, "@g.us")
		name := strings.TrimSpace(conv.GetDisplayName())
		if name == "" {
			name = strings.TrimSpace(conv.GetName())
		}

		var newest ChatMessage
		var newestTime time.Time
		for _, hm := range conv.GetMessages() {
			wi := hm.GetMessage()
			if wi == nil || wi.GetKey() == nil {
				continue
			}
			key := wi.GetKey()
			msgID := key.GetID()
			if msgID == "" {
				continue
			}
			raw := wi.GetMessage()
			detail := parseMessageDetail(raw, nil)
			msgType := "text"
			text, caption, filename, mimeType := "", "", "", ""
			if detail != nil {
				if v, ok := detail["type"].(string); ok && v != "" {
					msgType = v
				}
				text, _ = detail["text"].(string)
				caption, _ = detail["caption"].(string)
				filename, _ = detail["filename"].(string)
				mimeType, _ = detail["mimetype"].(string)
			}
			fromMe := key.GetFromMe()
			sender := key.GetParticipant()
			if sender == "" {
				if fromMe {
					sender = m.selfJIDString()
				} else {
					sender = jid
				}
			}
			ts := chatTimeFromMs(wi.GetMessageTimestamp())
			if ts == "" {
				ts = time.Now().UTC().Format(time.RFC3339)
			}
			senderName := pushNames[sender]
			if senderName == "" && !isGroup {
				senderName = name
			}
			if inserted < maxInsert {
				if ok := m.insertInboxDedup(InboxMessage{
					MessageID:   msgID,
					Chat:        jid,
					Sender:      sender,
					PushName:    senderName,
					Timestamp:   ts,
					IsGroup:     isGroup,
					IsFromMe:    fromMe,
					MessageType: msgType,
					Text:        text,
					Caption:     caption,
					Filename:    filename,
					MimeType:    mimeType,
				}, raw); ok {
					inserted++
				}
			}
			if t := parseChatTime(ts); !t.IsZero() && (newestTime.IsZero() || t.After(newestTime)) {
				newestTime = t
				preview := chatMessagePreview(msgType, text, caption, filename)
				newest = ChatMessage{
					ID: msgID, Chat: jid, Sender: sender, SenderName: senderName, FromMe: fromMe, IsGroup: isGroup,
					Type: msgType, Text: text, Caption: caption, Filename: filename, MimeType: mimeType,
					Timestamp: ts,
				}
				if preview != "" {
					newest.Text = preview
				}
			}
		}

		lastAt := chatTimeFromMs(conv.GetConversationTimestamp())
		if lastAt == "" {
			lastAt = chatTimeFromMs(conv.GetLastMsgTimestamp())
		}
		if lastAt == "" && !newestTime.IsZero() {
			lastAt = newest.Timestamp
		}
		lastText := ""
		lastType := ""
		lastSender := ""
		lastFromMe := false
		if newest.ID != "" {
			lastText = chatMessagePreview(newest.Type, newest.Text, newest.Caption, newest.Filename)
			lastType = newest.Type
			lastSender = newest.SenderName
			lastFromMe = newest.FromMe
		}
		m.saveHistoryChat(ChatSummary{
			JID:             jid,
			Name:            name,
			IsGroup:         isGroup,
			LastMessage:     lastText,
			LastMessageType: lastType,
			LastMessageAt:   lastAt,
			LastSenderName:  lastSender,
			LastFromMe:      lastFromMe,
			Unread:          int(conv.GetUnreadCount()),
			Pinned:          conv.GetPinned() > 0,
			Archived:        conv.GetArchived(),
		})
	}
	if inserted > 0 {
		m.recordEvent("history_imported", fmt.Sprintf("Riwayat chat diimpor: %d pesan", inserted))
	}
}

func (m *Manager) selfJIDString() string {
	if m.client != nil && m.client.Store != nil && m.client.Store.ID != nil {
		return m.client.Store.ID.String()
	}
	return ""
}

// insertInboxDedup menyisipkan pesan masuk hanya bila (message_id, chat) belum ada.
func (m *Manager) insertInboxDedup(msg InboxMessage, raw *waE2E.Message) bool {
	if m.db == nil || msg.MessageID == "" {
		return false
	}
	var protoBlob []byte
	if raw != nil {
		if b, err := proto.Marshal(raw); err == nil {
			protoBlob = b
		}
	}
	groupFlag, fromMeFlag := 0, 0
	if msg.IsGroup {
		groupFlag = 1
	}
	if msg.IsFromMe {
		fromMeFlag = 1
	}
	now := time.Now().Format(time.RFC3339)
	res, err := m.db.Exec(`INSERT INTO inbox_messages
(message_id, chat, sender, sender_alt, push_name, timestamp, is_group, is_from_me, message_type, text, caption, filename, mime_type, proto, created_at)
SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
WHERE NOT EXISTS (SELECT 1 FROM inbox_messages WHERE message_id = ? AND chat = ?)`,
		msg.MessageID, msg.Chat, msg.Sender, msg.SenderAlt, msg.PushName, msg.Timestamp, groupFlag, fromMeFlag,
		msg.MessageType, msg.Text, msg.Caption, msg.Filename, msg.MimeType, protoBlob, now,
		msg.MessageID, msg.Chat)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

func chatMessagePreview(msgType, text, caption, filename string) string {
	if s := strings.TrimSpace(text); s != "" {
		return s
	}
	if s := strings.TrimSpace(caption); s != "" {
		return s
	}
	if filename != "" {
		return "[" + msgType + "] " + filename
	}
	switch msgType {
	case "image":
		return "[Gambar]"
	case "video":
		return "[Video]"
	case "audio":
		return "[Audio]"
	case "document":
		return "[Dokumen]"
	case "sticker":
		return "[Stiker]"
	case "location":
		return "[Lokasi]"
	case "contact":
		return "[Kontak]"
	case "":
		return ""
	default:
		return "[" + msgType + "]"
	}
}

func (m *Manager) joinedGroupsCached(ctx context.Context) []groupCacheEntry {
	m.groupCacheMu.Lock()
	if len(m.groupCache) > 0 && time.Since(m.groupCacheAt) < 5*time.Minute {
		cp := append([]groupCacheEntry(nil), m.groupCache...)
		m.groupCacheMu.Unlock()
		return cp
	}
	m.groupCacheMu.Unlock()

	if m.client == nil || !m.client.IsConnected() {
		m.groupCacheMu.Lock()
		cp := append([]groupCacheEntry(nil), m.groupCache...)
		m.groupCacheMu.Unlock()
		return cp
	}
	groups, err := m.client.GetJoinedGroups(ctx)
	if err != nil {
		m.groupCacheMu.Lock()
		cp := append([]groupCacheEntry(nil), m.groupCache...)
		m.groupCacheMu.Unlock()
		return cp
	}
	entries := make([]groupCacheEntry, 0, len(groups))
	for _, g := range groups {
		entries = append(entries, groupCacheEntry{
			JID:              g.JID.String(),
			Name:             g.Name,
			Topic:            g.Topic,
			ParticipantCount: len(g.Participants),
			Locked:           g.IsLocked,
			Announce:         g.IsAnnounce,
		})
	}
	m.groupCacheMu.Lock()
	m.groupCache = entries
	m.groupCacheAt = time.Now()
	m.groupCacheMu.Unlock()
	return entries
}

func (m *Manager) contactNames(ctx context.Context) map[string]string {
	names := map[string]string{}
	if m.client == nil || m.client.Store == nil || m.client.Store.Contacts == nil {
		return names
	}
	contacts, err := m.client.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		return names
	}
	for jid, info := range contacts {
		name := strings.TrimSpace(info.FullName)
		if name == "" {
			name = strings.TrimSpace(info.FirstName)
		}
		if name == "" {
			name = strings.TrimSpace(info.BusinessName)
		}
		if name == "" {
			name = strings.TrimSpace(info.PushName)
		}
		if name != "" {
			names[jid.String()] = name
			if jid.User != "" {
				names[jid.User] = name
			}
		}
	}
	return names
}

// ListChats mengembalikan daftar chat (pribadi + grup) terbaru seperti WhatsApp.
func (m *Manager) ListChats(ctx context.Context, q string, limit int) ([]ChatSummary, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	chatMap := map[string]*ChatSummary{}
	get := func(jid string) *ChatSummary {
		if c, ok := chatMap[jid]; ok {
			return c
		}
		c := &ChatSummary{JID: jid, IsGroup: strings.HasSuffix(jid, "@g.us")}
		chatMap[jid] = c
		return c
	}

	selfIDUser := jidUserNoDevice(m.selfJIDString())
	selfLIDUser := ""
	if m.client != nil && m.client.Store != nil && m.client.Store.LID.User != "" {
		selfLIDUser = jidUserNoDevice(m.client.Store.LID.String())
	}
	isSelfChat := func(jid string) bool {
		u := jidUserNoDevice(jid)
		if u == "" {
			return false
		}
		return (selfIDUser != "" && u == selfIDUser) || (selfLIDUser != "" && u == selfLIDUser)
	}
	skipChat := func(jid string) bool {
		return isSelfChat(jid) || strings.HasPrefix(jid, "status@") || jid == "broadcast"
	}

	if m.db != nil {
		rows, err := m.db.Query(`SELECT jid, name, is_group, last_message, last_message_type, last_message_at, last_sender, last_from_me, unread, pinned, archived FROM chats`)
		if err == nil {
			for rows.Next() {
				var c ChatSummary
				var isGroup, fromMe, pinned, archived int
				if err := rows.Scan(&c.JID, &c.Name, &isGroup, &c.LastMessage, &c.LastMessageType, &c.LastMessageAt, &c.LastSenderName, &fromMe, &c.Unread, &pinned, &archived); err == nil {
					c.IsGroup = isGroup != 0
					c.LastFromMe = fromMe != 0
					c.Pinned = pinned != 0
					c.Archived = archived != 0
					if skipChat(c.JID) {
						continue
					}
					if c.LastMessageType == "protocol" {
						c.LastMessage, c.LastMessageType, c.LastMessageAt, c.LastSenderName, c.LastFromMe = "", "", "", "", false
					}
					cc := c
					chatMap[c.JID] = &cc
				}
			}
			rows.Close()
		}

		// Pesan masuk terbaru per chat dari inbox_messages.
		rows, err = m.db.Query(`SELECT i.chat, i.sender, i.push_name, i.timestamp, i.is_from_me, i.message_type, i.text, i.caption, i.filename
FROM inbox_messages i
JOIN (SELECT chat, MAX(seq) AS mx FROM inbox_messages WHERE message_type != 'protocol' GROUP BY chat) t ON i.seq = t.mx`)
		if err == nil {
			for rows.Next() {
				var chat, sender, pushName, ts, mtype, text, caption, filename string
				var fromMe int
				if err := rows.Scan(&chat, &sender, &pushName, &ts, &fromMe, &mtype, &text, &caption, &filename); err != nil || chat == "" || skipChat(chat) {
					continue
				}
				c := get(chat)
				if parseChatTime(ts).After(parseChatTime(c.LastMessageAt)) {
					c.LastMessage = chatMessagePreview(mtype, text, caption, filename)
					c.LastMessageType = mtype
					c.LastMessageAt = ts
					c.LastFromMe = fromMe != 0
					c.LastSenderName = pushName
				}
			}
			rows.Close()
		}

		// Pesan keluar terbaru per chat dari tabel messages.
		rows, err = m.db.Query(`SELECT m.to_jid, m.type, m.content, m.status, COALESCE(NULLIF(m.sent_at, ''), m.created_at)
FROM messages m
JOIN (SELECT to_jid, MAX(seq) AS mx FROM messages WHERE to_jid != '' GROUP BY to_jid) t ON m.seq = t.mx`)
		if err == nil {
			for rows.Next() {
				var jid, mtype, content, status, ts string
				if err := rows.Scan(&jid, &mtype, &content, &status, &ts); err != nil || jid == "" || skipChat(jid) {
					continue
				}
				c := get(jid)
				if parseChatTime(ts).After(parseChatTime(c.LastMessageAt)) {
					c.LastMessage = chatMessagePreview(mtype, content, "", "")
					c.LastMessageType = mtype
					c.LastMessageAt = ts
					c.LastFromMe = true
					c.LastSenderName = ""
				}
			}
			rows.Close()
		}
	}

	// Gabungkan daftar grup yang diikuti (walau belum ada pesan tersimpan).
	groups := m.joinedGroupsCached(ctx)
	for _, g := range groups {
		c := get(g.JID)
		c.IsGroup = true
		if g.Name != "" {
			c.Name = g.Name
		}
	}

	names := m.contactNames(ctx)
	if m.db != nil {
		// Push name terakhir yang diketahui untuk tiap chat pribadi.
		rows, err := m.db.Query(`SELECT chat, push_name FROM inbox_messages WHERE chat != '' AND push_name != '' ORDER BY seq DESC LIMIT 500`)
		if err == nil {
			for rows.Next() {
				var chat, pushName string
				if err := rows.Scan(&chat, &pushName); err == nil {
					if _, exists := names[chat]; !exists && pushName != "" {
						names[chat] = pushName
					}
				}
			}
			rows.Close()
		}
	}

	out := make([]ChatSummary, 0, len(chatMap))
	for _, c := range chatMap {
		if skipChat(c.JID) {
			continue
		}
		if c.Name == "" {
			if n := names[c.JID]; n != "" {
				c.Name = n
			} else if n := names[jidDisplayName(c.JID)]; n != "" {
				c.Name = n
			}
		}
		if c.Name == "" {
			c.Name = jidDisplayName(c.JID)
		}
		out = append(out, *c)
	}

	kw := strings.ToLower(strings.TrimSpace(q))
	filtered := out[:0]
	for _, c := range out {
		if kw != "" {
			hay := strings.ToLower(c.Name + " " + c.JID + " " + c.LastMessage)
			if !strings.Contains(hay, kw) {
				continue
			}
		}
		filtered = append(filtered, c)
	}
	out = filtered

	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		ta, tb := parseChatTime(a.LastMessageAt), parseChatTime(b.LastMessageAt)
		if !ta.Equal(tb) {
			if ta.IsZero() {
				return false
			}
			if tb.IsZero() {
				return true
			}
			return ta.After(tb)
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetChatMessages mengembalikan pesan terbaru sebuah chat, urut lama ke baru.
func (m *Manager) GetChatMessages(ctx context.Context, chatJID string, limit int) ([]ChatMessage, error) {
	chatJID = strings.TrimSpace(chatJID)
	if chatJID == "" {
		return nil, errors.New("chat wajib diisi")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 300 {
		limit = 300
	}
	if m.db == nil {
		return []ChatMessage{}, nil
	}
	isGroup := strings.HasSuffix(chatJID, "@g.us")
	names := m.contactNames(ctx)

	msgs := make([]ChatMessage, 0, limit)
	seen := map[string]bool{}
	rows, err := m.db.Query(`SELECT seq, message_id, chat, sender, push_name, timestamp, is_from_me, message_type, text, caption, filename, mime_type
FROM inbox_messages WHERE chat = ? AND message_type != 'protocol' ORDER BY seq DESC LIMIT ?`, chatJID, limit)
	if err == nil {
		for rows.Next() {
			var msg ChatMessage
			var fromMe int
			if err := rows.Scan(&msg.Seq, &msg.ID, &msg.Chat, &msg.Sender, &msg.SenderName, &msg.Timestamp, &fromMe, &msg.Type, &msg.Text, &msg.Caption, &msg.Filename, &msg.MimeType); err != nil {
				continue
			}
			msg.FromMe = fromMe != 0
			msg.IsGroup = isGroup
			if msg.SenderName == "" {
				msg.SenderName = names[msg.Sender]
			}
			if msg.ID != "" {
				seen[msg.ID] = true
			}
			msgs = append(msgs, msg)
		}
		rows.Close()
	}

	// Gabungkan pesan keluar yang belum tercatat di inbox.
	if chatJID != "" {
		rows, err := m.db.Query(`SELECT seq, id, type, content, status, error, COALESCE(NULLIF(sent_at, ''), created_at)
FROM messages WHERE to_jid = ? ORDER BY seq DESC LIMIT ?`, chatJID, limit)
		if err == nil {
			for rows.Next() {
				var seq int64
				var id, mtype, content, status, errText, ts string
				if err := rows.Scan(&seq, &id, &mtype, &content, &status, &errText, &ts); err != nil {
					continue
				}
				if id != "" && seen[id] {
					continue
				}
				text := content
				if status == "failed" && errText != "" {
					text = content + " (gagal: " + errText + ")"
				}
				msgs = append(msgs, ChatMessage{
					Seq:       -seq,
					ID:        id,
					Chat:      chatJID,
					FromMe:    true,
					IsGroup:   isGroup,
					Type:      mtype,
					Text:      text,
					Timestamp: ts,
					Status:    status,
				})
			}
			rows.Close()
		}
	}

	sort.SliceStable(msgs, func(i, j int) bool {
		ti, tj := parseChatTime(msgs[i].Timestamp), parseChatTime(msgs[j].Timestamp)
		if !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return msgs[i].Seq < msgs[j].Seq
	})
	if len(msgs) > limit {
		msgs = msgs[len(msgs)-limit:]
	}
	for i := range msgs {
		if msgs[i].Seq < 0 {
			msgs[i].Seq = 0
		}
	}
	return msgs, nil
}

// MarkChatRead mengosongkan hitungan belum dibaca sebuah chat.
func (m *Manager) MarkChatRead(chatJID string) error {
	chatJID = strings.TrimSpace(chatJID)
	if chatJID == "" {
		return errors.New("chat wajib diisi")
	}
	if m.db == nil {
		return nil
	}
	if _, err := m.db.Exec(`UPDATE chats SET unread = 0 WHERE jid = ?`, chatJID); err != nil {
		return fmt.Errorf("gagal menandai chat dibaca: %w", err)
	}
	return nil
}

// GetChatInfo mengembalikan detail chat; untuk grup menyertakan info grup + anggota.
func (m *Manager) GetChatInfo(ctx context.Context, chatJID string) (map[string]any, error) {
	chatJID = strings.TrimSpace(chatJID)
	if chatJID == "" {
		return nil, errors.New("chat wajib diisi")
	}
	chats, _ := m.ListChats(ctx, "", 500)
	var found *ChatSummary
	for i := range chats {
		if chats[i].JID == chatJID {
			found = &chats[i]
			break
		}
	}
	if found == nil {
		if strings.HasSuffix(chatJID, "@g.us") {
			return nil, ErrChatNotFound
		}
		// Chat pribadi baru (belum ada di daftar) tetap boleh dibuka.
		found = &ChatSummary{JID: chatJID, Name: jidDisplayName(chatJID)}
	}
	names := m.contactNames(ctx)
	info := map[string]any{
		"jid":      found.JID,
		"name":     found.Name,
		"is_group": found.IsGroup,
	}
	if found.IsGroup {
		if m.client != nil && m.client.IsConnected() {
			jid, err := parseJID(chatJID)
			if err == nil {
				if g, err := m.client.GetGroupInfo(ctx, jid); err == nil {
					gm := groupInfoMap(g)
					if parts, ok := gm["participants"].([]map[string]any); ok {
						for _, p := range parts {
							pj, _ := p["jid"].(string)
							if n := names[pj]; n != "" {
								p["name"] = n
							}
						}
					}
					info["group"] = gm
					info["name"] = g.Name
				}
			}
		}
		return info, nil
	}
	user := jidDisplayName(chatJID)
	info["phone"] = user
	info["name"] = found.Name
	if n := names[chatJID]; n != "" {
		info["name"] = n
	}
	if m.client != nil && m.client.Store != nil && m.client.Store.Contacts != nil {
		if jid, err := types.ParseJID(chatJID); err == nil {
			if c, err := m.client.Store.Contacts.GetContact(ctx, jid); err == nil && c.Found {
				info["push_name"] = c.PushName
				if c.FullName != "" {
					info["name"] = c.FullName
				} else if c.FirstName != "" {
					info["name"] = c.FirstName
				}
			}
		}
	}
	return info, nil
}
