package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMonitor(t *testing.T) {
	stats = make(map[string]Stats)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /bad", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(400) })
	h := requestLogger(mux)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/health", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/bad", nil))
	if stats["GET /health"].Requests != 1 || stats["GET /bad"].Errors != 1 {
		t.Fatal("incorrect stats")
	}
}
