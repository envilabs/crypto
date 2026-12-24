// Chapter 10: equations with and without noise, one locked bit, and the real ML-KEM.
package main

import (
	"bytes"
	"crypto/mlkem"
	"fmt"
	"math/rand/v2"
)

const (
	q = 97 // everything is mod q
	n = 4  // how many secret numbers. Real ML-KEM-768 has 768
)

type row struct {
	a [n]int
	b int
}

func inner(a, s [n]int) int {
	sum := 0
	for i := range n {
		sum += a[i] * s[i]
	}
	return sum % q
}

// rows makes equations about s, each with an error from -noise to noise. This is a toy: real keys never come from math/rand.
func rows(s [n]int, count, noise int) []row {
	out := make([]row, count)
	for i := range out {
		for j := range n {
			out[i].a[j] = rand.IntN(q)
		}
		out[i].b = (inner(out[i].a, s) + rand.IntN(2*noise+1) - noise + q) % q
	}
	return out
}

func inverse(x int) int {
	for y := 1; y < q; y++ {
		if x*y%q == 1 {
			return y
		}
	}
	return 0
}

// solve is school algebra: remove one unknown at a time.
func solve(rows []row) (s [n]int) {
	m := append([]row(nil), rows...)
	for c := range n {
		for r := c; r < len(m); r++ {
			if m[r].a[c] != 0 {
				m[c], m[r] = m[r], m[c]
				break
			}
		}
		scale := inverse(m[c].a[c])
		for j := range n {
			m[c].a[j] = m[c].a[j] * scale % q
		}
		m[c].b = m[c].b * scale % q
		for r := range m {
			if times := m[r].a[c]; r != c && times != 0 {
				for j := range n {
					m[r].a[j] = ((m[r].a[j]-times*m[c].a[j])%q + q) % q
				}
				m[r].b = ((m[r].b-times*m[c].b)%q + q) % q
			}
		}
	}
	for i := range n {
		s[i] = m[i].b
	}
	return s
}

func main() {
	secret := [n]int{17, 42, 5, 88}
	fmt.Println("secret                       ", secret)
	fmt.Println("solved from exact equations  ", solve(rows(secret, 8, 0)))
	fmt.Println("solved from noisy equations  ", solve(rows(secret, 8, 1)), "  <- nonsense")

	fmt.Println("\nLocking bits with noisy equations:")
	public := rows(secret, 20, 1)
	for _, bit := range []int{0, 1, 1, 0} {
		var u [n]int
		v := bit * (q / 2)
		for _, r := range public {
			if rand.IntN(2) == 1 { // a random handful of rows
				for j := range n {
					u[j] = (u[j] + r.a[j]) % q
				}
				v = (v + r.b) % q
			}
		}
		left := (v - inner(u, secret) + q) % q
		fmt.Printf("  sent %d as %v %2d, and after removing the secret %2d is left\n", bit, u, v, left)
	}
	fmt.Println("  near 0 or 97 means 0, and near 48 means 1")

	private, err := mlkem.GenerateKey768()
	if err != nil {
		panic(err)
	}
	publicKey := private.EncapsulationKey()
	sent, ciphertext := publicKey.Encapsulate()
	received, err := private.Decapsulate(ciphertext)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nReal ML-KEM-768: public key %d bytes, ciphertext %d bytes, secret %d bytes\n", len(publicKey.Bytes()), len(ciphertext), len(sent))
	fmt.Println("  same secret on both sides:", bytes.Equal(sent, received))
	ciphertext[0] ^= 1
	damaged, err := private.Decapsulate(ciphertext)
	fmt.Printf("  after one bit is damaged:  error %v, same secret %v   <- it doesn't complain\n", err, bytes.Equal(sent, damaged))
}
