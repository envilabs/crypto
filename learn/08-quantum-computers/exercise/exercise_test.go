package exercise

import "testing"

func period(a, n int) int {
	value, steps := a%n, 1
	for value != 1 {
		value = value * a % n
		steps++
	}
	return steps
}

func TestFactor(t *testing.T) {
	for _, primes := range [][2]int{{3, 5}, {3, 7}, {61, 53}, {101, 113}} {
		n, found := primes[0]*primes[1], 0
		for a := 2; a < 60; a++ {
			if a%primes[0] == 0 || a%primes[1] == 0 {
				continue
			}
			p, q := Factor(n, a, period(a, n))
			if p == 0 && q == 0 {
				continue // this a doesn't work, which is normal
			}
			if p*q != n || p == 1 || q == 1 {
				t.Fatalf("Factor(%d, %d) = %d, %d", n, a, p, q)
			}
			found++
		}
		if found == 0 {
			t.Errorf("no a worked for %d, but some should", n)
		}
	}
	if p, q := Factor(15, 14, 2); p != 0 || q != 0 {
		t.Errorf("14 doesn't work for 15, but Factor returned %d, %d", p, q)
	}
}
