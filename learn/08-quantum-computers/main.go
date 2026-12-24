// Chapter 8: Shor's algorithm, with a slow search where the quantum computer would be.
package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// period is the only step that needs a quantum computer. This version walks round the whole loop, so it takes
// about twice as long for each extra bit. For RSA-2048 it would never finish.
func period(a, n int) int {
	value, steps := a%n, 1
	for value != 1 {
		value = value * a % n
		steps++
	}
	return steps
}

func factor(n int) (p, q int) {
	for a := 2; a < n; a++ {
		if gcd(a, n) != 1 {
			continue // a lucky guess, but we want to see the method
		}
		r := period(a, n)
		if r%2 == 1 {
			continue
		}
		half := 1
		for range r / 2 {
			half = half * a % n
		}
		if p := gcd(half+1, n); p != 1 && p != n {
			fmt.Printf("%7d: %d repeats every %d steps, half way is %d, so %d = %d x %d\n", n, a, r, half, n, p, n/p)
			return p, n / p
		}
	}
	return n, 1
}

func main() {
	fmt.Print("the loop for 2, mod 15:")
	for value, i := 1, 0; i < 9; i++ {
		value = value * 2 % 15
		fmt.Printf(" %d", value)
	}
	fmt.Print("\n\n")
	for _, n := range []int{15, 21, 3233, 1022117} {
		factor(n)
	}
}
