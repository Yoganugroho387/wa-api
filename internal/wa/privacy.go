// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/util/jsontime"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// GetPrivacySettings mengembalikan pengaturan privasi akun (dari cache/ambil ulang).
func (m *Manager) GetPrivacySettings(ctx context.Context, ignoreCache bool) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	ps, err := m.client.TryFetchPrivacySettings(ctx, ignoreCache)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil pengaturan privasi: %w", err)
	}
	if ps == nil {
		return map[string]any{}, nil
	}
	return privacyData(*ps), nil
}

// GetPrivacySettingsCached mengembalikan pengaturan privasi dari cache (tanpa jaringan).
func (m *Manager) GetPrivacySettingsCached() map[string]any {
	ps := m.client.GetPrivacySettings(context.Background())
	return privacyData(ps)
}

// normalizePrivacyKey mengubah alias kunci privasi ke nama kanonik.
func normalizePrivacyKey(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "group_add", "groupadd", "group", "grup", "grup_tambah", "group_add_setting":
		return "group_add"
	case "last_seen", "lastseen", "last", "terakhir_dilihat":
		return "last_seen"
	case "status":
		return "status"
	case "profile", "profile_photo", "foto_profil", "profil":
		return "profile"
	case "read_receipts", "readreceipts", "read", "centang_biru":
		return "read_receipts"
	case "call_add", "calladd", "panggilan":
		return "call_add"
	case "online":
		return "online"
	case "messages", "pesan":
		return "messages"
	case "defense":
		return "defense"
	case "stickers", "stiker":
		return "stickers"
	}
	return strings.ToLower(strings.TrimSpace(name))
}

// normalizePrivacyValue menormalkan nilai pengaturan privasi (alias Indonesia/Inggris).
func normalizePrivacyValue(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "all", "semua", "everyone", "all_":
		return "all"
	case "contacts", "kontak":
		return "contacts"
	case "contact_allowlist", "allowlist", "whitelist", "contact_whitelist":
		return "contact_allowlist"
	case "contact_blacklist", "blacklist", "daftar_hitam":
		return "contact_blacklist"
	case "match_last_seen", "matchlastseen":
		return "match_last_seen"
	case "known", "dikenal":
		return "known"
	case "none", "tidak_ada", "nobody":
		return "none"
	case "on_standard", "onstandard", "standard", "on":
		return "on_standard"
	case "off", "nonaktif":
		return "off"
	}
	return strings.ToLower(strings.TrimSpace(value))
}

// privacySettingType memetakan nama kanonik ke types.PrivacySettingType.
func privacySettingType(name string) (types.PrivacySettingType, error) {
	switch normalizePrivacyKey(name) {
	case "group_add":
		return types.PrivacySettingTypeGroupAdd, nil
	case "last_seen":
		return types.PrivacySettingTypeLastSeen, nil
	case "status":
		return types.PrivacySettingTypeStatus, nil
	case "profile":
		return types.PrivacySettingTypeProfile, nil
	case "read_receipts":
		return types.PrivacySettingTypeReadReceipts, nil
	case "call_add":
		return types.PrivacySettingTypeCallAdd, nil
	case "online":
		return types.PrivacySettingTypeOnline, nil
	case "messages":
		return types.PrivacySettingTypeMessages, nil
	case "defense":
		return types.PrivacySettingTypeDefense, nil
	case "stickers":
		return types.PrivacySettingTypeStickers, nil
	}
	return "", fmt.Errorf("pengaturan privasi tidak didukung: %s", name)
}

