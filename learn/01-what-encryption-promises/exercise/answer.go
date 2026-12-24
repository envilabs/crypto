//go:build answer

package exercise

import "bytes"

// RaiseAmount XORs in the old text, which removes it, and the new text, which takes its place.
func RaiseAmount(locked []byte) []byte {
	changed := bytes.Clone(locked)
	before, after := "0100", "9999"
	for i := range before {
		changed[8+i] ^= before[i] ^ after[i]
	}
	return changed
}
