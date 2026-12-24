package envicrypto

// Encrypt to someone's public key, so only their private key opens it: X-Wing, then AES-256-GCM.
// X-Wing is X25519 and ML-KEM-768 together. An attacker has to break both.
// A sealed box is: header (8 bytes), X-Wing ciphertext (1120 bytes), then a box from Encrypt.

import (
	"bytes"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
	"slices"
)

const (
	header  = "envi-xw1"
	purpose = "envi/seal/v2"
)

// NewKeyPair makes a 32-byte private key and its 1216-byte public key.
func NewKeyPair() (privateKey, publicKey []byte, err error) {
	privateKey = randomBytes(xwingPrivate)
	publicKey, err = PublicKeyOf(privateKey)
	return privateKey, publicKey, err
}

// PublicKeyOf returns the public half of a private key.
func PublicKeyOf(privateKey []byte) ([]byte, error) {
	pair, err := expandXWing(privateKey)
	if err != nil {
		return nil, err
	}
	return pair.public, nil
}

// Seal doesn't say who sent the box: anyone with the public key can make one.
func Seal(publicKey, plaintext []byte, context string) ([]byte, error) {
	if err := checkLength(publicKey, xwingPublic, "public key"); err != nil {
		return nil, err
	}
	shared, ciphertext, err := encapsulate(publicKey)
	if err != nil {
		return nil, errors.New("public key isn't valid")
	}
	key, err := boxKey(shared, ciphertext, publicKey)
	if err != nil {
		return nil, err
	}
	box, err := Encrypt(key, plaintext, context)
	if err != nil {
		return nil, err
	}
	return slices.Concat([]byte(header), ciphertext, box), nil
}

// Open opens a box made by Seal.
func Open(privateKey, box []byte, context string) ([]byte, error) {
	pair, err := expandXWing(privateKey)
	if err != nil {
		return nil, err
	}
	if err := checkText(context, "context"); err != nil {
		return nil, err
	}
	rest, ok := bytes.CutPrefix(box, []byte(header))
	if !ok || len(rest) < xwingCiphertext {
		return nil, ErrCannotOpen
	}
	ciphertext, rest := rest[:xwingCiphertext], rest[xwingCiphertext:]
	shared, err := pair.decapsulate(ciphertext)
	if err != nil {
		return nil, ErrCannotOpen
	}
	key, err := boxKey(shared, ciphertext, pair.public)
	if err != nil {
		return nil, err
	}
	return Decrypt(key, rest, context)
}

// boxKey depends on everything that was exchanged, not only on the shared secret.
func boxKey(shared, ciphertext, publicKey []byte) ([]byte, error) {
	return hkdf.Key(sha256.New, shared, slices.Concat(ciphertext, publicKey), purpose, keySize)
}
