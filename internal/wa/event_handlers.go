// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// recordEventFull menyimpan event lengkap (dengan metadata opsional) ke buffer
// lalu meneruskan ke webhook bila aktif.
func (m *Manager) recordEventFull(ev Event) Event {
	stored := m.events.AddEvent(ev)
	m.mu.RLock()
	d := m.webhook
	m.mu.RUnlock()
	if d != nil {
		d.Enqueue(stored)
	}
	return stored
}

// eventTime memformat waktu ke RFC3339 (string kosong bila nol).
func eventTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

// callText menyusun ringkasan teks event panggilan.
func callText(evt string, meta types.BasicCallMeta, extra string) string {
	who := meta.From.String()
	if meta.GroupJID.IsEmpty() == false {
		who += " @ " + meta.GroupJID.String()
	}
	parts := []string{evt, who}
	if meta.CallID != "" {
		parts = append(parts, "call="+meta.CallID)
	}
	if extra != "" {
		parts = append(parts, extra)
	}
	return strings.Join(parts, " ")
}

// callEventBase menyusun metadata dasar event panggilan.
func callEventBase(typ string, meta types.BasicCallMeta, remote types.CallRemoteMeta) Event {
	ev := Event{
		Type:    typ,
		Text:    callText(typ, meta, ""),
		Chat:    meta.From.String(),
		Target:  meta.GroupJID.String(),
		Payload: map[string]any{},
	}
	if meta.CallID != "" {
		ev.Payload["call_id"] = meta.CallID
	}
	if !meta.Timestamp.IsZero() {
		ev.Payload["timestamp"] = eventTime(meta.Timestamp)
		ev.Time = ev.Payload["timestamp"].(string)
	}
	if !meta.CallCreator.IsEmpty() {
		ev.Payload["call_creator"] = meta.CallCreator.String()
	}
	if !meta.CallCreatorAlt.IsEmpty() {
		ev.Payload["call_creator_alt"] = meta.CallCreatorAlt.String()
	}
	if !meta.GroupJID.IsEmpty() {
		ev.Payload["group_jid"] = meta.GroupJID.String()
	}
	if remote.RemotePlatform != "" {
		ev.Payload["remote_platform"] = remote.RemotePlatform
	}
	if remote.RemoteVersion != "" {
		ev.Payload["remote_version"] = remote.RemoteVersion
	}
	return ev
}

// onCallOffer mencatat panggilan masuk.
func (m *Manager) onCallOffer(v *events.CallOffer) {
	ev := callEventBase("call_offer", v.BasicCallMeta, v.CallRemoteMeta)
	ev.PushName = v.CallRemoteMeta.RemotePlatform
	m.recordEventFull(ev)
}

// onCallAccept mencatat panggilan diterima.
func (m *Manager) onCallAccept(v *events.CallAccept) {
	ev := callEventBase("call_accept", v.BasicCallMeta, v.CallRemoteMeta)
	m.recordEventFull(ev)
}

// onCallPreAccept mencatat panggilan pra-diterima.
func (m *Manager) onCallPreAccept(v *events.CallPreAccept) {
	ev := callEventBase("call_pre_accept", v.BasicCallMeta, v.CallRemoteMeta)
	m.recordEventFull(ev)
}

// onCallTransport mencatat transport panggilan.
func (m *Manager) onCallTransport(v *events.CallTransport) {
	ev := callEventBase("call_transport", v.BasicCallMeta, v.CallRemoteMeta)
	ev.Payload["data_tag"] = v.Data.Tag
	m.recordEventFull(ev)
}

// onCallOfferNotice mencatat notifikasi penawaran panggilan.
func (m *Manager) onCallOfferNotice(v *events.CallOfferNotice) {
	ev := callEventBase("call_offer_notice", v.BasicCallMeta, types.CallRemoteMeta{})
	ev.Payload["media"] = v.Media
	ev.Payload["call_type"] = v.Type
	ev.Text = callText("call_offer_notice", v.BasicCallMeta, v.Media)
	m.recordEventFull(ev)
}

// onCallRelayLatency mencatat latensi relay panggilan.
func (m *Manager) onCallRelayLatency(v *events.CallRelayLatency) {
	ev := callEventBase("call_relay_latency", v.BasicCallMeta, types.CallRemoteMeta{})
	m.recordEventFull(ev)
}

// onCallTerminate mencatat panggilan berakhir.
func (m *Manager) onCallTerminate(v *events.CallTerminate) {
	ev := callEventBase("call_terminate", v.BasicCallMeta, types.CallRemoteMeta{})
	ev.Payload["reason"] = v.Reason
	ev.Text = callText("call_terminate", v.BasicCallMeta, "reason="+v.Reason)
	m.recordEventFull(ev)
}

// onCallReject mencatat panggilan ditolak.
func (m *Manager) onCallReject(v *events.CallReject) {
	ev := callEventBase("call_reject", v.BasicCallMeta, types.CallRemoteMeta{})
	m.recordEventFull(ev)
}

// onUnknownCallEvent mencatat event panggilan yang tidak dikenali.
func (m *Manager) onUnknownCallEvent(v *events.UnknownCallEvent) {
	data := map[string]any{}
	if v.Node != nil {
		data["tag"] = v.Node.Tag
		data["attrs"] = v.Node.Attrs
	}
	m.recordEventFull(Event{
		Type:    "unknown_call_event",
		Text:    "unknown_call_event",
		Payload: data,
	})
}

