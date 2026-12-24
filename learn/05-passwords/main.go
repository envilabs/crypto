// Chapter 5: how much a guess costs.
package main

import (
	"crypto/sha256"
	"fmt"
	"time"

	envicrypto "github.com/envilabs/crypto/go"
)

func main() {
	const guesses = 2_000_000
	start := time.Now()
	for i := range guesses {
		sha256.Sum256(fmt.Append(nil, i))
	}
	fast := time.Since(start) / guesses

	salt := envicrypto.NewSalt()
	start = time.Now()
	key, err := envicrypto.KeyFromPassword("correct horse battery staple", salt, envicrypto.DefaultCost())
	if err != nil {
		panic(err)
	}
	slow := time.Since(start)

	fmt.Printf("one SHA-256 guess   %v\none Argon2id guess  %v, about %d times slower\n\n", fast, slow.Round(time.Millisecond), slow/max(fast, 1))
	const list = 10_000_000
	fmt.Printf("ten million common passwords, on one core of this computer:\n  SHA-256   %v\n  Argon2id  %.0f days\n\n",
		(fast * list).Round(time.Second), (slow*list).Hours()/24)

	other, err := envicrypto.KeyFromPassword("correct horse battery staple", envicrypto.NewSalt(), envicrypto.DefaultCost())
	if err != nil {
		panic(err)
	}
	fmt.Printf("same password, two salts:\n  %x...\n  %x...\n", key[:8], other[:8])
}
