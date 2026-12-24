//go:build !answer

// Package exercise: change a payment you can't read.
package exercise

// RaiseAmount gets a payment locked without a tag. The message inside always looks like "PAY <3 letters> 0100".
// Return a changed copy that unlocks to the same payment with the amount 9999. You don't have the key.
//
// Hint: locked[i] = message[i] XOR stream[i]. In Go, XOR is ^. What happens when you XOR in something twice?
func RaiseAmount(locked []byte) []byte {
	return locked // your code here
}