// SetPrivacySetting mengubah satu pengaturan privasi akun.
func (m *Manager) SetPrivacySetting(ctx context.Context, name, value string) (map[string]any, error) {
	typ, err := privacySettingType(name)
	if err != nil {
		return nil, err
	}
	val := types.PrivacySetting(normalizePrivacyValue(value))
	if val == "" {
		return nil, errors.New("value wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	updated, err := m.client.SetPrivacySetting(ctx, typ, val)
	if err != nil {
		return nil, fmt.Errorf("gagal mengubah pengaturan privasi: %w", err)
	}
	out := privacyData(updated)
	out["name"] = string(typ)
	out["value"] = string(val)
	out["updated"] = true
	return out, nil
}

// GetStatusPrivacy mengembalikan daftar pengaturan privasi status (who can see).
func (m *Manager) GetStatusPrivacy(ctx context.Context) ([]map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	list, err := m.client.GetStatusPrivacy(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil privasi status: %w", err)
	}
	out := make([]map[string]any, 0, len(list))
	for _, p := range list {
		entry := map[string]any{
			"type":       string(p.Type),
			"is_default": p.IsDefault,
			"count":      len(p.List),
		}
		if len(p.List) > 0 {
			jids := make([]string, 0, len(p.List))
			for _, j := range p.List {
				jids = append(jids, j.String())
			}
			entry["list"] = jids
		}
		out = append(out, entry)
	}
	return out, nil
}

// StatusInput adalah parameter pembuatan status WhatsApp (text + emoji + durasi).
type StatusInput struct {
	Text     string
	Emoji    string
	Duration int64 // detik (0 = default 24 jam)
}

// SetStatusMessage membuat status WhatsApp terbaru (text dan/atau emoji).
func (m *Manager) SetStatusMessage(ctx context.Context, in StatusInput) (map[string]any, error) {
	text := strings.TrimSpace(in.Text)
	emoji := strings.TrimSpace(in.Emoji)
	if text == "" && emoji == "" {
		return nil, errors.New("text atau emoji status wajib diisi")
	}
	status := types.SetStatusInput{}
	if text != "" {
		status.Text = &text
	}
	if emoji != "" {
		status.Emoji = &types.SetStatusEmoji{Content: emoji}
	}
	if in.Duration > 0 {
		status.Duration = jsontime.Seconds{Duration: time.Duration(in.Duration) * time.Second}
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetStatusMessage(ctx, status); err != nil {
		return nil, fmt.Errorf("gagal mengatur status: %w", err)
	}
	return map[string]any{
		"text":     text,
		"emoji":    emoji,
		"duration": in.Duration,
		"updated":  true,
	}, nil
}

// GetContactQRLink mengambil (atau mereset) link QR kontak akun ini.
func (m *Manager) GetContactQRLink(ctx context.Context, revoke bool) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	link, err := m.client.GetContactQRLink(ctx, revoke)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil link QR kontak: %w", err)
	}
	return map[string]any{"link": link, "revoke": revoke}, nil
}

// ResolveContactQRLink membaca link QR kontak menjadi JID tujuan.
func (m *Manager) ResolveContactQRLink(ctx context.Context, code string) (map[string]any, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, errors.New("code wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	target, err := m.client.ResolveContactQRLink(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca link QR kontak: %w", err)
	}
	out := map[string]any{
		"jid":  target.JID.String(),
		"type": target.Type,
	}
	if target.PushName != "" {
		out["push_name"] = target.PushName
	}
	return out, nil
}

// GetBusinessProfile mengambil profil bisnis untuk JID tertentu.
func (m *Manager) GetBusinessProfile(ctx context.Context, jidStr string) (map[string]any, error) {
	jid, err := parseJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	prof, err := m.client.GetBusinessProfile(ctx, jid)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil profil bisnis: %w", err)
	}
	if prof == nil {
		return map[string]any{"jid": jid.String(), "found": false}, nil
	}
	cats := make([]string, 0, len(prof.Categories))
	for _, c := range prof.Categories {
		cats = append(cats, c.Name)
	}
	out := map[string]any{
		"jid":                  prof.JID.String(),
		"found":                true,
		"address":              prof.Address,
		"email":                prof.Email,
		"categories":           cats,
		"profile_options":      prof.ProfileOptions,
		"business_hours_tz":    prof.BusinessHoursTimeZone,
		"business_hours_count": len(prof.BusinessHours),
	}
	return out, nil
}

// ResolveBusinessMessageLink membaca link wa.me/message menjadi tujuan bisnis.
func (m *Manager) ResolveBusinessMessageLink(ctx context.Context, code string) (map[string]any, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, errors.New("code wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	target, err := m.client.ResolveBusinessMessageLink(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca link bisnis: %w", err)
	}
	return map[string]any{
		"jid":            target.JID.String(),
		"push_name":      target.PushName,
		"verified_name":  target.VerifiedName,
		"is_signed":      target.IsSigned,
		"verified_level": target.VerifiedLevel,
		"message":        target.Message,
	}, nil
}

