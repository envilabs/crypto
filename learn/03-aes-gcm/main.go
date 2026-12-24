// Chapter 3: what AES-GCM gives you, and what ECB doesn't.
package main

import (
	"bytes"
	"crypto/aes"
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
	key := envicrypto.NewKey()

	// ECB: each block on its own. Two equal blocks of message give two equal blocks of ciphertext.
	block := must(aes.NewCipher(key))
	message := bytes.Repeat([]byte("sixteen letters!"), 2)
	ecb := make([]byte, 32)
	block.Encrypt(ecb[:16], message[:16])
	block.Encrypt(ecb[16:], message[16:])
	fmt.Printf("ECB    %x\n       %x   <- the repeat shows\n\n", ecb[:16], ecb[16:])

	one, two := must(envicrypto.Encrypt(key, message, "demo")), must(envicrypto.Encrypt(key, message, "demo"))
	fmt.Printf("GCM    %x\n       %x   <- no repeat\n", one[12:28], one[28:44])
	fmt.Printf("again  %x   <- same message, new nonce, new box\n\n", two[12:28])

	// The same key locks two salaries. Someone copies Ada's box into Bob's row.
	ada := must(envicrypto.Encrypt(key, []byte("9000"), "salary|ada"))
	fmt.Printf("Ada's row:                  %s\n", must(envicrypto.Decrypt(key, ada, "salary|ada")))
	_, err := envicrypto.Decrypt(key, ada, "salary|bob")
	fmt.Printf("Ada's box in Bob's row:     %v\n", err)
}
