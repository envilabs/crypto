package envicrypto

// A password into a key: Argon2id. Slow and memory-hungry on purpose, so guessing is expensive.

import (
	"fmt"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

const saltSize = 16

// Cost says how expensive a guess is. Memory is in KiB.
type Cost struct {
	Memory      uint32
	Passes      uint32
	Parallelism uint8
}

// DefaultCost is also the lowest cost accepted, so a server can't ask a client for something weaker.
func DefaultCost() Cost { return Cost{Memory: 65536, Passes: 3, Parallelism: 1} }

// maxCost is the highest, so a server can't make a client hang.
func maxCost() Cost { return Cost{Memory: 1048576, Passes: 10, Parallelism: 4} }

// NewSalt makes a salt. Store it beside the account: it isn't secret, but each password needs its own.
func NewSalt() []byte { return randomBytes(saltSize) }

// KeyFromPassword turns a password into a 32-byte key. The password is normalised to NFC first, so "é" gives
// the same key on every keyboard. Store the salt and the cost: both are needed to make the key again.
func KeyFromPassword(password string, salt []byte, cost Cost) ([]byte, error) {
	if err := checkText(password, "password"); err != nil {
		return nil, err
	}
	if err := checkLength(salt, saltSize, "salt"); err != nil {
		return nil, err
	}
	low, high := DefaultCost(), maxCost()
	if cost.Memory < low.Memory || cost.Memory > high.Memory {
		return nil, fmt.Errorf("memory must be from %d to %d", low.Memory, high.Memory)
	}
	if cost.Passes < low.Passes || cost.Passes > high.Passes {
		return nil, fmt.Errorf("passes must be from %d to %d", low.Passes, high.Passes)
	}
	if cost.Parallelism < low.Parallelism || cost.Parallelism > high.Parallelism {
		return nil, fmt.Errorf("parallelism must be from %d to %d", low.Parallelism, high.Parallelism)
	}
	return argon2.IDKey([]byte(norm.NFC.String(password)), salt, cost.Passes, cost.Memory, cost.Parallelism, keySize), nil
}