// onFBCallEvent mencatat event panggilan Facebook (relay/Meta).
func (m *Manager) onFBCallEvent(v *events.FBCallEvent) {
	ev := Event{
		Type:   "fb_call",
		Text:   "fb_call " + v.From.String(),
		Chat:   v.From.String(),
		Target: v.Chat.String(),
		Payload: map[string]any{
			"id":         v.ID,
			"from":       v.From.String(),
			"chat":       v.Chat.String(),
			"actor":      v.Actor.String(),
			"timestamp":  eventTime(v.Timestamp),
			"call_type":  v.CallType,
			"event_type": v.EventType,
			"duration":   v.Duration.String(),
			"parent_id":  v.ParentID,
		},
	}
	if v.ServerInfoData != "" {
		ev.Payload["server_info_data"] = v.ServerInfoData
	}
	if !v.Timestamp.IsZero() {
		ev.Time = eventTime(v.Timestamp)
	}
	m.recordEventFull(ev)
}

// onPresence mencatat perubahan status online/offline pengguna.
func (m *Manager) onPresence(v *events.Presence) {
	status := "online"
	if v.Unavailable {
		status = "offline"
	}
	ev := Event{
		Type:   "presence",
		Text:   v.From.String() + " " + status,
		Chat:   v.From.String(),
		Sender: v.From.String(),
		Payload: map[string]any{
			"jid":         v.From.String(),
			"unavailable": v.Unavailable,
			"online":      !v.Unavailable,
		},
	}
	if !v.LastSeen.IsZero() {
		ev.Payload["last_seen"] = eventTime(v.LastSeen)
		ev.Text += " (last seen " + eventTime(v.LastSeen) + ")"
	}
	m.recordEventFull(ev)
}

// onChatPresence mencatat status mengetik / merekam pada chat.
func (m *Manager) onChatPresence(v *events.ChatPresence) {
	ev := Event{
		Type:      "chat_presence",
		Text:      fmt.Sprintf("%s: %s", v.Chat.String(), v.State),
		Chat:      v.Chat.String(),
		Sender:    v.Sender.String(),
		SenderAlt: v.SenderAlt.String(),
		IsGroup:   v.IsGroup,
		IsFromMe:  v.IsFromMe,
		Payload: map[string]any{
			"chat":   v.Chat.String(),
			"sender": v.Sender.String(),
			"state":  string(v.State),
		},
	}
	if v.State == types.ChatPresenceComposing && v.Media != "" {
		ev.Payload["media"] = string(v.Media)
		ev.Text += " (" + string(v.Media) + ")"
	}
	if !v.SenderAlt.IsEmpty() {
		ev.Payload["sender_alt"] = v.SenderAlt.String()
	}
	if v.IsGroup {
		ev.Payload["is_group"] = true
	}
	if v.IsFromMe {
		ev.Payload["is_from_me"] = true
	}
	m.recordEventFull(ev)
}

// onPicture mencatat perubahan foto profil.
func (m *Manager) onPicture(v *events.Picture) {
	action := "diperbarui"
	if v.Remove {
		action = "dihapus"
	}
	ev := Event{
		Type:   "picture",
		Text:   fmt.Sprintf("foto profil %s %s oleh %s", v.JID.String(), action, v.Author.String()),
		Sender: v.Author.String(),
		Target: v.JID.String(),
		Payload: map[string]any{
			"jid":        v.JID.String(),
			"author":     v.Author.String(),
			"remove":     v.Remove,
			"picture_id": v.PictureID,
			"timestamp":  eventTime(v.Timestamp),
		},
	}
	if !v.Timestamp.IsZero() {
		ev.Time = eventTime(v.Timestamp)
	}
	m.recordEventFull(ev)
}

// onUserAbout mencatat perubahan status (about) pengguna.
func (m *Manager) onUserAbout(v *events.UserAbout) {
	ev := Event{
		Type:   "user_about",
		Text:   fmt.Sprintf("status %s: %s", v.JID.String(), v.Status),
		Sender: v.JID.String(),
		Payload: map[string]any{
			"jid":       v.JID.String(),
			"status":    v.Status,
			"timestamp": eventTime(v.Timestamp),
		},
	}
	if !v.Timestamp.IsZero() {
		ev.Time = eventTime(v.Timestamp)
	}
	m.recordEventFull(ev)
}

// groupInfoData menyusun map detail GroupInfo untuk payload event.
func groupInfoData(g *types.GroupInfo) map[string]any {
	if g == nil {
		return map[string]any{}
	}
	d := map[string]any{
		"jid":                    g.JID.String(),
		"name":                   g.GroupName.Name,
		"name_set_at":            eventTime(g.GroupName.NameSetAt),
		"name_set_by":            g.GroupName.NameSetBy.String(),
		"topic":                  g.GroupTopic.Topic,
		"topic_id":               g.GroupTopic.TopicID,
		"topic_set_at":           eventTime(g.GroupTopic.TopicSetAt),
		"topic_set_by":           g.GroupTopic.TopicSetBy.String(),
		"is_locked":              g.GroupLocked.IsLocked,
		"is_announce":            g.GroupAnnounce.IsAnnounce,
		"announce_version_id":    g.GroupAnnounce.AnnounceVersionID,
		"is_ephemeral":           g.GroupEphemeral.IsEphemeral,
		"disappearing_timer":     g.GroupEphemeral.DisappearingTimer,
		"is_incognito":           g.GroupIncognito.IsIncognito,
		"is_community":           g.GroupParent.IsParent,
		"linked_parent":          g.GroupLinkedParent.LinkedParentJID.String(),
		"is_default_sub_group":   g.GroupIsDefaultSub.IsDefaultSubGroup,
		"join_approval_required": g.GroupMembershipApprovalMode.IsJoinApprovalRequired,
		"creator_country_code":   g.CreatorCountryCode,
		"participant_version_id": g.ParticipantVersionID,
		"participant_count":      g.ParticipantCount,
		"member_add_mode":        string(g.MemberAddMode),
		"suspended":              g.Suspended,
		"owner":                  g.OwnerJID.String(),
		"owner_pn":               g.OwnerPN.String(),
		"addressing_mode":        string(g.AddressingMode),
		"group_created":          eventTime(g.GroupCreated),
	}
	if g.AddressingMode == "" {
		delete(d, "addressing_mode")
	}
	return d
}

