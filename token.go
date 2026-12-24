package main

import (
	"errors"
	"net/http"
	"time"
	"golang-task1/handlers"
	"github.com/golang-jwt/jwt/v5"
)
var jwtSecret []byte

//generates token
func generateToken(username string) (string, error) {
	id, err := newRefreshToken()
	if err != nil {return "", err
	}
	claims := jwt.RegisteredClaims{
		ID:       id,
		Subject:  username,
		IssuedAt: jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute),),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,claims,)
	return token.SignedString(jwtSecret)
}
// Validate jwt
func validateToken(tokenString string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString,claims,
		func(token *jwt.Token) (any, error) {
			return jwtSecret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {return nil, err}
	if !token.Valid || claims.Subject == "" {
		return nil, errors.New("Invalid token")
	}
	return claims, nil
}

func VerifyToken(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value(usernameKey).(string)
	if !ok {
		handlers.Send(w, 401, false, "Authentication required", nil)
		return
	}
	handlers.Send(w, 200, true, "Token is valid", map[string]string{"username": username})
}