// GetOrderDetails mengambil detail pesanan dari ID pesanan dan token.
func (m *Manager) GetOrderDetails(ctx context.Context, orderID, token string) (map[string]any, error) {
	orderID = strings.TrimSpace(orderID)
	token = strings.TrimSpace(token)
	if orderID == "" {
		return nil, errors.New("order_id wajib diisi")
	}
	if token == "" {
		return nil, errors.New("token wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	details, err := m.client.GetOrderDetails(ctx, orderID, token)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail pesanan: %w", err)
	}
	if details == nil {
		return map[string]any{"order_id": orderID, "found": false}, nil
	}
	products := make([]map[string]any, 0, len(details.Products))
	for _, p := range details.Products {
		products = append(products, map[string]any{
			"id":           p.ID,
			"name":         p.Name,
			"quantity":     p.Quantity,
			"price":        p.Price,
			"currency":     p.Currency,
			"image_id":     p.ImageID,
			"image_url":    p.ImageURL,
			"variant_info": p.VariantInfo.Properties,
		})
	}
	return map[string]any{
		"id":         details.ID,
		"created_at": details.CreatedAt,
		"catalog_id": details.CatalogID,
		"price": map[string]any{
			"subtotal":     details.Price.Subtotal,
			"total":        details.Price.Total,
			"currency":     details.Price.Currency,
			"price_status": details.Price.PriceStatus,
		},
		"products": products,
	}, nil
}

// GetUserDevices mengambil daftar perangkat (device JID) milik JID pengguna.
func (m *Manager) GetUserDevices(ctx context.Context, jidStr string) (map[string]any, error) {
	jid, err := parseJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	devices, err := m.client.GetUserDevicesContext(ctx, []types.JID{jid})
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar perangkat: %w", err)
	}
	list := make([]string, 0, len(devices))
	for _, d := range devices {
		list = append(list, d.String())
	}
	return map[string]any{
		"jid":     jid.String(),
		"count":   len(list),
		"devices": list,
	}, nil
}

// GetBotList mengambil daftar bot Meta AI / bot WhatsApp yang tersedia.
func (m *Manager) GetBotList(ctx context.Context) ([]map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	bots, err := m.client.GetBotListV2(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar bot: %w", err)
	}
	out := make([]map[string]any, 0, len(bots))
	for _, b := range bots {
		out = append(out, map[string]any{
			"jid":        b.BotJID.String(),
			"persona_id": b.PersonaID,
		})
	}
	return out, nil
}

// GetBotProfiles mengambil profil detail daftar bot.
func (m *Manager) GetBotProfiles(ctx context.Context) ([]map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	bots, err := m.client.GetBotListV2(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar bot: %w", err)
	}
	if len(bots) == 0 {
		return []map[string]any{}, nil
	}
	profiles, err := m.client.GetBotProfiles(ctx, bots)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil profil bot: %w", err)
	}
	out := make([]map[string]any, 0, len(profiles))
	for _, p := range profiles {
		out = append(out, map[string]any{
			"jid":                  p.JID.String(),
			"name":                 p.Name,
			"attributes":           p.Attributes,
			"description":          p.Description,
			"category":             p.Category,
			"is_default":           p.IsDefault,
			"prompts":              p.Prompts,
			"persona_id":           p.PersonaID,
			"commands":             p.Commands,
			"commands_description": p.CommandsDescription,
		})
	}
	return out, nil
}

// GetServerPushNotificationConfig mengambil konfigurasi push notification dari server.
func (m *Manager) GetServerPushNotificationConfig(ctx context.Context) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	node, err := m.client.GetServerPushNotificationConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil konfigurasi push notification: %w", err)
	}
	if node == nil {
		return map[string]any{"found": false}, nil
	}
	return map[string]any{
		"found":   true,
		"tag":     node.Tag,
		"attrs":   node.Attrs,
		"content": fmt.Sprint(node.Content),
	}, nil
}

// PushNotificationInput adalah parameter pendaftaran push notification.
// Type: "fcm" (butuh token) atau "web" (butuh endpoint, auth, p256dh).
type PushNotificationInput struct {
	Type     string
	Token    string
	Endpoint string
	Auth     string
	P256DH   string
}

