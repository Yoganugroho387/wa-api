// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import (
	"sync"
	"time"
)

// rateLimiter adalah rate limiter fixed-window per kunci (IP atau API key).
type rateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	counters map[string]*rateCounter
}

type rateCounter struct {
	count   int
	resetAt time.Time
}

// newRateLimiter membuat limiter dengan batas request per menit.
// limit <= 0 berarti limiter nonaktif.
func newRateLimiter(limit int) *rateLimiter {
	return &rateLimiter{
		limit:    limit,
		window:   time.Minute,
		counters: make(map[string]*rateCounter),
	}
}

// Allow mengecek apakah request dengan kunci tertentu masih diizinkan.
// Mengembalikan allowed, sisa kuota, dan waktu reset.
func (l *rateLimiter) Allow(key string) (bool, int, time.Time) {
	if l == nil || l.limit <= 0 {
		return true, -1, time.Time{}
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	// Bersihkan entri yang sudah kedaluwarsa agar map tidak tumbuh terus.
	if len(l.counters) > 1024 {
		for k, c := range l.counters {
			if now.After(c.resetAt) {
				delete(l.counters, k)
			}
		}
	}

	c, ok := l.counters[key]
	if !ok || now.After(c.resetAt) {
		c = &rateCounter{resetAt: now.Add(l.window)}
		l.counters[key] = c
	}
	if c.count >= l.limit {
		remaining := l.limit - c.count
		if remaining < 0 {
			remaining = 0
		}
		return false, remaining, c.resetAt
	}
	c.count++
	return true, l.limit - c.count, c.resetAt
}

// Limit mengembalikan batas request per menit.
func (l *rateLimiter) Limit() int {
	if l == nil {
		return 0
	}
	return l.limit
}
