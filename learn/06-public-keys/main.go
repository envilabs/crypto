// Chapter 6: agree on a secret in public. First with small numbers, then for real.
package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	"math/big"
)

func power(base, exponent, prime int64) int64 {
	return new(big.Int).Exp(big.NewInt(base), big.NewInt(exponent), big.NewInt(prime)).Int64()
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func main() {
	const prime, base = 23, 5
	ada, ben := int64(6), int64(15)
	fromAda, fromBen := power(base, ada, prime), power(base, ben, prime)
	fmt.Printf("in public: prime %d, base %d, Ada sends %d, Ben sends %d\n", prime, base, fromAda, fromBen)
	fmt.Printf("Ada gets %d, Ben gets %d\n", power(fromBen, ada, prime), power(fromAda, ben, prime))
	for guess := int64(1); ; guess++ {
		if power(base, guess, prime) == fromAda {
			fmt.Printf("the attacker tries every number, and finds Ada's %d after %d tries\n\n", guess, guess)
			break
		}
	}

	x := ecdh.X25519()
	adaKey, benKey := must(x.GenerateKey(rand.Reader)), must(x.GenerateKey(rand.Reader))
	one, two := must(adaKey.ECDH(benKey.PublicKey())), must(benKey.ECDH(adaKey.PublicKey()))
	fmt.Printf("X25519: Ada sends %x...\n        Ben sends %x...\n", adaKey.PublicKey().Bytes()[:8], benKey.PublicKey().Bytes()[:8])
	fmt.Printf("        same secret on both sides: %v\n", bytes.Equal(one, two))
	fmt.Println("        an ordinary attacker needs about 2^126 steps")
}
