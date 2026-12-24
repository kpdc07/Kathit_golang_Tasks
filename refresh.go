package main
import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
	"golang-task1/handlers"
)
type RefreshToken struct {
	Username  string
	ExpiresAt time.Time
}
var refreshTokens = make(map[string]RefreshToken)
var refreshMutex sync.Mutex
// refresh token
func newRefreshToken() (string, error) {
	randomBytes := make([]byte, 32)
	_, err := rand.Read(randomBytes)
	if err != nil {return "", err
	}
	return hex.EncodeToString(randomBytes), nil
}
//Hashes the refresh token before storage
func hashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
// Generates and stores a refresh token.
func generateRefreshToken(username string) (string, error) {
	token, err := newRefreshToken()
	if err != nil {return "", err
	}
	refreshMutex.Lock()

	refreshTokens[hashRefreshToken(token)] = RefreshToken{
		Username:  username,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	refreshMutex.Unlock()
	return token, nil
}

// Handles requests for new access tokens.
func Refresh(w http.ResponseWriter, r *http.Request) {
	var request struct {Token string `json:"refresh_token"`}
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil || request.Token == "" {
		handlers.Send(w, 400, false, "Refresh token required", nil)
		return
	}
	tokenHash := hashRefreshToken(request.Token)
	refreshMutex.Lock()
	defer refreshMutex.Unlock()
	storedToken, exists := refreshTokens[tokenHash]
	if !exists {
		handlers.Send(w, 401, false, "Invalid refresh token", nil)
		return
	}
	if !time.Now().Before(storedToken.ExpiresAt) {
		delete(refreshTokens, tokenHash)
		handlers.Send(w, 401, false, "Refresh token expired", nil)
		return
	}
	accessToken, err := generateToken(storedToken.Username)
	if err != nil {
		handlers.Send(w, 500, false, "Token generation failed", nil)
		return
	}
	newToken, err := newRefreshToken()
	if err != nil {
		handlers.Send(w, 500, false, "Refresh token generation failed", nil)
		return
	}
	delete(refreshTokens, tokenHash)
	refreshTokens[hashRefreshToken(newToken)] = RefreshToken{
		Username:  storedToken.Username,
		ExpiresAt: storedToken.ExpiresAt,
	}
	handlers.Send(w, 200, true, "Tokens refreshed successfully",
		map[string]string{
			"access_token":  accessToken,
			"refresh_token": newToken,
		},
	)
}
