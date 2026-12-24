// Chapter 4: hash, HMAC and HKDF.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"math/bits"

	envicrypto "github.com/envilabs/crypto/go"
)

func main() {
	a, b := sha256.Sum256([]byte("pay ada 100")), sha256.Sum256([]byte("pay ada 101"))
	changed := 0
	for i := range a {
		changed += bits.OnesCount8(a[i] ^ b[i])
	}
	fmt.Printf("SHA-256(\"pay ada 100\") %x\nSHA-256(\"pay ada 101\") %x\n%d of 256 bits changed\n\n", a, b, changed)

	mac := func(key []byte, message string) []byte {
		h := hmac.New(sha256.New, key)
		h.Write([]byte(message))
		return h.Sum(nil)
	}
	key := envicrypto.NewKey()
	tag := mac(key, "order 7 is paid")
	fmt.Printf("HMAC of \"order 7 is paid\"   %x...\n", tag[:8])
	fmt.Println("real message is accepted:   ", hmac.Equal(tag, mac(key, "order 7 is paid")))
	fmt.Println("changed message is accepted:", hmac.Equal(tag, mac(key, "order 8 is paid")))

	fmt.Println("\nOne key into many:")
	for _, purpose := range []string{"myapp/files/v1", "myapp/files/v2", "myapp/messages/v1"} {
		derived, err := envicrypto.DeriveKey(key, purpose)
		if err != nil {
			panic(err)
		}
		fmt.Printf("  %-18s %x...\n", purpose, derived[:8])
	}
}
