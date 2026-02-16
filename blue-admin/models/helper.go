package models

import (
	"crypto/sha512"
	"encoding/hex"
	"github.com/bushubdegefu/blue-bundle/configs"
	"golang.org/x/crypto/bcrypt"
	"math/rand"
)

const (
	charsetLen = 62
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// Pagination represents pagination parameters used in API requests.
type Pagination struct {
	Page int // Page number (starts from 1)
	Size int // Number of items per page
}

// Validate checks and adjusts the pagination values to enforce sane defaults and limits.
// Returns an error if the input is invalid (e.g., negative numbers).
func (p *Pagination) Validate() error {

	// Set default values if not provided or invalid
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.Size <= 0 {
		p.Size = 20
	}

	// Enforce maximum limit
	if p.Size > 100 {
		p.Size = 100
	}

	return nil
}

// Combine password and salt then hash them using the SHA-512
func HashFunc(password string, cfg *configs.EnvConfig) string {

	// var salt []byte
	// get salt from env variable
	salt := []byte(cfg.Get("SECRETE_SALT"))

	// Convert password string to byte slice
	var pwdByte = []byte(password)

	// Create sha-512 hasher
	var sha512 = sha512.New()

	pwdByte = append(pwdByte, salt...)

	sha512.Write(pwdByte)

	// Get the SHA-512 hashed password
	var hashedPassword = sha512.Sum(nil)

	// Convert the hashed to hex string
	var hashedPasswordHex = hex.EncodeToString(hashedPassword)
	return hashedPasswordHex
}

func GenerateRandomString(length int) (string, error) {
	result := make([]byte, length)

	for i := range length {
		index := rand.Intn(charsetLen)
		result[i] = charset[index]
	}

	return string(result), nil
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		//bcrypt.DefaultCost, // cost = 10
		4,
	)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// PasswordsMatch compares a bcrypt hash with a plaintext password
func PasswordsMatch(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)
	return err == nil
}
