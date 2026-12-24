//go:build !answer

// Package exercise: AES-256-GCM with the standard library.
package exercise

import "errors"

// Encrypt returns nonce || ciphertext || tag, with a new random 12-byte nonce each time. The key is 32 bytes.
//
// You need: aes.NewCipher, cipher.NewGCM, rand.Read (from crypto/rand) and gcm.Seal.
func Encrypt(key, plaintext []byte, context string) ([]byte, error) {
	return nil, errors.New("not written yet")
}

// Decrypt opens a box from Encrypt. It must return an error, and not crash, for a box that is too short.
func Decrypt(key, box []byte, context string) ([]byte, error) {
	return nil, errors.New("not written yet")
}
