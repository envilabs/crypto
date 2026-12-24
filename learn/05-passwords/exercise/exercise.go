//go:build !answer

// Package exercise: attack a bad design, then write a good one.
package exercise

// CrackPIN gets a salt and SHA-256(salt || pin), where the pin is four digits, such as "0042". Return the pin.
func CrackPIN(salt []byte, hash [32]byte) string {
	return "" // your code here
}

// Stored is what a server keeps for one person.
type Stored struct{ Salt, Hash []byte }

// Store makes the record for a new password. Use envicrypto.NewSalt, KeyFromPassword and DefaultCost.
func Store(password string) (Stored, error) {
	return Stored{}, nil // your code here
}

// Check says whether the password is right. Compare in constant time, with hmac.Equal.
func Check(stored Stored, password string) (bool, error) {
	return true, nil // your code here
}
