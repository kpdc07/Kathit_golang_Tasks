package main

import (
	"errors"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"os"
	"strings"
)
var dbURI string
var adminUsername string
func loadConfig() error {
	err := godotenv.Load()
	if err != nil {
    	return err
}	
	//retrieve environment variables and validate
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	dbURI = os.Getenv("DB_URI")
	if len(jwtSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 bytes")
	}
	if dbURI == "" {
		return errors.New("DB_URI is missing")
	}
	adminUsername = strings.TrimSpace(os.Getenv("ADMIN_USERNAME"))
	password := os.Getenv("ADMIN_PASSWORD")
	//validate admin
	if adminUsername == "" || len(password) < 8 || len(password) > 72 {
		return errors.New("Invalid admin credentials")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// admin is created 
	users[adminUsername] = string(hash)
	return nil
}

func getRole(username string) string {
	if username == adminUsername {
		return "admin"
	}
	return "user"
}
