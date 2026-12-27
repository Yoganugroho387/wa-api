// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// MediaInput adalah parameter untuk mengirim media (gambar, video, audio, dokumen).
type MediaInput struct {
	To       string
	Type     string // image | video | audio | document
	URL      string
	Base64   string // boleh berupa data URL (data:image/png;base64,....) atau base64 mentah
	Caption  string
	Filename string
	MimeType string
	Reply    *ReplyInfo
}

// mediaPayload adalah isi media yang sudah siap diunggah.
type mediaPayload struct {
	data     []byte
	mime     string
	filename string
	width    int
	height   int
}

// maxMediaSize membatasi ukuran media dari URL/base64 (32 MB).
const maxMediaSize = 32 << 20

var mimeExt = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/gif":       ".gif",
	"image/webp":      ".webp",
	"video/mp4":       ".mp4",
	"video/3gpp":      ".3gp",
	"audio/mpeg":      ".mp3",
	"audio/mp4":       ".m4a",
	"audio/aac":       ".aac",
	"audio/ogg":       ".ogg",
	"application/pdf": ".pdf",
}

// normalizeMediaType mengubah input type menjadi tipe baku.
func normalizeMediaType(t string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "image", "gambar", "foto":
		return "image", nil
	case "video":
		return "video", nil
	case "audio", "voz", "voice":
		return "audio", nil
	case "document", "doc", "dokumen", "file":
		return "document", nil
	case "":
		return "", errors.New("type wajib diisi (image/video/audio/document)")
	default:
		return "", fmt.Errorf("type tidak didukung: %s (pakai image/video/audio/document)", t)
	}
}

// decodeBase64Media mendekode base64 (mentah atau data URL) serta mengambil mime dari data URL.
func decodeBase64Media(s string) (data []byte, mimeFromDataURL string, err error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(strings.ToLower(s), "data:") {
		comma := strings.Index(s, ",")
		if comma < 0 {
			return nil, "", errors.New("data URL base64 tidak valid")
		}
		meta := s[5:comma]
		if i := strings.Index(meta, ";"); i >= 0 {
			mimeFromDataURL = strings.TrimSpace(meta[:i])
			meta = meta[i+1:]
		} else {
			mimeFromDataURL = strings.TrimSpace(meta)
		}
		if !strings.Contains(strings.ToLower(meta), "base64") {
			return nil, "", errors.New("data URL harus memakai encoding base64")
		}
		s = s[comma+1:]
	}
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, s)
	data, err = base64.StdEncoding.DecodeString(s)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(s)
		if err != nil {
			return nil, "", fmt.Errorf("base64 tidak valid: %w", err)
		}
	}
	if len(data) == 0 {
		return nil, "", errors.New("data base64 kosong")
	}
	return data, mimeFromDataURL, nil
}

// defaultMediaFilename membuat nama file default dari URL atau ekstensi mime.
func defaultMediaFilename(explicit, srcURL, mimeType string) string {
	if f := strings.TrimSpace(explicit); f != "" {
		return f
	}
	if srcURL != "" {
		if u, err := url.Parse(srcURL); err == nil {
			if base := path.Base(u.Path); base != "" && base != "." && base != "/" {
				return base
			}
		}
	}
	if ext, ok := mimeExt[strings.ToLower(strings.TrimSpace(mimeType))]; ok {
		return "file" + ext
	}
	return "file"
}

// loadMedia mengambil media dari URL atau base64 lalu mendeteksi mime (dan dimensi gambar bila perlu).
func loadMedia(ctx context.Context, srcURL, srcBase64, filename, mimeHint string, needImageDim bool) (*mediaPayload, error) {
	srcURL = strings.TrimSpace(srcURL)
	srcBase64 = strings.TrimSpace(srcBase64)
	if srcURL == "" && srcBase64 == "" {
		return nil, errors.New("url atau base64 wajib diisi")
	}
	if srcURL != "" && srcBase64 != "" {
		return nil, errors.New("pilih salah satu: url atau base64")
	}

	var (
		data    []byte
		mimeURL string
		mimeDl  string
		err     error
	)

	if srcBase64 != "" {
		data, mimeURL, err = decodeBase64Media(srcBase64)
		if err != nil {
			return nil, err
		}
	} else {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, srcURL, nil)
		if reqErr != nil {
			return nil, fmt.Errorf("url tidak valid: %w", reqErr)
		}
		res, doErr := (&http.Client{Timeout: 45 * time.Second}).Do(req)
		if doErr != nil {
			return nil, fmt.Errorf("gagal mengunduh media: %w", doErr)
		}
		defer res.Body.Close()
		if res.StatusCode >= 400 {
			return nil, fmt.Errorf("gagal mengunduh media: status %d", res.StatusCode)
		}
		data, err = io.ReadAll(io.LimitReader(res.Body, maxMediaSize+1))
		if err != nil {
			return nil, fmt.Errorf("gagal membaca media: %w", err)
		}
		if len(data) > maxMediaSize {
			return nil, fmt.Errorf("ukuran media melebihi batas %d MB", maxMediaSize>>20)
		}
		mimeDl = strings.TrimSpace(strings.Split(res.Header.Get("Content-Type"), ";")[0])
	}

	if len(data) == 0 {
		return nil, errors.New("media kosong")
	}

	mimeType := strings.TrimSpace(strings.Split(mimeHint, ";")[0])
	if mimeType == "" {
		mimeType = mimeURL
	}
	if mimeType == "" {
		mimeType = mimeDl
	}
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(data)
	}

	p := &mediaPayload{
		data:     data,
		mime:     mimeType,
		filename: defaultMediaFilename(filename, srcURL, mimeType),
	}

	if needImageDim {
		cfg, _, decErr := image.DecodeConfig(bytes.NewReader(data))
		if decErr != nil {
			return nil, fmt.Errorf("file bukan gambar yang didukung (jpg/png/gif/webp): %w", decErr)
		}
		p.width = cfg.Width
		p.height = cfg.Height
	}
	return p, nil
}