// onGroupInfo mencatat perubahan info grup.
func (m *Manager) onGroupInfo(v *events.GroupInfo) {
	changes := []string{}
	if v.Name != nil {
		changes = append(changes, "nama="+v.Name.Name)
	}
	if v.Topic != nil {
		changes = append(changes, "topik="+v.Topic.Topic)
	}
	if v.Locked != nil {
		changes = append(changes, fmt.Sprintf("terkunci=%v", v.Locked.IsLocked))
	}
	if v.Announce != nil {
		changes = append(changes, fmt.Sprintf("announce=%v", v.Announce.IsAnnounce))
	}
	if v.Ephemeral != nil {
		changes = append(changes, "ephemeral")
	}
	if v.MembershipApprovalMode != nil {
		changes = append(changes, "membership_approval")
	}
	if v.Delete != nil {
		changes = append(changes, "dihapus="+fmt.Sprint(v.Delete.Deleted))
	}
	if v.Link != nil {
		changes = append(changes, "link")
	}
	if v.Unlink != nil {
		changes = append(changes, "unlink")
	}
	if v.NewInviteLink != nil {
		changes = append(changes, "invite_link")
	}
	if len(v.Join) > 0 {
		changes = append(changes, fmt.Sprintf("join=%d", len(v.Join)))
	}
	if len(v.Leave) > 0 {
		changes = append(changes, fmt.Sprintf("leave=%d", len(v.Leave)))
	}
	if len(v.Promote) > 0 {
		changes = append(changes, fmt.Sprintf("promote=%d", len(v.Promote)))
	}
	if len(v.Demote) > 0 {
		changes = append(changes, fmt.Sprintf("demote=%d", len(v.Demote)))
	}
	if v.Suspended {
		changes = append(changes, "suspended")
	}
	if v.Unsuspended {
		changes = append(changes, "unsuspended")
	}
	if len(v.UnknownChanges) > 0 {
		changes = append(changes, "unknown_changes")
	}
	ev := Event{
		Type:   "group_info",
		Text:   fmt.Sprintf("info grup %s: %s", v.JID.String(), strings.Join(changes, ", ")),
		Chat:   v.JID.String(),
		Target: v.JID.String(),
		Payload: map[string]any{
			"jid":     v.JID.String(),
			"notify":  v.Notify,
			"changes": changes,
		},
	}
	if v.Sender != nil {
		ev.Sender = v.Sender.String()
		ev.Payload["sender"] = v.Sender.String()
	}
	if v.SenderPN != nil {
		ev.SenderAlt = v.SenderPN.String()
		ev.Payload["sender_pn"] = v.SenderPN.String()
	}
	if !v.Timestamp.IsZero() {
		ev.Payload["timestamp"] = eventTime(v.Timestamp)
		ev.Time = eventTime(v.Timestamp)
	}
	if v.Name != nil {
		ev.Payload["name"] = v.Name.Name
	}
	if v.Topic != nil {
		ev.Payload["topic"] = v.Topic.Topic
	}
	if v.JoinReason != "" {
		ev.Payload["join_reason"] = v.JoinReason
	}
	if len(v.Join) > 0 {
		ev.Payload["join"] = jidStrings(v.Join)
	}
	if len(v.Leave) > 0 {
		ev.Payload["leave"] = jidStrings(v.Leave)
	}
	if len(v.Promote) > 0 {
		ev.Payload["promote"] = jidStrings(v.Promote)
	}
	if len(v.Demote) > 0 {
		ev.Payload["demote"] = jidStrings(v.Demote)
	}
	m.recordEventFull(ev)
}

// jidStrings mengubah daftar JID menjadi daftar string.
func jidStrings(jids []types.JID) []string {
	out := make([]string, 0, len(jids))
	for _, j := range jids {
		out = append(out, j.String())
	}
	return out
}

// onJoinedGroup mencatat event bergabung ke grup.
func (m *Manager) onJoinedGroup(v *events.JoinedGroup) {
	data := groupInfoData(&v.GroupInfo)
	data["reason"] = v.Reason
	data["type"] = v.Type
	data["create_key"] = string(v.CreateKey)
	if v.Sender != nil {
		data["sender"] = v.Sender.String()
	}
	if v.SenderPN != nil {
		data["sender_pn"] = v.SenderPN.String()
	}
	data["notify"] = v.Notify
	ev := Event{
		Type:    "joined_group",
		Text:    fmt.Sprintf("bergabung ke grup %s (%s)", v.JID.String(), v.GroupInfo.Name),
		Chat:    v.JID.String(),
		Target:  v.JID.String(),
		Payload: data,
	}
	m.recordEventFull(ev)
}

// blocklistData menyusun daftar item blocklist.
func blocklistData(items []types.BlocklistItem) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if !it.PN.IsEmpty() {
			out = append(out, it.PN.String())
		} else if !it.LID.IsEmpty() {
			out = append(out, it.LID.String())
		}
	}
	return out
}

