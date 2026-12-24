package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}
var tasks = []Task{
	{1, "Learn Go"},
	{2, "Build API"},
}

var nextID = 3
var mu sync.Mutex
func sendResponse(w http.ResponseWriter, status int, success bool, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{success, message, data})
}
func getTasks(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	sendResponse(w, 200, true, "Tasks fetched", tasks)
}
func createTask(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	var task Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		sendResponse(w, 400, false, "Invalid JSON", nil)
		return
	}
	if strings.TrimSpace(task.Title) == "" {
		sendResponse(w, 400, false, "Title is required", nil)
		return
	}
	task.ID = nextID
	nextID++
	tasks = append(tasks, task)
	sendResponse(w, 201, true, "Task created", task)
}
func updateTask(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		sendResponse(w, 400, false, "Invalid task ID", nil)
		return
	}
	var updated Task
	err = json.NewDecoder(r.Body).Decode(&updated)
	if err != nil {
		sendResponse(w, 400, false, "Invalid JSON", nil)
		return
	}
	if strings.TrimSpace(updated.Title) == "" {
		sendResponse(w, 400, false, "Title is required", nil)
		return
	}
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Title = updated.Title
			sendResponse(w, 200, true, "Task updated", tasks[i])
			return
		}
	}
	sendResponse(w, 404, false, "Task not found", nil)
}
func deleteTask(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		sendResponse(w, 400, false, "Invalid task ID", nil)
		return
	}
	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			sendResponse(w, 200, true, "Task deleted", nil)
			return
		}
	}
	sendResponse(w, 404, false, "Task not found", nil)
}
func getTask(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		sendResponse(w, 400, false, "Invalid task ID", nil)
		return
	}
	for _, task := range tasks {
		if task.ID == id {
			sendResponse(w, 200, true, "Task fetched", task)
			return
		}
	}
	sendResponse(w, 404, false, "Task not found", nil)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", getTasks)
	mux.HandleFunc("GET /tasks/{id}", getTask)
	mux.HandleFunc("POST /tasks", createTask)
	mux.HandleFunc("PUT /tasks/{id}", updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", deleteTask)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	fmt.Println("Server running at", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
