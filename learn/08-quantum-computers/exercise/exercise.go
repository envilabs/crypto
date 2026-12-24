//go:build !answer

// Package exercise: the ordinary half of Shor's algorithm.
package exercise

// Factor gets n, which is two different primes multiplied, a number a, and the period of a mod n: the smallest r for
// which a^r mod n is 1. A quantum computer found it for you.
//
//  1. If r is odd, this a doesn't work: return 0, 0.
//  2. half = a^(r/2) mod n.
//  3. p = gcd(half+1, n). If p is 1 or n, this a doesn't work: return 0, 0.
//  4. Return p and n/p.
func Factor(n, a, r int) (p, q int) {
	return 0, 0 // your code here
}