// onBlocklist mencatat sinkronisasi daftar blokir.
func (m *Manager) onBlocklist(v *events.Blocklist) {
	ev := Event{
		Type: "blocklist",
		Text: fmt.Sprintf("blocklist %s (%d item)", v.Action, len(v.Changes)),
		Payload: map[string]any{
			"action":     string(v.Action),
			"dhash":      v.DHash,
			"prev_dhash": v.PrevDHash,
			"changes":    len(v.Changes),
		},
	}
	items := make([]map[string]any, 0, len(v.Changes))
	for _, ch := range v.Changes {
		items = append(items, map[string]any{
			"jid":    ch.JID.String(),
			"action": string(ch.Action),
		})
	}
	if len(items) > 0 {
		ev.Payload["items"] = items
	}
	m.recordEventFull(ev)
}

// onBlocklistChange mencatat perubahan satu nomor di daftar blokir.
func (m *Manager) onBlocklistChange(v *events.BlocklistChange) {
	ev := Event{
		Type:   "blocklist_change",
		Text:   fmt.Sprintf("%s: %s", v.JID.String(), v.Action),
		Target: v.JID.String(),
		Payload: map[string]any{
			"jid":    v.JID.String(),
			"action": string(v.Action),
		},
	}
	m.recordEventFull(ev)
}

// privacyData menyusun map pengaturan privasi.
func privacyData(p types.PrivacySettings) map[string]any {
	return map[string]any{
		"group_add":     string(p.GroupAdd),
		"last_seen":     string(p.LastSeen),
		"status":        string(p.Status),
		"profile":       string(p.Profile),
		"read_receipts": string(p.ReadReceipts),
		"call_add":      string(p.CallAdd),
		"online":        string(p.Online),
		"messages":      string(p.Messages),
		"defense":       string(p.Defense),
		"stickers":      string(p.Stickers),
	}
}

// onPrivacySettings mencatat perubahan pengaturan privasi.
func (m *Manager) onPrivacySettings(v *events.PrivacySettings) {
	changed := []string{}
	if v.GroupAddChanged {
		changed = append(changed, "group_add")
	}
	if v.LastSeenChanged {
		changed = append(changed, "last_seen")
	}
	if v.StatusChanged {
		changed = append(changed, "status")
	}
	if v.ProfileChanged {
		changed = append(changed, "profile")
	}
	if v.ReadReceiptsChanged {
		changed = append(changed, "read_receipts")
	}
	if v.OnlineChanged {
		changed = append(changed, "online")
	}
	if v.CallAddChanged {
		changed = append(changed, "call_add")
	}
	if v.MessagesChanged {
		changed = append(changed, "messages")
	}
	if v.DefenseChanged {
		changed = append(changed, "defense")
	}
	if v.StickersChanged {
		changed = append(changed, "stickers")
	}
	data := privacyData(v.NewSettings)
	if len(changed) > 0 {
		data["changed"] = changed
	}
	m.recordEventFull(Event{
		Type:    "privacy_settings",
		Text:    "pengaturan privasi berubah: " + strings.Join(changed, ", "),
		Payload: data,
	})
}

// onIdentityChange mencatat perubahan kunci identitas pengguna.
func (m *Manager) onIdentityChange(v *events.IdentityChange) {
	m.recordEventFull(Event{
		Type:   "identity_change",
		Text:   fmt.Sprintf("identitas %s berubah (implicit=%v)", v.JID.String(), v.Implicit),
		Sender: v.JID.String(),
		Target: v.JID.String(),
		Payload: map[string]any{
			"jid":       v.JID.String(),
			"timestamp": eventTime(v.Timestamp),
			"implicit":  v.Implicit,
		},
	})
}

// onHistorySync mencatat sinkronisasi riwayat dari perangkat utama.
func (m *Manager) onHistorySync(v *events.HistorySync) {
	data := map[string]any{}
	text := "history sync"
	if v.Data != nil {
		syncType := v.Data.GetSyncType().String()
		data["sync_type"] = syncType
		data["sync_type_code"] = int32(v.Data.GetSyncType())
		data["conversations"] = len(v.Data.GetConversations())
		data["pushnames"] = len(v.Data.GetPushnames())
		data["progress"] = v.Data.GetProgress()
		data["chunk_order"] = v.Data.GetChunkOrder()
		text = fmt.Sprintf("history sync: %s (%d chat)", syncType, len(v.Data.GetConversations()))
	}
	if v.Notification != nil {
		data["direct_path"] = v.Notification.GetDirectPath()
		data["file_sha256"] = base64.StdEncoding.EncodeToString(v.Notification.GetFileSHA256())
		data["media_key"] = base64.StdEncoding.EncodeToString(v.Notification.GetMediaKey())
		data["progress"] = v.Notification.GetProgress()
		data["chunk_order"] = v.Notification.GetChunkOrder()
		if v.Notification.GetOriginalMessageID() != "" {
			data["original_message_id"] = v.Notification.GetOriginalMessageID()
		}
	}
	m.recordEventFull(Event{
		Type:    "history_sync",
		Text:    text,
		Payload: data,
	})
	if v.Data != nil {
		go m.importHistorySync(v.Data)
	}
}

