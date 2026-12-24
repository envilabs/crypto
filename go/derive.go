package envicrypto

// One key into many: HKDF-SHA-256.

import (
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
)

// DeriveKey makes a 32-byte key for one purpose, such as "myapp/files/v1". Another purpose gives an unrelated
// key. The secret must already be hard to guess: a random key or token. For a password use KeyFromPassword.
func DeriveKey(secret []byte, purpose string) ([]byte, error) {
	if len(secret) < 16 {
		return nil, errors.New("secret must be at least 16 bytes")
	}
	if err := checkText(purpose, "purpose"); err != nil {
		return nil, err
	}
	return hkdf.Key(sha256.New, secret, nil, purpose, keySize)
}
