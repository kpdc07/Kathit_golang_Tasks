package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTokenBucket(t *testing.T) {
	b := NewTokenBucket(2, 1)
	if !b.Allow() || !b.Allow() || b.Allow() {
		t.Fatal("expected two allowed requests")
	}
	b.last = time.Now().Add(-2 * time.Second)
	if !b.Allow() {
		t.Fatal("expected refill")
	}
}
func TestSlidingWindow(t *testing.T) {
	now := time.Now()
	var hits []time.Time
	hits, _ = slidingWindow(hits, now, 1, time.Second)
	if _, ok := slidingWindow(hits, now, 1, time.Second); ok {
		t.Fatal("expected rejection")
	}
	if _, ok := slidingWindow(hits, now.Add(time.Second), 1, time.Second); !ok {
		t.Fatal("expected expired hit to be removed")
	}
}
func TestRateLimit(t *testing.T) {
	h := rateLimit(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	for i := 0; i < 6; i++ {
		r := httptest.NewRequest("GET", "/tasks", nil)
		r.RemoteAddr = "192.0.2.1:1234"
		w := httptest.NewRecorder()
		h(w, r)
		want := 200
		if i == 5 {
			want = 429
		}
		if w.Code != want {
			t.Fatalf("request %d: got %d, want %d", i, w.Code, want)
		}
	}
	r := httptest.NewRequest("GET", "/tasks", nil)
	r.RemoteAddr = "192.0.2.2:1234"
	w := httptest.NewRecorder()
	h(w, r)
	if w.Code != 200 {
		t.Fatal("different IP should be allowed")
	}
}
