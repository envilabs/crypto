//go:build !answer

// Package exercise: HKDF and a message check, both from HMAC.
package exercise

// HKDF makes a 32-byte key from a secret, for one purpose, with no salt.
//
//	prk = HMAC-SHA-256(key = 32 zero bytes, message = secret)
//	key = HMAC-SHA-256(key = prk, message = purpose followed by the byte 1)
//
// You need hmac.New(sha256.New, key), then Write and Sum(nil).
func HKDF(secret []byte, purpose string) []byte {
	return nil // your code here
}

// CheckWebhook says whether tag is the HMAC-SHA-256 of body under key. Compare in constant time.
func CheckWebhook(key, body, tag []byte) bool {
	return true // your code here
}
