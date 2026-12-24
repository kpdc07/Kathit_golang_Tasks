package main

import (
	"golang-task1/handlers"
	"log"
	"net/http"
	"sync"
	"time"
)

// Q6.1 - record the status code sent by the handler.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(p)
}

// Q6.2 and Q6.3 - count requests, errors and latency.
type Stats struct {
	Requests  int     `json:"requests"`
	Errors    int     `json:"errors"`
	TotalMS   float64 `json:"total_ms"`
	AverageMS float64 `json:"average_ms"`
}

var stats = make(map[string]Stats)
var statsMu sync.Mutex

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = 200
		}
		elapsed := time.Since(start)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, elapsed)

		key := r.Pattern
		if key == "" {
			key = r.Method + " unmatched"
		}
		statsMu.Lock()
		s := stats[key]
		s.Requests++
		if sw.status >= 400 {
			s.Errors++
		}
		s.TotalMS += float64(elapsed) / float64(time.Millisecond)
		s.AverageMS = s.TotalMS / float64(s.Requests)
		stats[key] = s
		statsMu.Unlock()
	})
}

func metrics(w http.ResponseWriter, r *http.Request) {
	statsMu.Lock()
	defer statsMu.Unlock()
	for endpoint, s := range stats {
		log.Printf("%s: requests=%d errors=%d average=%.2f ms", endpoint, s.Requests, s.Errors, s.AverageMS)
	}
	handlers.Send(w, 200, true, "Usage summary", stats)
}

// Q6.4 - basic service health.
func health(w http.ResponseWriter, r *http.Request) {
	handlers.Send(w, 200, true, "Service is running", map[string]string{"status": "up"})
}
