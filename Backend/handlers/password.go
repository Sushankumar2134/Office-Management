package handlers

import (
	"golang.org/x/crypto/bcrypt"
)

// Hash password before inserting into PostgreSQL
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

// Verify password during login
func CheckPassword(password string, storedPassword string) error {
	return bcrypt.CompareHashAndPassword(
		[]byte(storedPassword),
		[]byte(password),
	)
}
