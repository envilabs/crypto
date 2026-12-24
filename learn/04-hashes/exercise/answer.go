//go:build answer

package exercise

import (
	"crypto/hmac"
	"crypto/sha256"
)

func mac(key, message []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(message)
	return h.Sum(nil)
}

// HKDF needs only one round of the second step, because SHA-256 already gives the 32 bytes we want.
func HKDF(secret []byte, purpose string) []byte {
	prk := mac(make([]byte, 32), secret)
	return mac(prk, append([]byte(purpose), 1))
}

func CheckWebhook(key, body, tag []byte) bool { return hmac.Equal(mac(key, body), tag) }
