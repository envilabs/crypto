// Chapter 11: a sealed box, and what breaking only half of it gives.
package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/sha3"
	"fmt"

	envicrypto "github.com/envilabs/crypto/go"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func main() {
	private, public, err := envicrypto.NewKeyPair()
	if err != nil {
		panic(err)
	}
	box := must(envicrypto.Seal(public, []byte("hello Ben"), "myapp|greeting"))
	fmt.Printf("private key  %d bytes\npublic key   %d bytes\nbox          %d bytes for a message of 9\n", len(private), len(public), len(box))
	fmt.Printf("starts with  %s\nopens to     %s\n\n", box[:8], must(envicrypto.Open(private, box, "myapp|greeting")))

	// The two halves by hand, to play an attacker who has a quantum computer.
	benMLKEM := must(mlkem.GenerateKey768())
	benX := must(ecdh.X25519().GenerateKey(rand.Reader))
	ephemeral := must(ecdh.X25519().GenerateKey(rand.Reader))
	fromMLKEM, _ := benMLKEM.EncapsulationKey().Encapsulate()
	fromX := must(ephemeral.ECDH(benX.PublicKey()))
	mix := func(m, x []byte) []byte {
		sum := sha3.Sum256(bytes.Join([][]byte{m, x, ephemeral.PublicKey().Bytes(), benX.PublicKey().Bytes(), []byte(`\.//^\`)}, nil))
		return sum[:]
	}
	fmt.Printf("shared secret                          %x...\n", mix(fromMLKEM, fromX)[:12])
	fmt.Printf("attacker has the X25519 secret only    %x...  <- must still guess 32 bytes\n", mix(make([]byte, 32), fromX)[:12])
	fmt.Printf("attacker has the ML-KEM secret only    %x...  <- the same\n", mix(fromMLKEM, make([]byte, 32))[:12])
}
