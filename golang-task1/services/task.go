package services

import (
	"fmt"
	"golang-task1/models"
	"golang-task1/repositories"
	"strings"
)

// Q7.4: custom error type.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

type TaskService interface {
	GetAll() ([]models.Task, error)
	GetByID(id int) (models.Task, error)
	Create(title string) (models.Task, error)
	Update(id int, title string) (models.Task, error)
	Delete(id int) error
}
type Service struct{ repo repositories.TaskRepository }

func NewTaskService(repo repositories.TaskRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAll() ([]models.Task, error) { return s.repo.GetAll() }

func (s *Service) GetByID(id int) (models.Task, error) {
	task, err := s.repo.GetByID(id)
	if err != nil {
		return models.Task{}, fmt.Errorf("get task: %w", err)
	}
	return task, nil
}

func (s *Service) Create(title string) (models.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return models.Task{}, &ValidationError{"Title is required"}
	}
	return s.repo.Create(title)
}

func (s *Service) Update(id int, title string) (models.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return models.Task{}, &ValidationError{"Title is required"}
	}
	task, err := s.repo.Update(id, title)
	if err != nil {
		return models.Task{}, fmt.Errorf("update task: %w", err)
	}
	return task, nil
}

func (s *Service) Delete(id int) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return nil
}