// SendMedia mengirim media (gambar, video, audio, dokumen) dari URL atau base64.
func (m *Manager) SendMedia(ctx context.Context, in MediaInput) (map[string]any, error) {
	return m.sendMedia(ctx, in, "")
}

// sendMedia adalah implementasi SendMedia dengan batchID opsional untuk riwayat bulk.
func (m *Manager) sendMedia(ctx context.Context, in MediaInput, batchID string) (map[string]any, error) {
	mediaType, err := normalizeMediaType(in.Type)
	if err != nil {
		return nil, err
	}
	jid, err := parseJID(in.To)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.URL) == "" && strings.TrimSpace(in.Base64) == "" {
		return nil, errors.New("url atau base64 wajib diisi")
	}
	if !m.client.IsConnected() {
		return nil, ErrNotLoggedIn
	}

	payload, err := loadMedia(ctx, in.URL, in.Base64, in.Filename, in.MimeType, mediaType == "image")
	if err != nil {
		return nil, err
	}

	var waType whatsmeow.MediaType
	switch mediaType {
	case "image":
		waType = whatsmeow.MediaImage
	case "video":
		waType = whatsmeow.MediaVideo
	case "audio":
		waType = whatsmeow.MediaAudio
	default:
		waType = whatsmeow.MediaDocument
	}

	uploaded, err := m.client.Upload(ctx, payload.data, waType)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunggah media: %w", err)
	}

	ci := in.Reply.contextInfo()
	caption := m.applyWatermark(in.Caption)
	msg := &waE2E.Message{}
	switch mediaType {
	case "image":
		msg.ImageMessage = &waE2E.ImageMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String(payload.mime),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(payload.data))),
			Height:        proto.Uint32(uint32(payload.height)),
			Width:         proto.Uint32(uint32(payload.width)),
			ContextInfo:   ci,
		}
	case "video":
		msg.VideoMessage = &waE2E.VideoMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String(payload.mime),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(payload.data))),
			ContextInfo:   ci,
		}
	case "audio":
		msg.AudioMessage = &waE2E.AudioMessage{
			Mimetype:      proto.String(payload.mime),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(payload.data))),
			PTT:           proto.Bool(false),
			ContextInfo:   ci,
		}
	default:
		msg.DocumentMessage = &waE2E.DocumentMessage{
			Caption:       proto.String(caption),
			Title:         proto.String(payload.filename),
			FileName:      proto.String(payload.filename),
			Mimetype:      proto.String(payload.mime),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(payload.data))),
			ContextInfo:   ci,
		}
	}

	resp, err := m.client.SendMessage(ctx, jid, msg)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim media: %w", err)
	}
	replyTo := ""
	if in.Reply != nil {
		replyTo = in.Reply.MessageID
	}
	m.recordSent(in.To, jid.String(), mediaType, caption, replyTo, batchID, string(resp.ID), resp.Timestamp)
	out := map[string]any{
		"to":        jid.String(),
		"type":      mediaType,
		"id":        resp.ID,
		"timestamp": resp.Timestamp.Format(time.RFC3339),
	}
	if mediaType == "document" {
		out["filename"] = payload.filename
	}
	if replyTo != "" {
		out["reply_to"] = replyTo
	}
	return out, nil
}

// SendImage mengirim gambar dari URL atau base64 (data URL / base64 mentah) dengan caption.
func (m *Manager) SendImage(ctx context.Context, to, imageURL, imageBase64, caption string, reply *ReplyInfo) (map[string]any, error) {
	return m.SendMedia(ctx, MediaInput{
		To:      to,
		Type:    "image",
		URL:     imageURL,
		Base64:  imageBase64,
		Caption: caption,
		Reply:   reply,
	})
}

// SendVideo mengirim video dari URL atau base64 dengan caption.
func (m *Manager) SendVideo(ctx context.Context, to, videoURL, videoBase64, caption string, reply *ReplyInfo) (map[string]any, error) {
	return m.SendMedia(ctx, MediaInput{
		To:      to,
		Type:    "video",
		URL:     videoURL,
		Base64:  videoBase64,
		Caption: caption,
		Reply:   reply,
	})
}

// SendAudio mengirim audio dari URL atau base64.
func (m *Manager) SendAudio(ctx context.Context, to, audioURL, audioBase64 string, reply *ReplyInfo) (map[string]any, error) {
	return m.SendMedia(ctx, MediaInput{
		To:     to,
		Type:   "audio",
		URL:    audioURL,
		Base64: audioBase64,
		Reply:  reply,
	})
}

// SendDocument mengirim dokumen dari URL atau base64 dengan nama file dan caption opsional.
func (m *Manager) SendDocument(ctx context.Context, to, docURL, docBase64, filename, caption string, reply *ReplyInfo) (map[string]any, error) {
	return m.SendMedia(ctx, MediaInput{
		To:       to,
		Type:     "document",
		URL:      docURL,
		Base64:   docBase64,
		Caption:  caption,
		Filename: filename,
		Reply:    reply,
	})
}
