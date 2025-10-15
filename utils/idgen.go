package utils

import (
	"crypto/rand"
	"encoding/base64"
)

// GenerateShortCode generates a random short code of 6–8 chars.
func GenerateShortCode(length int) string {
	b := make([]byte, length)
	_, _ = rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)[:length]
}
