package main

import (
	"context"
	"net/http"
	"strings"
	"golang-task1/handlers"
)
type contextKey string
const usernameKey contextKey = "username"
// Authentication middleware
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
        // splits header
		parts := strings.Fields(header)
		//validates header
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			handlers.Send(w, 401, false, "Token required", nil)
			return
		}
		token := parts[1]
		//validates token
		claims, err := validateToken(token)
		if err != nil {
			handlers.Send(w, 401, false,
				"Invalid or expired token", nil)
			return
		}
		usersMutex.Lock()
		_, exists := users[claims.Subject]
		usersMutex.Unlock()
		if !exists {
			handlers.Send(w, 401, false, "User not found", nil)
			return
		}
		ctx := context.WithValue(
			r.Context(),//	Existing request context
			usernameKey,//	Key under which we store the value
			claims.Subject,//	Username being stored
		)
		next(w, r.WithContext(ctx))
	}
}
// Admin authorization middleware.
func AdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username, ok := r.Context().Value(usernameKey).(string)
		if !ok {
			handlers.Send(w, 401, false,"Authentication required", nil)
			return
		}
		if getRole(username) != "admin" {
			handlers.Send(w, 403, false,"Admin access required", nil)
			return
		}
		next(w, r)
	}
}
// Admin-only endpoint.
func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	handlers.Send(w, 200, true,
		"Welcome to Admin Dashboard", nil)
}
