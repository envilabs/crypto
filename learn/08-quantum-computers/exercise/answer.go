//go:build answer

package exercise

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Factor works because half*half is 1 mod n. So n divides (half-1)*(half+1), but usually neither one alone: each holds one
// of the primes.
func Factor(n, a, r int) (p, q int) {
	if r%2 == 1 {
		return 0, 0
	}
	half := 1
	for range r / 2 {
		half = half * a % n
	}
	p = gcd(half+1, n)
	if p == 1 || p == n {
		return 0, 0
	}
	return p, n / p
}
