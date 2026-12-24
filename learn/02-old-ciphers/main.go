// Chapter 2: break a Caesar cipher by trying every key, and a one-time pad that was used twice.
package main

import (
	"crypto/rand"
	"fmt"
	"strings"
)

func shift(text string, by int) string {
	return strings.Map(func(r rune) rune {
		if r < 'A' || r > 'Z' {
			return r
		}
		return 'A' + (r-'A'+rune(by)+26)%26
	}, text)
}

func xor(a, b []byte) []byte {
	out := make([]byte, min(len(a), len(b)))
	for i := range out {
		out[i] = a[i] ^ b[i]
	}
	return out
}

func main() {
	secret := shift("ATTACK AT DAWN", 3)
	fmt.Println("Caesar ciphertext:", secret)
	for key := range 6 {
		fmt.Printf("  key %d: %s\n", key, shift(secret, -key))
	}
	fmt.Println("  ...25 keys in all. You can read which one is right.")

	first, second := []byte("weather report: rain"), []byte("attack at six thirty")
	pad := make([]byte, len(first))
	rand.Read(pad)
	c1, c2 := xor(first, pad), xor(second, pad)
	fmt.Printf("\nOne pad, used twice:\n  c1 %x\n  c2 %x\n", c1, c2)
	fmt.Println("The attacker guesses that the first message is a weather report:")
	fmt.Printf("  c1 XOR c2 XOR guess = %s\n", xor(xor(c1, c2), first))
}
