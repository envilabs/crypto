// Package envicrypto is post-quantum encryption that is hard to misuse.
//
// It writes the same bytes as the TypeScript and Rust packages beside it. The format is in spec/FORMAT.md.
package envicrypto

// Encrypt with one shared key: AES-256-GCM.
// A box is: nonce (12 bytes), ciphertext, tag (16 bytes).

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"unicode/utf8"
)

const (
	keySize   = 32
	nonceSize = 12
	tagSize   = 16
)

// ErrCannotOpen is the one error for a wrong key, a wrong context and a changed box.
var ErrCannotOpen = errors.New("can't open: wrong key, wrong context, or the box was changed")

// NewKey makes a random key for Encrypt.
func NewKey() []byte { return randomBytes(keySize) }

// Encrypt locks plaintext. The context says what the box is for, such as "notes|user-7|note-12". It is not
// secret and not stored in the box. The same context is needed to open it, so a box can't be moved elsewhere.
func Encrypt(key, plaintext []byte, context string) ([]byte, error) {
	gcm, err := newGCM(key, context)
	if err != nil {
		return nil, err
	}
	nonce := randomBytes(nonceSize)
	return gcm.Seal(nonce, nonce, plaintext, []byte(context)), nil
}

// Decrypt opens a box made by Encrypt.
func Decrypt(key, box []byte, context string) ([]byte, error) {
	gcm, err := newGCM(key, context)
	if err != nil {
		return nil, err
	}
	if len(box) < nonceSize+tagSize {
		return nil, ErrCannotOpen
	}
	plaintext, err := gcm.Open(nil, box[:nonceSize], box[nonceSize:], []byte(context))
	if err != nil {
		return nil, ErrCannotOpen
	}
	return plaintext, nil
}

func newGCM(key []byte, context string) (cipher.AEAD, error) {
	if err := checkText(context, "context"); err != nil {
		return nil, err
	}
	if err := checkLength(key, keySize, "key"); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// randomBytes never fails: crypto/rand stops the program rather than return weak bytes.
func randomBytes(length int) []byte {
	out := make([]byte, length)
	rand.Read(out)
	return out
}

func checkLength(b []byte, length int, name string) error {
	if len(b) != length {
		return fmt.Errorf("%s must be %d bytes, got %d", name, length, len(b))
	}
	return nil
}

func checkText(text, name string) error {
	if text == "" {
		return fmt.Errorf("%s must not be empty", name)
	}
	if !utf8.ValidString(text) {
		return fmt.Errorf("%s must be valid Unicode", name)
	}
	return nil
}
