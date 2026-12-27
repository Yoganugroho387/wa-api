// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// parseGroupJID memvalidasi JID grup (...@g.us).
func parseGroupJID(input string) (types.JID, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return types.EmptyJID, errors.New("jid grup wajib diisi")
	}
	jid, err := parseJID(input)
	if err != nil {
		return types.EmptyJID, err
	}
	if jid.Server != types.GroupServer {
		return types.EmptyJID, fmt.Errorf("JID bukan grup: %s (harus berakhiran @g.us)", jid.String())
	}
	return jid, nil
}

// parseParticipants memvalidasi daftar nomor/JID peserta.
func parseParticipants(list []string) ([]types.JID, error) {
	out := make([]types.JID, 0, len(list))
	for _, p := range list {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		jid, err := parseJID(p)
		if err != nil {
			return nil, err
		}
		out = append(out, jid)
	}
	if len(out) == 0 {
		return nil, errors.New("participants wajib diisi minimal satu")
	}
	return out, nil
}

func groupInfoMap(g *types.GroupInfo) map[string]any {
	participants := make([]map[string]any, 0, len(g.Participants))
	for _, p := range g.Participants {
		participants = append(participants, map[string]any{
			"jid":            p.JID.String(),
			"phone_number":   p.PhoneNumber.String(),
			"lid":            p.LID.String(),
			"is_admin":       p.IsAdmin,
			"is_super_admin": p.IsSuperAdmin,
		})
	}
	return map[string]any{
		"jid":                    g.JID.String(),
		"name":                   g.Name,
		"topic":                  g.Topic,
		"owner":                  g.OwnerJID.String(),
		"participant_count":      g.ParticipantCount,
		"participants":           participants,
		"is_locked":              g.IsLocked,
		"is_announce":            g.IsAnnounce,
		"is_community":           g.IsParent,
		"join_approval_required": g.IsJoinApprovalRequired,
		"member_add_mode":        string(g.MemberAddMode),
	}
}

// CreateGroup membuat grup baru dan mengembalikan info grup.
func (m *Manager) CreateGroup(ctx context.Context, name string, participants []string) (map[string]any, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name wajib diisi")
	}
	if len([]rune(name)) > 25 {
		return nil, errors.New("nama grup maksimal 25 karakter")
	}
	pids, err := parseParticipants(participants)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	info, err := m.client.CreateGroup(ctx, whatsmeow.ReqCreateGroup{
		Name:         name,
		Participants: pids,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal membuat grup: %w", err)
	}
	m.recordEvent("group_created", "Grup dibuat: "+info.Name+" ("+info.JID.String()+")")
	return groupInfoMap(info), nil
}

// GetGroupInfo mengambil detail satu grup beserta daftar peserta.
func (m *Manager) GetGroupInfo(ctx context.Context, jidStr string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	info, err := m.client.GetGroupInfo(ctx, jid)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil info grup: %w", err)
	}
	return groupInfoMap(info), nil
}

// UpdateGroupParticipants menambah/mengeluarkan/mempromosikan/menurunkan peserta grup.
// action: add | remove | promote | demote
func (m *Manager) UpdateGroupParticipants(ctx context.Context, jidStr, action string, participants []string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	pids, err := parseParticipants(participants)
	if err != nil {
		return nil, err
	}
	var act whatsmeow.ParticipantChange
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "add", "tambah":
		act = whatsmeow.ParticipantChangeAdd
	case "remove", "hapus", "kick":
		act = whatsmeow.ParticipantChangeRemove
	case "promote", "admin":
		act = whatsmeow.ParticipantChangePromote
	case "demote", "unadmin":
		act = whatsmeow.ParticipantChangeDemote
	default:
		return nil, fmt.Errorf("action tidak didukung: %s (pakai add/remove/promote/demote)", action)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}

	updated, err := m.client.UpdateGroupParticipants(ctx, jid, pids, act)
	if err != nil {
		return nil, fmt.Errorf("gagal mengubah peserta grup: %w", err)
	}
	out := make([]map[string]any, 0, len(updated))
	for _, p := range updated {
		entry := map[string]any{
			"jid":   p.JID.String(),
			"error": p.Error,
		}
		out = append(out, entry)
	}
	m.recordEvent("group_participants_"+string(act), fmt.Sprintf("Grup %s: %s %d peserta", jid.String(), action, len(pids)))
	return map[string]any{
		"jid":     jid.String(),
		"action":  string(act),
		"updated": out,
	}, nil
}

// SetGroupName mengubah nama grup.
func (m *Manager) SetGroupName(ctx context.Context, jidStr, name string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetGroupName(ctx, jid, name); err != nil {
		return nil, fmt.Errorf("gagal mengubah nama grup: %w", err)
	}
	return map[string]any{"jid": jid.String(), "name": name, "updated": true}, nil
}

// SetGroupTopic mengubah deskripsi/topik grup.
func (m *Manager) SetGroupTopic(ctx context.Context, jidStr, topic string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetGroupTopic(ctx, jid, "", "", topic); err != nil {
		return nil, fmt.Errorf("gagal mengubah deskripsi grup: %w", err)
	}
	return map[string]any{"jid": jid.String(), "topic": topic, "updated": true}, nil
}

