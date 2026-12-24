//go:build !answer

// Package exercise: Diffie-Hellman with small numbers. Everything fits in an int, so no big numbers are needed.
package exercise

// Power returns base^exponent mod prime. Multiply step by step, and take the remainder each time.
func Power(base, exponent, prime int) int {
	return 0 // your code here
}

// PublicKey is what you send. SharedSecret is what you get from the other person's public key.
func PublicKey(secret, base, prime int) int {
	return 0 // your code here
}

func SharedSecret(secret, theirPublicKey, prime int) int {
	return 0 // your code here
}

// Break finds a secret from a public key, by trying them all. Return the smallest one from 1 upwards.
func Break(publicKey, base, prime int) int {
	return 0 // your code here
}