// onUndecryptableMessage mencatat pesan yang gagal didekripsi.
func (m *Manager) onUndecryptableMessage(v *events.UndecryptableMessage) {
	data := map[string]any{
		"chat":              v.Info.Chat.String(),
		"sender":            v.Info.Sender.String(),
		"message_id":        v.Info.ID,
		"is_unavailable":    v.IsUnavailable,
		"unavailable_type":  string(v.UnavailableType),
		"decrypt_fail_mode": string(v.DecryptFailMode),
		"push_name":         v.Info.PushName,
		"is_group":          v.Info.IsGroup,
		"is_from_me":        v.Info.IsFromMe,
	}
	ev := Event{
		Type:      "undecryptable_message",
		Text:      fmt.Sprintf("%s: pesan tidak bisa didekripsi (unavailable=%v, type=%s, fail=%s)", v.Info.Sender.String(), v.IsUnavailable, v.UnavailableType, v.DecryptFailMode),
		Chat:      v.Info.Chat.String(),
		Sender:    v.Info.Sender.String(),
		SenderAlt: v.Info.SenderAlt.String(),
		PushName:  v.Info.PushName,
		MessageID: string(v.Info.ID),
		IsGroup:   v.Info.IsGroup,
		IsFromMe:  v.Info.IsFromMe,
		Payload:   data,
	}
	if !v.Info.Timestamp.IsZero() {
		ev.Time = eventTime(v.Info.Timestamp)
	}
	m.recordEventFull(ev)
}

// onMediaRetry mencatat notifikasi retry media dari server.
func (m *Manager) onMediaRetry(v *events.MediaRetry) {
	data := map[string]any{
		"message_id":     string(v.MessageID),
		"chat":           v.ChatID.String(),
		"sender":         v.SenderID.String(),
		"from_me":        v.FromMe,
		"timestamp":      eventTime(v.Timestamp),
		"ciphertext_len": len(v.Ciphertext),
		"iv_len":         len(v.IV),
	}
	if v.Error != nil {
		data["error_code"] = v.Error.Code
	}
	m.recordEventFull(Event{
		Type:      "media_retry",
		Text:      fmt.Sprintf("media retry untuk pesan %s", v.MessageID),
		Chat:      v.ChatID.String(),
		Sender:    v.SenderID.String(),
		MessageID: string(v.MessageID),
		IsFromMe:  v.FromMe,
		Payload:   data,
	})
}

// onNewsletterMessage mencatat pembaruan meta pesan newsletter/channel
// (dipanggil bersamaan dengan events.Message untuk pesan dari channel).
func (m *Manager) onNewsletterMessage(v *events.NewsletterMessageMeta) {
	m.recordEventFull(Event{
		Type: "newsletter_message",
		Text: fmt.Sprintf("pesan newsletter (edit_ts=%s)", eventTime(v.EditTS)),
		Payload: map[string]any{
			"edit_ts":     eventTime(v.EditTS),
			"original_ts": eventTime(v.OriginalTS),
		},
	})
}

// onNewsletterJoin mencatat bergabung ke channel/newsletter.
func (m *Manager) onNewsletterJoin(v *events.NewsletterJoin) {
	m.recordEventFull(Event{
		Type:   "newsletter_join",
		Text:   fmt.Sprintf("bergabung ke newsletter %s (%s)", v.ID.String(), v.ThreadMeta.Name.Text),
		Chat:   v.ID.String(),
		Target: v.ID.String(),
		Payload: map[string]any{
			"id":   v.ID.String(),
			"name": v.ThreadMeta.Name.Text,
			"role": newsletterRole(v),
		},
	})
}

// onNewsletterLeave mencatat keluar dari channel/newsletter.
func (m *Manager) onNewsletterLeave(v *events.NewsletterLeave) {
	m.recordEventFull(Event{
		Type:   "newsletter_leave",
		Text:   fmt.Sprintf("keluar dari newsletter %s", v.ID.String()),
		Chat:   v.ID.String(),
		Target: v.ID.String(),
		Payload: map[string]any{
			"id":   v.ID.String(),
			"role": string(v.Role),
		},
	})
}

// onNewsletterMuteChange mencatat perubahan mute newsletter.
func (m *Manager) onNewsletterMuteChange(v *events.NewsletterMuteChange) {
	m.recordEventFull(Event{
		Type:   "newsletter_mute_change",
		Text:   fmt.Sprintf("mute newsletter %s: %s", v.ID.String(), v.Mute),
		Chat:   v.ID.String(),
		Target: v.ID.String(),
		Payload: map[string]any{
			"id":   v.ID.String(),
			"mute": string(v.Mute),
		},
	})
}

// onNewsletterMilestone mencatat milestone newsletter.
func (m *Manager) onNewsletterMilestone(v *events.NewsletterMilestone) {
	m.recordEventFull(Event{
		Type:   "newsletter_milestone",
		Text:   fmt.Sprintf("newsletter %s: %s=%d", v.ID.String(), v.Type, v.Value),
		Chat:   v.ID.String(),
		Target: v.ID.String(),
		Payload: map[string]any{
			"newsletter_id":     v.ID.String(),
			"message_server_id": v.MessageServerID,
			"type":              v.Type,
			"value":             v.Value,
			"reaction_code":     v.ReactionCode,
		},
	})
}

// onNewsletterLiveUpdate mencatat pembaruan live newsletter.
func (m *Manager) onNewsletterLiveUpdate(v *events.NewsletterLiveUpdate) {
	m.recordEventFull(Event{
		Type:   "newsletter_live_update",
		Text:   fmt.Sprintf("live update newsletter %s (%d pesan)", v.JID.String(), len(v.Messages)),
		Chat:   v.JID.String(),
		Target: v.JID.String(),
		Payload: map[string]any{
			"jid":      v.JID.String(),
			"time":     eventTime(v.Time),
			"messages": len(v.Messages),
		},
	})
}

// onKeepAliveTimeout mencatat keepalive timeout.
func (m *Manager) onKeepAliveTimeout(v *events.KeepAliveTimeout) {
	m.recordEventFull(Event{
		Type: "keep_alive_timeout",
		Text: fmt.Sprintf("keep alive timeout (error=%d, terakhir sukses=%s)", v.ErrorCount, eventTime(v.LastSuccess)),
		Payload: map[string]any{
			"error_count":  v.ErrorCount,
			"last_success": eventTime(v.LastSuccess),
		},
	})
}

