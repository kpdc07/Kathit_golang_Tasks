package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"golang-task1/handlers"

	"golang.org/x/crypto/bcrypt"
)
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Stores username and password key-value
var users = make(map[string]string)
var usersMutex sync.Mutex

// User registration
func Register(w http.ResponseWriter, r *http.Request) {
	var user Credentials
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {handlers.Send(w, 400, false, "Invalid JSON", nil)
		return
	}
	user.Username = strings.TrimSpace(user.Username)
	if user.Username == "" {handlers.Send(w, 400, false, "Username is required", nil)
		return
	}
	if len(user.Password) < 8 || len(user.Password) > 72 {handlers.Send(w, 400, false,"Password must contain 8 to 72 bytes", nil)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password),bcrypt.DefaultCost,)
	if err != nil {handlers.Send(w, 500, false, "Hashing failed", nil)
		return
	}
	usersMutex.Lock()
	_, exists := users[user.Username]
	if exists {
		usersMutex.Unlock()
		handlers.Send(w, 409, false,
			"Username already exists", nil)
		return
	}
	users[user.Username] = string(hash)
	usersMutex.Unlock()

	handlers.Send(w, 201, true,"User registered successfully", nil)
}
// User login.
func Login(w http.ResponseWriter, r *http.Request) {
	var user Credentials
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {handlers.Send(w, 400, false, "Invalid JSON", nil)
		return
	}
	user.Username = strings.TrimSpace(user.Username)
	if len(user.Password) > 72 {handlers.Send(w, 401, false, "Invalid username or password", nil)
		return
	}
	usersMutex.Lock()
	hash, exists := users[user.Username]
	usersMutex.Unlock()
	if !exists {handlers.Send(w, 401, false,"Invalid username or password", nil)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(user.Password),)
	if err != nil {handlers.Send(w, 401, false,"Invalid username or password", nil)
		return
	}
	accessToken, err := generateToken(user.Username)
	if err != nil {handlers.Send(w, 500, false,"Access token generation failed", nil)
		return
	}
	refreshToken, err := generateRefreshToken(user.Username)
	if err != nil {handlers.Send(w, 500, false,"Refresh token generation failed", nil)
		return
	}
	handlers.Send(w, 200, true, "Login successful",map[string]string{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		},
	)
}
