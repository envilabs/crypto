//go:build !answer

// Package exercise: decide what to change first.
package exercise

// Use is one row of an inventory.
type Use struct {
	Name        string
	Algorithm   string  // such as "X25519", "AES-256-GCM", "ML-KEM-768"
	Signature   bool    // true if it signs, false if it hides something
	SecretYears float64 // how long the data must stay secret, or the signature must be trusted
}

// AlreadyLate is Mosca's rule.
func AlreadyLate(secretYears, migrateYears, machineYears float64) bool {
	return false // your code here
}

// Priority returns:
//
//	0  nothing to do: a quantum computer doesn't break this algorithm
//	1  first: hides data, and is broken
//	2  next: signs, is broken, and must be trusted for 10 years or more
//	3  later: any other broken signature
//
// Broken: RSA, DH, ECDH, X25519, P-256, ECDSA, Ed25519. For a hybrid such as "X25519+ML-KEM-768", ask yourself whether
// breaking one part is enough.
func Priority(use Use) int {
	return -1 // your code here
}