// onKeepAliveRestored mencatat keepalive pulih.
func (m *Manager) onKeepAliveRestored() {
	m.recordEventFull(Event{
		Type: "keep_alive_restored",
		Text: "keep alive pulih",
	})
}

// onTemporaryBan mencatat akun terkena banned sementara.
func (m *Manager) onTemporaryBan(v *events.TemporaryBan) {
	m.recordEventFull(Event{
		Type:    "temporary_ban",
		Text:    "banned sementara: " + v.String(),
		Payload: map[string]any{"code": int(v.Code), "code_label": v.String(), "expire": v.Expire.String()},
	})
}

// onConnectFailure mencatat kegagalan koneksi.
func (m *Manager) onConnectFailure(v *events.ConnectFailure) {
	text := "koneksi gagal: " + v.Reason.String()
	if v.Message != "" {
		text += " - " + v.Message
	}
	m.recordEventFull(Event{
		Type: "connect_failure",
		Text: text,
		Payload: map[string]any{
			"reason":  v.Reason.NumberString(),
			"label":   v.Reason.String(),
			"message": v.Message,
		},
	})
}

// onClientOutdated mencatat versi client terlalu lama.
func (m *Manager) onClientOutdated() {
	m.recordEventFull(Event{
		Type: "client_outdated",
		Text: "versi WhatsApp client sudah tidak didukung",
	})
}

// onStreamError mencatat stream error dari server.
func (m *Manager) onStreamError(v *events.StreamError) {
	data := map[string]any{"code": v.Code}
	if v.Raw != nil {
		data["tag"] = v.Raw.Tag
		data["attrs"] = v.Raw.Attrs
	}
	m.recordEventFull(Event{
		Type:    "stream_error",
		Text:    "stream error: " + v.Code,
		Payload: data,
	})
}

// onCATRefreshError mencatat kegagalan refresh sertifikat (CAT).
func (m *Manager) onCATRefreshError(v *events.CATRefreshError) {
	errText := ""
	if v.Error != nil {
		errText = v.Error.Error()
	}
	m.recordEventFull(Event{
		Type:    "cat_refresh_error",
		Text:    "gagal refresh sertifikat: " + errText,
		Payload: map[string]any{"error": errText},
	})
}

// onOfflineSyncPreview mencatat pratinjau sinkronisasi offline.
func (m *Manager) onOfflineSyncPreview(v *events.OfflineSyncPreview) {
	m.recordEventFull(Event{
		Type: "offline_sync_preview",
		Text: fmt.Sprintf("offline sync: total=%d pesan=%d notifikasi=%d receipt=%d appdata=%d",
			v.Total, v.Messages, v.Notifications, v.Receipts, v.AppDataChanges),
		Payload: map[string]any{
			"total":            v.Total,
			"app_data_changes": v.AppDataChanges,
			"messages":         v.Messages,
			"notifications":    v.Notifications,
			"receipts":         v.Receipts,
		},
	})
}

// onOfflineSyncCompleted mencatat sinkronisasi offline selesai.
func (m *Manager) onOfflineSyncCompleted(v *events.OfflineSyncCompleted) {
	m.recordEventFull(Event{
		Type:    "offline_sync_completed",
		Text:    fmt.Sprintf("offline sync selesai (%d event)", v.Count),
		Payload: map[string]any{"count": v.Count},
	})
}

// onManualLoginReconnect mencatat permintaan reconnect manual login.
func (m *Manager) onManualLoginReconnect() {
	m.recordEventFull(Event{
		Type: "manual_login_reconnect",
		Text: "mencoba menghubungkan ulang login",
	})
}

// onPairSuccess mencatat perangkat berhasil tertaut.
func (m *Manager) onPairSuccess(v *events.PairSuccess) {
	m.mu.Lock()
	m.pairCode = ""
	m.qrEvent = "success"
	m.qrMessage = "Perangkat berhasil ditautkan"
	m.mu.Unlock()
	// Bila alur QR aktif, consumeQR sudah mencatat event pair_success.
	if m.hasActiveQR() {
		return
	}
	m.setState("connecting", "")
	m.recordEventFull(Event{
		Type:   "pair_success",
		Text:   "perangkat tertaut: " + v.ID.String(),
		Sender: v.ID.String(),
		Payload: map[string]any{
			"id":            v.ID.String(),
			"lid":           v.LID.String(),
			"business_name": v.BusinessName,
			"platform":      v.Platform,
		},
	})
}

// hasActiveQR menunjukkan apakah alur login QR sedang berjalan.
func (m *Manager) hasActiveQR() bool {
	m.qrMu.Lock()
	defer m.qrMu.Unlock()
	return m.activeQR != nil
}

// onPairError mencatat kegagalan pairing.
func (m *Manager) onPairError(v *events.PairError) {
	errText := ""
	if v.Error != nil {
		errText = v.Error.Error()
	}
	msg := "Pairing gagal"
	if errText != "" {
		msg = "Pairing gagal: " + errText
	}
	m.setState("error", msg)
	m.recordEventFull(Event{
		Type:   "pair_error",
		Text:   "pairing gagal: " + errText,
		Sender: v.ID.String(),
		Payload: map[string]any{
			"id":            v.ID.String(),
			"lid":           v.LID.String(),
			"business_name": v.BusinessName,
			"platform":      v.Platform,
			"error":         errText,
		},
	})
}

// enqueueWebhook mengirim event ke dispatcher webhook (tanpa menambah buffer).
func (m *Manager) enqueueWebhook(ev Event) {
	if d := m.WebhookDispatcher(); d != nil {
		d.Enqueue(ev)
	}
}

