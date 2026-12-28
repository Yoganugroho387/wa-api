// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

// ParsedMessage adalah hasil parsing lengkap sebuah events.Message.
type ParsedMessage struct {
	MessageType string
	Text        string // teks/caption ringkas untuk ditampilkan
	Caption     string
	Filename    string
	MimeType    string
	MediaType   string // image | video | audio | document | sticker | ""
	IsViewOnce  bool
	IsEphemeral bool
	IsEdit      bool
	Detail      map[string]any
}

// parseIncomingMessage mengurai seluruh tipe pesan waE2E.Message yang umum menjadi
// ParsedMessage berisi tipe, teks, metadata media, dan detail terstruktur.
func parseIncomingMessage(evt *events.Message) ParsedMessage {
	return parseIncomingMessageWithVote(evt, nil)
}

// parseIncomingMessageWithVote seperti parseIncomingMessage, sekaligus
// menyertakan hasil dekripsi poll vote (bila ada).
func parseIncomingMessageWithVote(evt *events.Message, pollVote *waE2E.PollVoteMessage) ParsedMessage {
	p := ParsedMessage{}
	if evt == nil {
		p.MessageType = "unknown"
		return p
	}
	p.IsEphemeral = evt.IsEphemeral
	p.IsViewOnce = evt.IsViewOnce || evt.IsViewOnceV2 || evt.IsViewOnceV2Extension
	p.IsEdit = evt.IsEdit
	msg := evt.Message
	if msg == nil {
		p.MessageType = "unknown"
		return p
	}
	if detail := parseMessageDetailWithVote(msg, evt, pollVote); detail != nil {
		p.MessageType = stringFromMap(detail, "type")
		p.Text = stringFromMap(detail, "text")
		p.Caption = stringFromMap(detail, "caption")
		p.Filename = stringFromMap(detail, "filename")
		p.MimeType = stringFromMap(detail, "mimetype")
		p.MediaType = stringFromMap(detail, "media_type")
		p.Detail = detail
		return p
	}
	p.MessageType = "unknown"
	return p
}

