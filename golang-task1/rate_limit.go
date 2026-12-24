package main

import (
	"golang-task1/handlers"
	"net"
	"net/http"
	"sync"
	"time"
)
type TokenBucket struct {
	tokens   float64
	capacity float64
	rate     float64
	last     time.Time
	mu       sync.Mutex
}
func NewTokenBucket(capacity, rate float64) *TokenBucket {
	return &TokenBucket{tokens: capacity, capacity: capacity, rate: rate, last: time.Now()}
}
func (b *TokenBucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	b.tokens += now.Sub(b.last).Seconds() * b.rate
	b.last = now
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func recentRequests(hits []time.Time, now time.Time, window time.Duration) []time.Time {
	i := 0
	for i < len(hits) && !hits[i].After(now.Add(-window)) {
		i++
	}
	return hits[i:]
}
func slidingWindow(hits []time.Time, now time.Time, limit int, window time.Duration) ([]time.Time, bool) {
	hits = recentRequests(hits, now, window)
	if len(hits) >= limit {
		return hits, false
	}
	return append(hits, now), true
}

func rateLimit(next http.HandlerFunc) http.HandlerFunc {
	clients := make(map[string][]time.Time)
	var mu sync.Mutex
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		mu.Lock()
		now := time.Now()
		for key, hits := range clients {
			hits = recentRequests(hits, now, 10*time.Second)
			if len(hits) == 0 {
				delete(clients, key)
			} else {
				clients[key] = hits
			}
		}
		hits, allowed := slidingWindow(clients[ip], now, 5, 10*time.Second)
		clients[ip] = hits
		mu.Unlock()
		if !allowed {
			w.Header().Set("Retry-After", "10")
			handlers.Send(w, 429, false, "Too many requests", nil)
			return
		}
		next(w, r)
	}
}
