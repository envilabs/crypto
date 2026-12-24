//go:build !answer

// Package exercise: lock one bit with noisy equations. A toy: never use it for a real secret.
package exercise

const (
	Q = 97 // everything is mod Q
	N = 4  // how many secret numbers
)

// Row is one public equation: B = A[0]*s[0] + ... + A[3]*s[3] + a small error, all mod Q.
type Row struct {
	A [N]int
	B int
}

// Encrypt locks a bit. Add up the rows for which pick is true: all the A's into u and all the B's into v, mod Q.
// For a 1, also add Q/2 (which is 48) to v.
func Encrypt(public []Row, pick []bool, bit int) (u [N]int, v int) {
	return u, v // your code here
}

// Decrypt computes v - (u[0]*s[0] + ... + u[3]*s[3]) mod Q. Near 0 means 0, and near 48 means 1. Remember that 95 is near
// 0 too, because it's -2 mod 97.
func Decrypt(secret, u [N]int, v int) int {
	return 0 // your code here
}