// SetGroupSettings mengubah pengaturan grup: locked dan/atau announce (opsional, pointer).
func (m *Manager) SetGroupSettings(ctx context.Context, jidStr string, locked, announce *bool) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	if locked == nil && announce == nil {
		return nil, errors.New("isi is_locked dan/atau is_announce")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	out := map[string]any{"jid": jid.String()}
	if locked != nil {
		if err := m.client.SetGroupLocked(ctx, jid, *locked); err != nil {
			return nil, fmt.Errorf("gagal mengubah kunci grup: %w", err)
		}
		out["is_locked"] = *locked
	}
	if announce != nil {
		if err := m.client.SetGroupAnnounce(ctx, jid, *announce); err != nil {
			return nil, fmt.Errorf("gagal mengubah pengaturan announce grup: %w", err)
		}
		out["is_announce"] = *announce
	}
	return out, nil
}

// SetGroupPhoto mengubah foto profil grup dari URL atau base64 (kosongkan untuk menghapus).
func (m *Manager) SetGroupPhoto(ctx context.Context, jidStr, photoURL, photoBase64 string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	var avatar []byte
	if strings.TrimSpace(photoURL) != "" || strings.TrimSpace(photoBase64) != "" {
		payload, err := loadMedia(ctx, photoURL, photoBase64, "", "", false)
		if err != nil {
			return nil, err
		}
		avatar = payload.data
	}
	id, err := m.client.SetGroupPhoto(ctx, jid, avatar)
	if err != nil {
		return nil, fmt.Errorf("gagal mengubah foto grup: %w", err)
	}
	return map[string]any{"jid": jid.String(), "picture_id": id, "updated": true}, nil
}

// GetGroupInviteLink mengambil (atau mereset) link undangan grup.
func (m *Manager) GetGroupInviteLink(ctx context.Context, jidStr string, reset bool) (map[string]any, error) {
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	link, err := m.client.GetGroupInviteLink(ctx, jid, reset)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil link undangan: %w", err)
	}
	return map[string]any{"jid": jid.String(), "invite_link": link, "reset": reset}, nil
}

// JoinGroupWithLink bergabung ke grup memakai link undangan.
func (m *Manager) JoinGroupWithLink(ctx context.Context, link string) (map[string]any, error) {
	code := strings.TrimSpace(link)
	if code == "" {
		return nil, errors.New("link undangan wajib diisi")
	}
	if i := strings.LastIndex(code, "/"); i >= 0 && !strings.Contains(code[i+1:], "?") {
		code = code[i+1:]
	}
	if i := strings.Index(code, "?"); i >= 0 {
		code = code[:i]
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	jid, err := m.client.JoinGroupWithLink(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("gagal join grup: %w", err)
	}
	m.recordEvent("group_joined", "Bergabung ke grup: "+jid.String())
	return map[string]any{"jid": jid.String(), "joined": true}, nil
}

// LeaveGroup keluar dari grup.
func (m *Manager) LeaveGroup(ctx context.Context, jidStr string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.LeaveGroup(ctx, jid); err != nil {
		return nil, fmt.Errorf("gagal keluar dari grup: %w", err)
	}
	m.recordEvent("group_left", "Keluar dari grup: "+jid.String())
	return map[string]any{"jid": jid.String(), "left": true}, nil
}

// GetGroupRequests mengambil daftar permintaan join grup (menunggu persetujuan admin).
func (m *Manager) GetGroupRequests(ctx context.Context, jidStr string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	reqs, err := m.client.GetGroupRequestParticipants(ctx, jid)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil permintaan join grup: %w", err)
	}
	list := make([]map[string]any, 0, len(reqs))
	for _, r := range reqs {
		list = append(list, map[string]any{
			"jid":          r.JID.String(),
			"requested_at": r.RequestedAt.Format(time.RFC3339),
		})
	}
	return map[string]any{
		"jid":      jid.String(),
		"count":    len(list),
		"requests": list,
	}, nil
}

// UpdateGroupRequests menyetujui (approve) atau menolak (reject) permintaan join grup.
// action: approve | reject
func (m *Manager) UpdateGroupRequests(ctx context.Context, jidStr, action string, participants []string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	pids, err := parseParticipants(participants)
	if err != nil {
		return nil, err
	}
	var act whatsmeow.ParticipantRequestChange
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "approve", "setuju", "terima":
		act = whatsmeow.ParticipantChangeApprove
	case "reject", "tolak":
		act = whatsmeow.ParticipantChangeReject
	default:
		return nil, fmt.Errorf("action tidak didukung: %s (pakai approve/reject)", action)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	updated, err := m.client.UpdateGroupRequestParticipants(ctx, jid, pids, act)
	if err != nil {
		return nil, fmt.Errorf("gagal memproses permintaan join grup: %w", err)
	}
	out := make([]map[string]any, 0, len(updated))
	for _, p := range updated {
		out = append(out, map[string]any{
			"jid":   p.JID.String(),
			"error": p.Error,
		})
	}
	m.recordEvent("group_requests_"+string(act), fmt.Sprintf("Grup %s: %s %d peserta", jid.String(), action, len(pids)))
	return map[string]any{
		"jid":     jid.String(),
		"action":  string(act),
		"updated": out,
	}, nil
}

// SetGroupJoinApprovalMode mengaktifkan / menonaktifkan mode persetujuan join grup.
func (m *Manager) SetGroupJoinApprovalMode(ctx context.Context, jidStr string, required bool) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetGroupJoinApprovalMode(ctx, jid, required); err != nil {
		return nil, fmt.Errorf("gagal mengubah mode persetujuan join grup: %w", err)
	}
	return map[string]any{
		"jid":                    jid.String(),
		"join_approval_required": required,
		"updated":                true,
	}, nil
}
