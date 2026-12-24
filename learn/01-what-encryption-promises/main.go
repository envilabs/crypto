// Chapter 1: change an encrypted payment without the key.
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"

	envicrypto "github.com/envilabs/crypto/go"
)

// lockWithoutTag encrypts with AES in counter mode, which hides the message but doesn't notice changes.
// Never use it like this. Locking and unlocking are the same step.
func lockWithoutTag(key, message []byte) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	nonce := make([]byte, aes.BlockSize) // fine here only because each key is used once
	out := make([]byte, len(message))
	cipher.NewCTR(block, nonce).XORKeyStream(out, message)
	return out
}

func main() {
	message := []byte("PAY ada 0100")
	key := envicrypto.NewKey()

	locked := lockWithoutTag(key, message)
	fmt.Printf("message             %s\n", message)
	fmt.Printf("locked, no tag      %x\n", locked)

	// The attacker knows that the amount starts at byte 8, and guesses that it starts with "0".
	locked[8] ^= '0' ^ '9'
	fmt.Printf("bank unlocks it     %s   <- changed, and nobody noticed\n\n", lockWithoutTag(key, locked))

	box, err := envicrypto.Encrypt(key, message, "payment|1")
	if err != nil {
		panic(err)
	}
	box[12+8] ^= '0' ^ '9' // the same change, after the 12-byte nonce
	_, err = envicrypto.Decrypt(key, box, "payment|1")
	fmt.Printf("with a tag, bank says: %v\n", err)
}