func stringFromMap(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// parseMessageDetail memeriksa seluruh tipe pesan protobuf yang didukung dan
// mengembalikan map detail terstruktur (key "type" = jenis pesan utama).
func parseMessageDetail(msg *waE2E.Message, evt *events.Message) map[string]any {
	return parseMessageDetailWithVote(msg, evt, nil)
}

// parseMessageDetailWithVote seperti parseMessageDetail dengan tambahan hasil
// dekripsi poll vote.
func parseMessageDetailWithVote(msg *waE2E.Message, evt *events.Message, pollVote *waE2E.PollVoteMessage) map[string]any {
	if msg == nil {
		return nil
	}
	base := func() map[string]any { return map[string]any{} }
	withMsg := func(m map[string]any, typ string) map[string]any {
		m["type"] = typ
		return m
	}

	switch {
	case msg.GetConversation() != "":
		d := base()
		d["text"] = msg.GetConversation()
		return withMsg(d, "text")
	case msg.GetExtendedTextMessage() != nil:
		ext := msg.GetExtendedTextMessage()
		d := base()
		d["text"] = ext.GetText()
		if ext.GetTitle() != "" {
			d["title"] = ext.GetTitle()
		}
		if ext.GetDescription() != "" {
			d["description"] = ext.GetDescription()
		}
		if ext.GetMatchedText() != "" {
			d["matched_text"] = ext.GetMatchedText()
		}

		if ext.GetJPEGThumbnail() != nil {
			d["has_preview_thumbnail"] = true
		}
		return withMsg(d, "text")
	case msg.GetImageMessage() != nil:
		img := msg.GetImageMessage()
		d := base()
		d["media_type"] = "image"
		d["caption"] = img.GetCaption()
		d["text"] = img.GetCaption()
		d["mimetype"] = img.GetMimetype()
		d["width"] = img.GetWidth()
		d["height"] = img.GetHeight()
		d["file_length"] = img.GetFileLength()
		if img.GetViewOnce() {
			d["view_once"] = true
		}
		return withMsg(d, "image")
	case msg.GetVideoMessage() != nil:
		vid := msg.GetVideoMessage()
		d := base()
		d["media_type"] = "video"
		d["caption"] = vid.GetCaption()
		d["text"] = vid.GetCaption()
		d["mimetype"] = vid.GetMimetype()
		d["seconds"] = vid.GetSeconds()
		d["width"] = vid.GetWidth()
		d["height"] = vid.GetHeight()
		d["file_length"] = vid.GetFileLength()
		d["gif_playback"] = vid.GetGifPlayback()
		return withMsg(d, "video")
	case msg.GetAudioMessage() != nil:
		aud := msg.GetAudioMessage()
		d := base()
		d["media_type"] = "audio"
		d["mimetype"] = aud.GetMimetype()
		d["seconds"] = aud.GetSeconds()
		d["ptt"] = aud.GetPTT()
		d["file_length"] = aud.GetFileLength()
		d["text"] = "[audio]"
		return withMsg(d, "audio")
	case msg.GetDocumentMessage() != nil:
		doc := msg.GetDocumentMessage()
		d := base()
		d["media_type"] = "document"
		d["caption"] = doc.GetCaption()
		d["text"] = doc.GetCaption()
		d["filename"] = doc.GetFileName()
		if doc.GetTitle() != "" {
			d["title"] = doc.GetTitle()
		}
		d["mimetype"] = doc.GetMimetype()
		d["file_length"] = doc.GetFileLength()
		d["page_count"] = doc.GetPageCount()
		return withMsg(d, "document")
	case msg.GetStickerMessage() != nil:
		st := msg.GetStickerMessage()
		d := base()
		d["media_type"] = "sticker"
		d["mimetype"] = st.GetMimetype()
		d["width"] = st.GetWidth()
		d["height"] = st.GetHeight()
		d["is_animated"] = st.GetIsAnimated()
		d["is_lottie"] = st.GetIsLottie()
		d["file_length"] = st.GetFileLength()
		if st.GetAccessibilityLabel() != "" {
			d["accessibility_label"] = st.GetAccessibilityLabel()
		}
		d["text"] = "[stiker]"
		return withMsg(d, "sticker")
	case msg.GetLocationMessage() != nil:
		loc := msg.GetLocationMessage()
		d := base()
		d["latitude"] = loc.GetDegreesLatitude()
		d["longitude"] = loc.GetDegreesLongitude()
		if loc.GetName() != "" {
			d["name"] = loc.GetName()
		}
		if loc.GetAddress() != "" {
			d["address"] = loc.GetAddress()
		}
		if loc.GetURL() != "" {
			d["url"] = loc.GetURL()
		}
		if loc.GetComment() != "" {
			d["comment"] = loc.GetComment()
		}
		d["text"] = fmt.Sprintf("Lokasi: %.6f,%.6f", loc.GetDegreesLatitude(), loc.GetDegreesLongitude())
		return withMsg(d, "location")
	case msg.GetLiveLocationMessage() != nil:
		loc := msg.GetLiveLocationMessage()
		d := base()
		d["latitude"] = loc.GetDegreesLatitude()
		d["longitude"] = loc.GetDegreesLongitude()
		d["caption"] = loc.GetCaption()
		d["text"] = fmt.Sprintf("Live location: %.6f,%.6f", loc.GetDegreesLatitude(), loc.GetDegreesLongitude())
		return withMsg(d, "live_location")
	case msg.GetContactMessage() != nil:
		c := msg.GetContactMessage()
		d := base()
		d["display_name"] = c.GetDisplayName()
		d["vcard"] = c.GetVcard()
		d["text"] = "Kontak: " + c.GetDisplayName()
		return withMsg(d, "contact")
	case msg.GetContactsArrayMessage() != nil:
		ca := msg.GetContactsArrayMessage()
		d := base()
		names := make([]string, 0, len(ca.GetContacts()))
		for _, c := range ca.GetContacts() {
			names = append(names, c.GetDisplayName())
		}
		d["display_name"] = ca.GetDisplayName()
		d["count"] = len(ca.GetContacts())
		d["contacts"] = names
		d["text"] = "Kontak: " + strings.Join(names, ", ")
		return withMsg(d, "contacts")
	case msg.GetReactionMessage() != nil:
		r := msg.GetReactionMessage()
		d := base()
		d["emoji"] = r.GetText()
		d["target_id"] = r.GetKey().GetID()
		d["target_sender"] = r.GetKey().GetParticipant()
		d["text"] = "[reaction] " + r.GetText()
		return withMsg(d, "reaction")
	case msg.GetEncReactionMessage() != nil:
		// Reaksi terenkripsi: dekripsi bila client tersedia dalam evt handler (lihat handleReaction).
		d := base()
		d["encrypted"] = true
		d["text"] = "[reaction]"
		return withMsg(d, "reaction")
	case msg.GetPollCreationMessage() != nil:
		return pollDetail(msg.GetPollCreationMessage())
	case msg.GetPollCreationMessageV2() != nil:
		return pollDetail(msg.GetPollCreationMessageV2())
	case msg.GetPollCreationMessageV3() != nil:
		return pollDetail(msg.GetPollCreationMessageV3())
	case msg.GetPollUpdateMessage() != nil:
		pu := msg.GetPollUpdateMessage()
		d := base()
		d["vote"] = true
		d["target_id"] = pu.GetPollCreationMessageKey().GetID()
		d["poll_creator"] = pu.GetPollCreationMessageKey().GetParticipant()
		d["sender_timestamp_ms"] = pu.GetSenderTimestampMS()
		if meta := pu.GetMetadata(); meta != nil && len(meta.GetPollNameHash()) > 0 {
			d["poll_name_hash"] = base64.StdEncoding.EncodeToString(meta.GetPollNameHash())
		}
		if pollVote != nil {
			hashes := make([]string, 0, len(pollVote.GetSelectedOptions()))
			for _, s := range pollVote.GetSelectedOptions() {
				hashes = append(hashes, base64.StdEncoding.EncodeToString(s))
			}
			d["selected_options_hash"] = hashes
			d["decrypted"] = true
		}
		d["text"] = "[poll vote]"
		return withMsg(d, "poll")
	case msg.GetProductMessage() != nil:
		pm := msg.GetProductMessage()
		d := base()
		if pm.GetProduct() != nil {
			d["title"] = pm.GetProduct().GetTitle()
			d["description"] = pm.GetProduct().GetDescription()
			d["currency"] = pm.GetProduct().GetCurrencyCode()
			d["price"] = pm.GetProduct().GetPriceAmount1000()
			d["retailer_id"] = pm.GetProduct().GetRetailerID()
		}
		d["business_owner"] = pm.GetBusinessOwnerJID()
		d["catalog_title"] = pm.GetCatalog().GetTitle()
		d["text"] = "[product] " + pm.GetProduct().GetTitle()
		return withMsg(d, "product")
	case msg.GetOrderMessage() != nil:
		o := msg.GetOrderMessage()
		d := base()
		d["order_id"] = o.GetOrderID()
		d["item_count"] = o.GetItemCount()
		d["status"] = o.GetStatus().String()
		d["message"] = o.GetMessage()
		d["order_title"] = o.GetOrderTitle()
		d["seller_jid"] = o.GetSellerJID()
		d["total_amount_1000"] = o.GetTotalAmount1000()
		d["currency"] = o.GetTotalCurrencyCode()
		d["text"] = "[order] " + o.GetOrderTitle()
		return withMsg(d, "order")
	case msg.GetGroupInviteMessage() != nil:
		g := msg.GetGroupInviteMessage()
		d := base()
		d["group_jid"] = g.GetGroupJID()
		d["group_name"] = g.GetGroupName()
		d["invite_code"] = g.GetInviteCode()
		d["expiration"] = g.GetInviteExpiration()
		d["caption"] = g.GetCaption()
		d["text"] = "Undangan grup: " + g.GetGroupName()
		return withMsg(d, "group_invite")
	case msg.GetListMessage() != nil:
		l := msg.GetListMessage()
		d := base()
		d["title"] = l.GetTitle()
		d["description"] = l.GetDescription()
		d["button_text"] = l.GetButtonText()
		d["footer_text"] = l.GetFooterText()
		d["section_count"] = len(l.GetSections())
		d["text"] = l.GetTitle() + " " + l.GetDescription()
		return withMsg(d, "list")
	case msg.GetListResponseMessage() != nil:
		l := msg.GetListResponseMessage()
		d := base()
		d["title"] = l.GetTitle()
		d["description"] = l.GetDescription()
		d["selected_row_id"] = l.GetSingleSelectReply().GetSelectedRowID()
		d["text"] = l.GetTitle()
		return withMsg(d, "list_response")
	case msg.GetButtonsMessage() != nil:
		b := msg.GetButtonsMessage()
		d := base()
		d["content_text"] = b.GetContentText()
		d["footer_text"] = b.GetFooterText()
		d["button_count"] = len(b.GetButtons())
		d["text"] = b.GetContentText()
		return withMsg(d, "buttons")
	case msg.GetButtonsResponseMessage() != nil:
		b := msg.GetButtonsResponseMessage()
		d := base()
		d["selected_button_id"] = b.GetSelectedButtonID()
		d["selected_display_text"] = b.GetSelectedDisplayText()
		d["text"] = b.GetSelectedDisplayText()
		return withMsg(d, "buttons_response")
	case msg.GetTemplateMessage() != nil:
		t := msg.GetTemplateMessage()
		d := base()
		d["text"] = t.GetHydratedTemplate().GetHydratedContentText()
		d["template_id"] = t.GetTemplateID()
		return withMsg(d, "template")
	case msg.GetTemplateButtonReplyMessage() != nil:
		t := msg.GetTemplateButtonReplyMessage()
		d := base()
		d["selected_id"] = t.GetSelectedID()
		d["selected_display_text"] = t.GetSelectedDisplayText()
		d["text"] = t.GetSelectedDisplayText()
		return withMsg(d, "template_button_reply")
	case msg.GetInteractiveMessage() != nil:
		it := msg.GetInteractiveMessage()
		d := base()
		d["title"] = it.GetHeader().GetTitle()
		d["description"] = it.GetBody().GetText()
		d["footer_text"] = it.GetFooter().GetText()
		d["text"] = strings.TrimSpace(it.GetHeader().GetTitle() + " " + it.GetBody().GetText())
		return withMsg(d, "interactive")
	case msg.GetInteractiveResponseMessage() != nil:
		it := msg.GetInteractiveResponseMessage()
		d := base()
		d["text"] = it.GetBody().GetText()
		d["native_flow_response"] = it.GetNativeFlowResponseMessage().GetName()
		d["response_json"] = it.GetNativeFlowResponseMessage().GetParamsJSON()
		return withMsg(d, "interactive_response")
	case msg.GetAlbumMessage() != nil:
		a := msg.GetAlbumMessage()
		d := base()
		d["expected_image_count"] = a.GetExpectedImageCount()
		d["expected_video_count"] = a.GetExpectedVideoCount()
		d["text"] = "[album]"
		return withMsg(d, "album")
	case msg.GetCommentMessage() != nil:
		c := msg.GetCommentMessage()
		d := base()
		d["target_id"] = c.GetTargetMessageKey().GetID()
		if c.GetMessage() != nil {
			sub := parseMessageDetail(c.GetMessage(), nil)
			if sub != nil {
				d["text"] = stringFromMap(sub, "text")
				d["comment"] = sub
			}
		}
		return withMsg(d, "comment")
	case msg.GetEncCommentMessage() != nil:
		d := base()
		d["encrypted"] = true
		d["target_id"] = msg.GetEncCommentMessage().GetTargetMessageKey().GetID()
		d["text"] = "[comment]"
		return withMsg(d, "comment")
	case msg.GetPinInChatMessage() != nil:
		pin := msg.GetPinInChatMessage()
		d := base()
		d["target_id"] = pin.GetKey().GetID()
		d["type"] = pin.GetType().String()
		d["text"] = "[pin]"
		return withMsg(d, "pin")
	case msg.GetKeepInChatMessage() != nil:
		k := msg.GetKeepInChatMessage()
		d := base()
		d["keep_type"] = k.GetKeepType().String()
		d["timestamp_ms"] = k.GetTimestampMS()
		d["text"] = "[keep in chat]"
		return withMsg(d, "keep_in_chat")
	case msg.GetEventMessage() != nil:
		e := msg.GetEventMessage()
		d := base()
		d["name"] = e.GetName()
		d["description"] = e.GetDescription()
		d["location"] = e.GetLocation().GetName()
		d["join_link"] = e.GetJoinLink()
		d["start_time"] = e.GetStartTime()
		d["end_time"] = e.GetEndTime()
		d["is_canceled"] = e.GetIsCanceled()
		d["text"] = "Event: " + e.GetName()
		return withMsg(d, "event")
	case msg.GetProtocolMessage() != nil:
		pr := msg.GetProtocolMessage()
		d := base()
		d["protocol_type"] = pr.GetType().String()
		d["target_id"] = pr.GetKey().GetID()
		d["text"] = "[protocol] " + pr.GetType().String()
		return withMsg(d, "protocol")
	case msg.GetCall() != nil:
		d := base()
		d["text"] = "[call]"
		return withMsg(d, "call")
	case msg.GetStickerPackMessage() != nil:
		d := base()
		d["sticker_pack_id"] = msg.GetStickerPackMessage().GetStickerPackID()
		d["name"] = msg.GetStickerPackMessage().GetName()
		d["text"] = "[sticker pack] " + msg.GetStickerPackMessage().GetName()
		return withMsg(d, "sticker_pack")
	case msg.GetPlaceholderMessage() != nil:
		d := base()
		d["text"] = "[placeholder]"
		return withMsg(d, "placeholder")
	}
	// Fallback: coba beberapa tipe lain yang jarang.
	if msg.GetDeviceSentMessage() != nil {
		return parseMessageDetail(msg.GetDeviceSentMessage().GetMessage(), evt)
	}
	if msg.GetEphemeralMessage() != nil {
		return parseMessageDetail(msg.GetEphemeralMessage().GetMessage(), evt)
	}
	if msg.GetViewOnceMessage() != nil {
		return parseMessageDetail(msg.GetViewOnceMessage().GetMessage(), evt)
	}
	if msg.GetViewOnceMessageV2() != nil {
		return parseMessageDetail(msg.GetViewOnceMessageV2().GetMessage(), evt)
	}
	if msg.GetViewOnceMessageV2Extension() != nil {
		return parseMessageDetail(msg.GetViewOnceMessageV2Extension().GetMessage(), evt)
	}
	if msg.GetEditedMessage() != nil {
		return parseMessageDetail(msg.GetEditedMessage().GetMessage(), evt)
	}
	return nil
}

// pollDetail menyusun detail untuk pesan poll creation.
func pollDetail(p *waE2E.PollCreationMessage) map[string]any {
	d := map[string]any{}
	d["type"] = "poll"
	d["name"] = p.GetName()
	d["options"] = pollOptionNames(p)
	d["selectable_options_count"] = p.GetSelectableOptionsCount()
	d["text"] = "[poll] " + p.GetName()
	return d
}

// pollOptionNames mengambil daftar nama opsi dari PollCreationMessage.
func pollOptionNames(p *waE2E.PollCreationMessage) []string {
	opts := p.GetOptions()
	out := make([]string, 0, len(opts))
	for _, o := range opts {
		out = append(out, o.GetOptionName())
	}
	return out
}

// EditAttribute dari events.Message.Info.Edit (jika pesan merupakan hasil edit).
func messageTimestamp(evt *events.Message) string {
	if evt == nil || evt.Info.Timestamp.IsZero() {
		return time.Now().Format(time.RFC3339)
	}
	return evt.Info.Timestamp.Format(time.RFC3339)
}