// contextWithTimeout membuat context berbatas waktu untuk operasi dekripsi event.
func contextWithTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// onAppStateEvent mencatat event appstate (sinkronisasi status chat, kontak, label, dll.)
// Nama tipe event memakai awalan "appstate_".
func (m *Manager) onAppStateEvent(name, text string, chat, target string, payload map[string]any) {
	m.recordEventFull(Event{
		Type:    name,
		Text:    text,
		Chat:    chat,
		Target:  target,
		Payload: payload,
	})
}

// onAppStateContact mencatat sinkronisasi kontak dari appstate.
func (m *Manager) onAppStateContact(v *events.Contact) {
	data := map[string]any{
		"jid":            v.JID.String(),
		"timestamp":      eventTime(v.Timestamp),
		"from_full_sync": v.FromFullSync,
	}
	if v.Action != nil {
		data["full_name"] = v.Action.FullName
		data["first_name"] = v.Action.FirstName
		data["lid_jid"] = v.Action.LidJID
		data["pn_jid"] = v.Action.PnJID
	}
	m.onAppStateEvent("appstate_contact", "kontak "+v.JID.String()+" disinkronkan", "", v.JID.String(), data)
}

// onAppStatePushName mencatat perubahan push name kontak.
func (m *Manager) onAppStatePushName(v *events.PushName) {
	m.onAppStateEvent("appstate_push_name",
		fmt.Sprintf("push name %s: %q -> %q", v.JID.String(), v.OldPushName, v.NewPushName),
		"", v.JID.String(),
		map[string]any{
			"jid":           v.JID.String(),
			"jid_alt":       v.JIDAlt.String(),
			"old_push_name": v.OldPushName,
			"new_push_name": v.NewPushName,
		})
}

// onAppStateBusinessName mencatat perubahan nama bisnis kontak.
func (m *Manager) onAppStateBusinessName(v *events.BusinessName) {
	m.onAppStateEvent("appstate_business_name",
		fmt.Sprintf("nama bisnis %s: %q -> %q", v.JID.String(), v.OldBusinessName, v.NewBusinessName),
		"", v.JID.String(),
		map[string]any{
			"jid":               v.JID.String(),
			"old_business_name": v.OldBusinessName,
			"new_business_name": v.NewBusinessName,
		})
}

