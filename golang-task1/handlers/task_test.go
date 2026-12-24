package handlers

import (
	"errors"
	"golang-task1/repositories"
	"golang-task1/services"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Q7.2 - HTTP tests.
func TestTaskEndpoints(t *testing.T) {
	h := NewTaskHandler(services.NewTaskService(repositories.NewMemoryTaskRepository()))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", h.GetAll)
	mux.HandleFunc("POST /tasks", h.Create)
	mux.HandleFunc("GET /tasks/{id}", h.GetByID)
	tests := []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/tasks", "", 200},
		{"POST", "/tasks", `{"title":"New task"}`, 201},
		{"POST", "/tasks", `{"title":""}`, 400},
		{"GET", "/tasks/999", "", 404},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tt.status {
			t.Errorf("%s %s: got %d, want %d", tt.method, tt.path, w.Code, tt.status)
		}
		if w.Header().Get("Content-Type") != "application/json" {
			t.Error("expected JSON")
		}
	}
}

func TestServerError(t *testing.T) {
	w := httptest.NewRecorder()
	sendError(w, errors.New("storage failure"))
	if w.Code != 500 {
		t.Errorf("expected 500, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "storage failure") {
		t.Error("internal details leaked")
	}
}
