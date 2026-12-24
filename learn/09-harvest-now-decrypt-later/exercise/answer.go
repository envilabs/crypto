//go:build answer

package exercise

import (
	"slices"
	"strings"
)

type Use struct {
	Name        string
	Algorithm   string
	Signature   bool
	SecretYears float64
}

func AlreadyLate(secretYears, migrateYears, machineYears float64) bool {
	return secretYears+migrateYears > machineYears
}

var broken = []string{"RSA", "DH", "ECDH", "X25519", "P-256", "ECDSA", "Ed25519"}

// Priority treats a hybrid as broken only when every part is.
func Priority(use Use) int {
	for part := range strings.SplitSeq(use.Algorithm, "+") {
		if !slices.Contains(broken, part) {
			return 0
		}
	}
	switch {
	case !use.Signature:
		return 1
	case use.SecretYears >= 10:
		return 2
	default:
		return 3
	}
}