// onAppStatePin mencatat pin/unpin chat.
func (m *Manager) onAppStatePin(v *events.Pin) {
	pinned := false
	if v.Action != nil {
		pinned = v.Action.GetPinned()
	}
	action := "unpin"
	if pinned {
		action = "pin"
	}
	m.onAppStateEvent("appstate_pin",
		fmt.Sprintf("%s chat %s", action, v.JID.String()),
		v.JID.String(), v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"pinned":         pinned,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateStar mencatat star/unstar pesan.
func (m *Manager) onAppStateStar(v *events.Star) {
	starred := false
	if v.Action != nil {
		starred = v.Action.GetStarred()
	}
	action := "unstar"
	if starred {
		action = "star"
	}
	m.onAppStateEvent("appstate_star",
		fmt.Sprintf("%s pesan %s di %s", action, v.MessageID, v.ChatJID.String()),
		v.ChatJID.String(), v.ChatJID.String(),
		map[string]any{
			"chat_jid":       v.ChatJID.String(),
			"sender_jid":     v.SenderJID.String(),
			"is_from_me":     v.IsFromMe,
			"message_id":     v.MessageID,
			"starred":        starred,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateDeleteForMe mencatat hapus pesan untuk saya.
func (m *Manager) onAppStateDeleteForMe(v *events.DeleteForMe) {
	data := map[string]any{
		"chat_jid":       v.ChatJID.String(),
		"sender_jid":     v.SenderJID.String(),
		"is_from_me":     v.IsFromMe,
		"message_id":     v.MessageID,
		"timestamp":      eventTime(v.Timestamp),
		"from_full_sync": v.FromFullSync,
	}
	if v.Action != nil {
		data["delete_media"] = v.Action.DeleteMedia
	}
	m.onAppStateEvent("appstate_delete_for_me",
		fmt.Sprintf("hapus pesan %s untuk saya", v.MessageID),
		v.ChatJID.String(), v.ChatJID.String(), data)
}

// onAppStateMute mencatat mute/unmute chat.
func (m *Manager) onAppStateMute(v *events.Mute) {
	muted := false
	data := map[string]any{
		"jid":            v.JID.String(),
		"timestamp":      eventTime(v.Timestamp),
		"from_full_sync": v.FromFullSync,
	}
	if v.Action != nil {
		muted = v.Action.GetMuted()
		data["muted"] = muted
		data["mute_end_timestamp"] = v.Action.MuteEndTimestamp
		data["auto_muted"] = v.Action.AutoMuted
	}
	action := "unmute"
	if muted {
		action = "mute"
	}
	m.onAppStateEvent("appstate_mute", fmt.Sprintf("%s chat %s", action, v.JID.String()),
		v.JID.String(), v.JID.String(), data)
}

// onAppStateArchive mencatat archive/unarchive chat.
func (m *Manager) onAppStateArchive(v *events.Archive) {
	archived := false
	if v.Action != nil {
		archived = v.Action.GetArchived()
	}
	action := "unarchive"
	if archived {
		action = "archive"
	}
	m.onAppStateEvent("appstate_archive", fmt.Sprintf("%s chat %s", action, v.JID.String()),
		v.JID.String(), v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"archived":       archived,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateMarkChatAsRead mencatat tandai chat dibaca/belum dibaca.
func (m *Manager) onAppStateMarkChatAsRead(v *events.MarkChatAsRead) {
	read := false
	if v.Action != nil {
		read = v.Action.GetRead()
	}
	label := "belum dibaca"
	if read {
		label = "dibaca"
	}
	m.onAppStateEvent("appstate_mark_chat_as_read", fmt.Sprintf("chat %s ditandai %s", v.JID.String(), label),
		v.JID.String(), v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"read":           read,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateClearChat mencatat clear chat.
func (m *Manager) onAppStateClearChat(v *events.ClearChat) {
	m.onAppStateEvent("appstate_clear_chat", "chat "+v.JID.String()+" dibersihkan",
		v.JID.String(), v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"delete_media":   v.DeleteMedia,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateDeleteChat mencatat delete chat.
func (m *Manager) onAppStateDeleteChat(v *events.DeleteChat) {
	m.onAppStateEvent("appstate_delete_chat", "chat "+v.JID.String()+" dihapus",
		v.JID.String(), v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"delete_media":   v.DeleteMedia,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStatePushNameSetting mencatat perubahan pengaturan push name.
func (m *Manager) onAppStatePushNameSetting(v *events.PushNameSetting) {
	name := ""
	if v.Action != nil {
		name = v.Action.GetName()
	}
	m.onAppStateEvent("appstate_push_name_setting", "pengaturan push name: "+name,
		"", "",
		map[string]any{
			"name":           name,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateUnarchiveChatsSetting mencatat perubahan pengaturan unarchive chats.
func (m *Manager) onAppStateUnarchiveChatsSetting(v *events.UnarchiveChatsSetting) {
	val := false
	if v.Action != nil {
		val = v.Action.GetUnarchiveChats()
	}
	m.onAppStateEvent("appstate_unarchive_chats_setting",
		fmt.Sprintf("pengaturan unarchive chats: %v", val), "", "",
		map[string]any{
			"unarchive_chats": val,
			"timestamp":       eventTime(v.Timestamp),
			"from_full_sync":  v.FromFullSync,
		})
}

// onAppStateUserStatusMute mencatat mute/unmute status pengguna.
func (m *Manager) onAppStateUserStatusMute(v *events.UserStatusMute) {
	muted := false
	if v.Action != nil {
		muted = v.Action.GetMuted()
	}
	m.onAppStateEvent("appstate_user_status_mute",
		fmt.Sprintf("status %s mute=%v", v.JID.String(), muted),
		"", v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"muted":          muted,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateLabelEdit mencatat edit label.
func (m *Manager) onAppStateLabelEdit(v *events.LabelEdit) {
	data := map[string]any{
		"label_id":       v.LabelID,
		"timestamp":      eventTime(v.Timestamp),
		"from_full_sync": v.FromFullSync,
	}
	if v.Action != nil {
		data["name"] = v.Action.Name
		data["color"] = v.Action.Color
		data["deleted"] = v.Action.Deleted
	}
	m.onAppStateEvent("appstate_label_edit", "label "+v.LabelID+" diedit", "", "", data)
}

// onAppStateLabelAssociationChat mencatat label pada chat.
func (m *Manager) onAppStateLabelAssociationChat(v *events.LabelAssociationChat) {
	m.onAppStateEvent("appstate_label_association_chat",
		fmt.Sprintf("label %s pada chat %s", v.LabelID, v.JID.String()),
		v.JID.String(), v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"label_id":       v.LabelID,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// onAppStateLabelAssociationMessage mencatat label pada pesan.
func (m *Manager) onAppStateLabelAssociationMessage(v *events.LabelAssociationMessage) {
	m.onAppStateEvent("appstate_label_association_message",
		fmt.Sprintf("label %s pada pesan %s", v.LabelID, v.MessageID),
		v.JID.String(), v.JID.String(),
		map[string]any{
			"jid":            v.JID.String(),
			"label_id":       v.LabelID,
			"message_id":     v.MessageID,
			"timestamp":      eventTime(v.Timestamp),
			"from_full_sync": v.FromFullSync,
		})
}

// newsletterRole mengambil role viewer (kosong bila tidak ada).
func newsletterRole(v *events.NewsletterJoin) string {
	if v == nil || v.ViewerMeta == nil {
		return ""
	}
	return string(v.ViewerMeta.Role)
}

// onAppState mencatat event AppState (perubahan app state masuk).
func (m *Manager) onAppState(v *events.AppState) {
	m.onAppStateEvent("appstate",
		fmt.Sprintf("appstate berubah (%d index)", len(v.Index)),
		"", "",
		map[string]any{
			"index": v.Index,
		})
}

// onAppStateSyncComplete mencatat sinkronisasi appstate selesai.
func (m *Manager) onAppStateSyncComplete(v *events.AppStateSyncComplete) {
	m.onAppStateEvent("appstate_sync_complete",
		fmt.Sprintf("appstate %s sinkron v%d", v.Name, v.Version),
		"", "",
		map[string]any{
			"name":     string(v.Name),
			"version":  v.Version,
			"recovery": v.Recovery,
		})
}

// onAppStateSyncError mencatat kegagalan sinkronisasi appstate.
func (m *Manager) onAppStateSyncError(v *events.AppStateSyncError) {
	errText := ""
	if v.Error != nil {
		errText = v.Error.Error()
	}
	m.onAppStateEvent("appstate_sync_error",
		fmt.Sprintf("appstate %s gagal sinkron: %s", v.Name, errText),
		"", "",
		map[string]any{
			"name":      string(v.Name),
			"error":     errText,
			"full_sync": v.FullSync,
		})
}
