// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package wa

import (
	"sync"
	"time"
)

// Event adalah satu catatan aktivitas WhatsApp yang disimpan di buffer.
// Field Type, Text, dan Time selalu ada; field metadata lain bersifat opsional
// (omitempty) dan diisi bila tersedia.
type Event struct {
	Type string `json:"type"`
	Text string `json:"text"`
	Time string `json:"time"`

	MessageType string `json:"message_type,omitempty"`
	Chat        string `json:"chat,omitempty"`
	Sender      string `json:"sender,omitempty"`
	SenderAlt   string `json:"sender_alt,omitempty"`
	PushName    string `json:"push_name,omitempty"`
	MessageID   string `json:"message_id,omitempty"`
	IsGroup     bool   `json:"is_group,omitempty"`
	IsFromMe    bool   `json:"is_from_me,omitempty"`

	Target  string         `json:"target,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
}

// EventBuffer menyimpan sejumlah event terbaru secara thread-safe.
type EventBuffer struct {
	mu    sync.Mutex
	max   int
	items []Event
}

// NewEventBuffer membuat buffer event dengan kapasitas maksimum.
func NewEventBuffer(max int) *EventBuffer {
	if max <= 0 {
		max = 100
	}
	return &EventBuffer{max: max}
}

// Add menambahkan event baru dan mengembalikan event yang dibuat.
// Event paling lama dibuang jika buffer penuh.
func (b *EventBuffer) Add(typ, text string) Event {
	return b.AddEvent(Event{
		Type: typ,
		Text: text,
	})
}

// AddEvent menambahkan event lengkap (dengan metadata opsional) dan mengembalikan event yang disimpan.
// Waktu diisi otomatis bila kosong.
func (b *EventBuffer) AddEvent(ev Event) Event {
	if ev.Time == "" {
		ev.Time = time.Now().Format(time.RFC3339)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = append(b.items, ev)
	if len(b.items) > b.max {
		b.items = b.items[len(b.items)-b.max:]
	}
	return ev
}

// List mengembalikan salinan event terbaru (terlama -> terbaru).
func (b *EventBuffer) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Event, len(b.items))
	copy(out, b.items)
	return out
}
