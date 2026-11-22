package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

func HashPassword(password string) (string, error) {
	password = trimPassword(password)
	if len(password) < 8 {
		return "", fmt.Errorf("password must be at least 8 characters")
	}
	if len(password) > 72 {
		return "", fmt.Errorf("password too long")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPassword(hash, password string) bool {
	if hash == "" || password == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func GenerateTempPassword() (string, error) {
	b := make([]byte, 9)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// 18 hex chars is easy to type from an email once.
	return hex.EncodeToString(b), nil
}

func trimPassword(password string) string {
	// Keep intentional leading/trailing spaces for passwords; only strip newlines.
	for len(password) > 0 && (password[0] == '\n' || password[0] == '\r') {
		password = password[1:]
	}
	for len(password) > 0 {
		last := password[len(password)-1]
		if last != '\n' && last != '\r' {
			break
		}
		password = password[:len(password)-1]
	}
	return password
}
