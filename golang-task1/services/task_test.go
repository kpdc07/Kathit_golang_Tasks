package services

import (
	"errors"
	"golang-task1/repositories"
	"testing"
)

// Q7.1 - unit test.
func TestCreate(t *testing.T) {
	s := NewTaskService(repositories.NewMemoryTaskRepository())
	task, err := s.Create("Learn testing")
	if err != nil || task.Title != "Learn testing" || task.ID != 3 {
		t.Fatalf("unexpected task: %+v, error: %v", task, err)
	}
}

// Q7.3 - table-driven test.
func TestTitles(t *testing.T) {
	tests := []struct {
		title string
		valid bool
	}{
		{"Study Go", true}, {"", false}, {"   ", false}, {"  Study  ", true},
	}
	for _, tt := range tests {
		s := NewTaskService(repositories.NewMemoryTaskRepository())
		_, err := s.Create(tt.title)
		if (err == nil) != tt.valid {
			t.Errorf("title %q: error=%v", tt.title, err)
		}
		if !tt.valid {
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Error("expected ValidationError")
			}
		}
	}
}

func TestNotFound(t *testing.T) {
	s := NewTaskService(repositories.NewMemoryTaskRepository())
	_, err := s.GetByID(999)
	if !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("expected not found, got %v", err)
	}
}
