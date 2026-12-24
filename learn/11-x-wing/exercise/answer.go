//go:build answer

package exercise

import (
	"crypto/sha3"
	"slices"
)

func Combine(fromMLKEM, fromX25519, ephemeral, recipient []byte) []byte {
	sum := sha3.Sum256(slices.Concat(fromMLKEM, fromX25519, ephemeral, recipient, []byte(`\.//^\`)))
	return sum[:]
}
