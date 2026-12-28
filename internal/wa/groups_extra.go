// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mau.fi/whatsmeow/types"
)

// SetGroupMemberAddMode mengatur siapa yang bisa menambah anggota grup.
// mode: admin (admin_add) | all (all_member_add)
func (m *Manager) SetGroupMemberAddMode(ctx context.Context, jidStr, mode string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	var addMode types.GroupMemberAddMode
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "admin", "admin_add", "adminadd":
		addMode = types.GroupMemberAddModeAdmin
	case "all", "everyone", "all_member_add", "member", "semua":
		addMode = types.GroupMemberAddModeAllMember
	default:
		return nil, fmt.Errorf("mode tidak didukung: %s (pakai admin/all)", mode)
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetGroupMemberAddMode(ctx, jid, addMode); err != nil {
		return nil, fmt.Errorf("gagal mengubah mode tambah anggota: %w", err)
	}
	return map[string]any{
		"jid":             jid.String(),
		"member_add_mode": string(addMode),
		"updated":         true,
	}, nil
}

// SetGroupDescription mengubah deskripsi grup.
func (m *Manager) SetGroupDescription(ctx context.Context, jidStr, description string) (map[string]any, error) {
	jid, err := parseGroupJID(jidStr)
	if err != nil {
		return nil, err
	}
	description = strings.TrimSpace(description)
	if description == "" {
		return nil, errors.New("description wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.SetGroupDescription(ctx, jid, description); err != nil {
		return nil, fmt.Errorf("gagal mengubah deskripsi grup: %w", err)
	}
	return map[string]any{
		"jid":         jid.String(),
		"description": description,
		"updated":     true,
	}, nil
}

// GetGroupInfoFromLink mengambil info grup dari kode/link undangan.
func (m *Manager) GetGroupInfoFromLink(ctx context.Context, link string) (map[string]any, error) {
	code := extractInviteCode(link)
	if code == "" {
		return nil, errors.New("link undangan wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	info, err := m.client.GetGroupInfoFromLink(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil info grup dari link: %w", err)
	}
	return groupInfoMap(info), nil
}

// GetGroupInfoFromInvite mengambil info grup dari kode undangan (group invite message).
func (m *Manager) GetGroupInfoFromInvite(ctx context.Context, groupJID, inviter, code string, expiration int64) (map[string]any, error) {
	jid, err := parseGroupJID(groupJID)
	if err != nil {
		return nil, err
	}
	inviterJID, err := parseJID(inviter)
	if err != nil {
		return nil, fmt.Errorf("inviter tidak valid: %w", err)
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, errors.New("code (invite code) wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	info, err := m.client.GetGroupInfoFromInvite(ctx, jid, inviterJID, code, expiration)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil info grup dari undangan: %w", err)
	}
	return groupInfoMap(info), nil
}

// JoinGroupWithInvite bergabung ke grup memakai data undangan (group invite message).
func (m *Manager) JoinGroupWithInvite(ctx context.Context, groupJID, inviter, code string, expiration int64) (map[string]any, error) {
	jid, err := parseGroupJID(groupJID)
	if err != nil {
		return nil, err
	}
	inviterJID, err := parseJID(inviter)
	if err != nil {
		return nil, fmt.Errorf("inviter tidak valid: %w", err)
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, errors.New("code (invite code) wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.JoinGroupWithInvite(ctx, jid, inviterJID, code, expiration); err != nil {
		return nil, fmt.Errorf("gagal join grup dengan undangan: %w", err)
	}
	m.recordEvent("group_joined", "Bergabung ke grup lewat undangan: "+jid.String())
	return map[string]any{"jid": jid.String(), "joined": true}, nil
}

// GetSubGroups mengambil daftar sub-grup dari sebuah komunitas.
func (m *Manager) GetSubGroups(ctx context.Context, communityJID string) (map[string]any, error) {
	jid, err := parseGroupJID(communityJID)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	subs, err := m.client.GetSubGroups(ctx, jid)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil sub-grup: %w", err)
	}
	list := make([]map[string]any, 0, len(subs))
	for _, s := range subs {
		list = append(list, map[string]any{
			"jid":            s.JID.String(),
			"name":           s.GroupName.Name,
			"is_default_sub": s.GroupIsDefaultSub,
		})
	}
	return map[string]any{
		"jid":    jid.String(),
		"count":  len(list),
		"groups": list,
	}, nil
}

// GetLinkedGroupsParticipants mengambil daftar peserta dari semua grup yang terhubung ke komunitas.
func (m *Manager) GetLinkedGroupsParticipants(ctx context.Context, communityJID string) (map[string]any, error) {
	jid, err := parseGroupJID(communityJID)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	parts, err := m.client.GetLinkedGroupsParticipants(ctx, jid)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil peserta grup terhubung: %w", err)
	}
	list := make([]string, 0, len(parts))
	for _, p := range parts {
		list = append(list, p.String())
	}
	return map[string]any{
		"jid":          jid.String(),
		"count":        len(list),
		"participants": list,
	}, nil
}

// LinkGroup menautkan sub-grup ke komunitas induk.
func (m *Manager) LinkGroup(ctx context.Context, parentJID, childJID string) (map[string]any, error) {
	parent, err := parseGroupJID(parentJID)
	if err != nil {
		return nil, err
	}
	child, err := parseGroupJID(childJID)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.LinkGroup(ctx, parent, child); err != nil {
		return nil, fmt.Errorf("gagal menautkan grup: %w", err)
	}
	return map[string]any{
		"parent": parent.String(),
		"child":  child.String(),
		"linked": true,
	}, nil
}

// UnlinkGroup melepas sub-grup dari komunitas induk.
func (m *Manager) UnlinkGroup(ctx context.Context, parentJID, childJID string) (map[string]any, error) {
	parent, err := parseGroupJID(parentJID)
	if err != nil {
		return nil, err
	}
	child, err := parseGroupJID(childJID)
	if err != nil {
		return nil, err
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}
	if err := m.client.UnlinkGroup(ctx, parent, child); err != nil {
		return nil, fmt.Errorf("gagal melepas tautan grup: %w", err)
	}
	return map[string]any{
		"parent":   parent.String(),
		"child":    child.String(),
		"unlinked": true,
	}, nil
}

// extractInviteCode mengambil kode undangan dari link https://chat.whatsapp.com/XXXX atau kode mentah.
func extractInviteCode(link string) string {
	code := strings.TrimSpace(link)
	if code == "" {
		return ""
	}
	if i := strings.Index(code, "?"); i >= 0 {
		code = code[:i]
	}
	if i := strings.LastIndex(code, "/"); i >= 0 {
		code = code[i+1:]
	}
	return strings.TrimSpace(code)
}
