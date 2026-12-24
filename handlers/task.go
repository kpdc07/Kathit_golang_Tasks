package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"golang-task1/models"
	"golang-task1/repositories"
	"golang-task1/services"
)

type TaskHandler struct {
	service services.TaskService
}
func NewTaskHandler(service services.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func sendError(w http.ResponseWriter, err error) {
	var invalid *services.ValidationError
	switch {
	case errors.As(err, &invalid):
		Send(w, http.StatusBadRequest, false, invalid.Error(), nil)
	case errors.Is(err, repositories.ErrNotFound):
		Send(w, http.StatusNotFound, false, "Task not found", nil)
	default:
		log.Printf("task handler error: %v", err)
		Send(w, http.StatusInternalServerError, false, "Server error", nil)
	}
}

func taskID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		sendError(w, &services.ValidationError{Message: "Invalid task ID"})
		return 0, false
	}
	return id, true
}

func taskTitle(w http.ResponseWriter, r *http.Request) (string, bool) {
	var task models.Task
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		Send(w, 400, false, "Invalid JSON", nil)
		return "", false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		Send(w, 400, false, "Invalid JSON", nil)
		return "", false
	}
	return task.Title, true
}

func (h *TaskHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.GetAll()
	if err != nil {
		sendError(w, err)
		return
	}
	Send(w, 200, true, "Tasks fetched", tasks)
}
func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	task, err := h.service.GetByID(id)
	if err != nil {
		sendError(w, err)
		return
	}
	Send(w, 200, true, "Task fetched", task)
}
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	title, ok := taskTitle(w, r)
	if !ok {
		return
	}
	task, err := h.service.Create(title)
	if err != nil {
		sendError(w, err)
		return
	}
	Send(w, 201, true, "Task created", task)
}
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	title, ok := taskTitle(w, r)
	if !ok {
		return
	}
	task, err := h.service.Update(id, title)
	if err != nil {
		sendError(w, err)
		return
	}
	Send(w, 200, true, "Task updated", task)
}
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(id); err != nil {
		sendError(w, err)
		return
	}
	Send(w, 200, true, "Task deleted", nil)
}
