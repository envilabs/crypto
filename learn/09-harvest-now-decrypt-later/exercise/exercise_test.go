package exercise

import "testing"

func TestAlreadyLate(t *testing.T) {
	if !AlreadyLate(15, 5, 12) {
		t.Error("15 years of secrecy and 5 to migrate is late for a machine in 12")
	}
	if AlreadyLate(0, 4, 12) || AlreadyLate(8, 4, 12) {
		t.Error("said late when there was enough time")
	}
}

func TestPriority(t *testing.T) {
	for want, uses := range map[int][]Use{
		0: {{"disk", "AES-256-GCM", false, 30}, {"new envelopes", "ML-KEM-768", false, 30}, {"website traffic", "X25519+ML-KEM-768", false, 30}},
		1: {{"envelopes", "X25519", false, 10}, {"old backups", "RSA", false, 20}, {"chat", "ECDH", false, 1}},
		2: {{"firmware", "ECDSA", true, 20}, {"root key", "RSA", true, 10}},
		3: {{"sign-in tokens", "ECDSA", true, 0.01}, {"app updates", "Ed25519", true, 3}},
	} {
		for _, use := range uses {
			if got := Priority(use); got != want {
				t.Errorf("%s (%s): got %d, want %d", use.Name, use.Algorithm, got, want)
			}
		}
	}
}
