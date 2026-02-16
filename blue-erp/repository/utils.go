package repository

import (
	"math/rand"
	//"github.com/bushubdegefu/blue-bundle/configs"
)

const (
	charsetLen = 62
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

func GenerateRandomString(length int) (string, error) {
	result := make([]byte, length)

	for i := range length {
		index := rand.Intn(charsetLen)
		result[i] = charset[index]
	}

	return string(result), nil
}
