//go:build answer

package exercise

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"slices"

	envicrypto "github.com/envilabs/crypto/go"
)

// CrackPIN tries all ten thousand. The salt doesn't help: it is known, and there is one person to attack.
func CrackPIN(salt []byte, hash [32]byte) string {
	for i := range 10_000 {
		pin := fmt.Sprintf("%04d", i)
		if sha256.Sum256(slices.Concat(salt, []byte(pin))) == hash {
			return pin
		}
	}
	return ""
}

type Stored struct{ Salt, Hash []byte }

func Store(password string) (Stored, error) {
	salt := envicrypto.NewSalt()
	hash, err := envicrypto.KeyFromPassword(password, salt, envicrypto.DefaultCost())
	return Stored{salt, hash}, err
}

func Check(stored Stored, password string) (bool, error) {
	hash, err := envicrypto.KeyFromPassword(password, stored.Salt, envicrypto.DefaultCost())
	return err == nil && hmac.Equal(hash, stored.Hash), err
}
