//go:build !answer

// Package exercise: the mixing step of X-Wing.
package exercise

// Combine returns SHA3-256 of these, one after the other:
//
//	the ML-KEM secret, the X25519 secret, the ephemeral X25519 public key, the recipient's X25519 public key,
//	and the label \.//^\
//
// You need crypto/sha3 and Sum256. In Go, write the label with backticks: `\.//^\`
func Combine(fromMLKEM, fromX25519, ephemeral, recipient []byte) []byte {
	return nil // your code here
}
