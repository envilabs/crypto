//go:build !answer

// Package exercise: two classic attacks.
package exercise

// BreakCaesar gets English text in capitals, moved along by an unknown number from 0 to 25. Return the number.
//
// Hint: E is the most common letter in English. Which letter is the most common here, and how far is it from E?
func BreakCaesar(ciphertext string) int {
	return 0 // your code here
}

// ReadSecond gets two ciphertexts of the same length, made with the same pad, and the first message.
// Return the second message.
func ReadSecond(c1, c2, first []byte) []byte {
	return nil // your code here
}