// RegisterPushNotifications mendaftarkan token/endpoint push notification (FCM/web push).
func (m *Manager) RegisterPushNotifications(ctx context.Context, in PushNotificationInput) (map[string]any, error) {
	typ := strings.ToLower(strings.TrimSpace(in.Type))
	var pc whatsmeow.PushConfig
	switch typ {
	case "fcm", "android", "firebase":
		token := strings.TrimSpace(in.Token)
		if token == "" {
			return nil, errors.New("token FCM wajib diisi")
		}
		pc = &whatsmeow.FCMPushConfig{Token: token}
	case "web", "webpush":
		if strings.TrimSpace(in.Endpoint) == "" || strings.TrimSpace(in.Auth) == "" || strings.TrimSpace(in.P256DH) == "" {
			return nil, errors.New("endpoint, auth, dan p256dh wajib diisi untuk web push")
		}
		pc = &whatsmeow.WebPushConfig{
			Endpoint: strings.TrimSpace(in.Endpoint),
			Auth:     decodePushKey(in.Auth),
			P256DH:   decodePushKey(in.P256DH),
		}
	default:
		return nil, errors.New("type push notification tidak didukung: pakai fcm atau web")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.RegisterForPushNotifications(ctx, pc); err != nil {
		return nil, fmt.Errorf("gagal mendaftarkan push notification: %w", err)
	}
	return map[string]any{"type": typ, "registered": true}, nil
}

// SetForceActiveDeliveryReceipts mengaktifkan pengiriman delivery receipt aktif.
func (m *Manager) SetForceActiveDeliveryReceipts(active bool) map[string]any {
	m.client.SetForceActiveDeliveryReceipts(active)
	return map[string]any{"force_active_delivery_receipts": active}
}

// SendProtocolReceipt mengirim receipt manual (type: delivered/read/played/sender).
func (m *Manager) SendProtocolReceipt(ctx context.Context, messageID, msgType string) (map[string]any, error) {
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return nil, errors.New("message_id wajib diisi")
	}
	rawType := strings.ToLower(strings.TrimSpace(msgType))
	typ := types.ReceiptTypeDelivered
	switch rawType {
	case "", "delivered":
		typ = types.ReceiptTypeDelivered
	case "read":
		typ = types.ReceiptTypeRead
	case "played":
		typ = types.ReceiptTypePlayed
	case "sender":
		typ = types.ReceiptTypeSender
	case "read-self", "readself":
		typ = types.ReceiptTypeReadSelf
	default:
		return nil, fmt.Errorf("type receipt tidak didukung: %s (pakai delivered/read/played/sender)", msgType)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SendProtocolMessageReceipt(ctx, types.MessageID(messageID), typ); err != nil {
		return nil, fmt.Errorf("gagal mengirim receipt: %w", err)
	}
	return map[string]any{
		"message_id": messageID,
		"type":       string(typ),
		"sent":       true,
	}, nil
}

// GetBlocklist mengambil daftar kontak yang diblokir.
func (m *Manager) GetBlocklist(ctx context.Context, dhash string) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	bl, err := m.client.GetBlocklist(ctx, strings.TrimSpace(dhash))
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar blokir: %w", err)
	}
	if bl == nil {
		return map[string]any{"dhash": dhash, "count": 0, "items": []map[string]any{}}, nil
	}
	items := make([]map[string]any, 0, len(bl.Items))
	for _, it := range bl.Items {
		item := map[string]any{
			"lid":    it.LID.String(),
			"phone":  it.PN.String(),
			"active": it.Active,
		}
		if !it.PN.IsEmpty() {
			item["jid"] = it.PN.String()
		} else {
			item["jid"] = it.LID.String()
		}
		items = append(items, item)
	}
	return map[string]any{
		"addressing_mode": string(bl.AddressingMode),
		"dhash":           bl.DHash,
		"count":           len(items),
		"items":           items,
	}, nil
}

// UpdateBlocklist memblokir / membuka blokir satu nomor.
// action: block | unblock
func (m *Manager) UpdateBlocklist(ctx context.Context, jidStr, action, dhash string) (map[string]any, error) {
	jid, err := parseJID(jidStr)
	if err != nil {
		return nil, err
	}
	var act events.BlocklistChangeAction
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "block", "blokir", "blok":
		act = events.BlocklistChangeActionBlock
	case "unblock", "buka", "buka_blokir":
		act = events.BlocklistChangeActionUnblock
	default:
		return nil, fmt.Errorf("action tidak didukung: %s (pakai block/unblock)", action)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	bl, err := m.client.UpdateBlocklist(ctx, jid, act, strings.TrimSpace(dhash))
	if err != nil {
		return nil, fmt.Errorf("gagal mengubah daftar blokir: %w", err)
	}
	out := map[string]any{
		"jid":     jid.String(),
		"action":  string(act),
		"updated": true,
	}
	if bl != nil {
		out["dhash"] = bl.DHash
		out["count"] = len(bl.Items)
	}
	return out, nil
}

// decodePushKey mendekode kunci web push (base64 bila valid, selain itu byte mentah).
func decodePushKey(s string) []byte {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if b, _, err := decodeBase64Media(s); err == nil {
		return b
	}
	return []byte(s)
}
