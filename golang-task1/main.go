package main

import (
	"golang-task1/handlers"
	"golang-task1/repositories"
	"golang-task1/services"
	"log"
	"net/http"
)

func main() {
	if err := loadConfig(); err != nil {
		log.Fatal(err)
	}

	repo := repositories.NewMemoryTaskRepository()
	service := services.NewTaskService(repo)
	h := handlers.NewTaskHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", Register)
	mux.HandleFunc("POST /login", Login)
	mux.HandleFunc("POST /refresh", Refresh)
	mux.HandleFunc("GET /verify", authMiddleware(VerifyToken))
	mux.HandleFunc("GET /admin", authMiddleware(AdminOnly(AdminDashboard)))

	mux.HandleFunc("GET /tasks", authMiddleware(rateLimit(h.GetAll)))
	mux.HandleFunc("GET /tasks/{id}", authMiddleware(h.GetByID))
	mux.HandleFunc("POST /tasks", authMiddleware(h.Create))
	mux.HandleFunc("PUT /tasks/{id}", authMiddleware(h.Update))
	mux.HandleFunc("DELETE /tasks/{id}", authMiddleware(h.Delete))

	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /metrics", authMiddleware(AdminOnly(metrics)))
	log.Println("Server running on http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", requestLogger(mux)))
}
