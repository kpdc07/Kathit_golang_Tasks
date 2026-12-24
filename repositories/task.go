package repositories

import (
	"errors"
	"sync"
	"golang-task1/models"
)
var ErrNotFound = errors.New("Task not found")
//interface.
type TaskRepository interface {
	GetAll() ([]models.Task, error)
	GetByID(id int) (models.Task, error)
	Create(title string) (models.Task, error)
	Update(id int, title string) (models.Task, error)
	Delete(id int) error
}

type MemoryTaskRepository struct {
	mu     sync.Mutex
	tasks  []models.Task
	nextID int
}

func NewMemoryTaskRepository() *MemoryTaskRepository {
	return &MemoryTaskRepository{
		tasks:  []models.Task{{ID: 1, Title: "Learn Go"}, {ID: 2, Title: "Build API"}},
		nextID: 3,
	}
}

func (repo *MemoryTaskRepository) GetAll() ([]models.Task, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	// Return a copy so callers cannot change the repository's slice.
	result := make([]models.Task, len(repo.tasks))
	copy(result, repo.tasks)
	return result, nil
}

func (repo *MemoryTaskRepository) GetByID(id int) (models.Task, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	for _, task := range repo.tasks {
		if task.ID == id {
			return task, nil
		}
	}
	return models.Task{}, ErrNotFound
}

func (repo *MemoryTaskRepository) Create(title string) (models.Task, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	task := models.Task{ID: repo.nextID, Title: title}
	repo.nextID++
	repo.tasks = append(repo.tasks, task)
	return task, nil
}

func (repo *MemoryTaskRepository) Update(id int, title string) (models.Task, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	for i := range repo.tasks {
		if repo.tasks[i].ID == id {
			repo.tasks[i].Title = title
			return repo.tasks[i], nil
		}
	}
	return models.Task{}, ErrNotFound
}

func (repo *MemoryTaskRepository) Delete(id int) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	for i, task := range repo.tasks {
		if task.ID == id {
			repo.tasks = append(repo.tasks[:i], repo.tasks[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
