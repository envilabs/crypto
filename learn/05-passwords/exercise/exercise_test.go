package exercise

import (
	"bytes"
	"crypto/sha256"
	"slices"
	"testing"

	envicrypto "github.com/envilabs/crypto/go"
)

func TestCrackPIN(t *testing.T) {
	for _, pin := range []string{"0042", "7391", "9999"} {
		salt := envicrypto.NewSalt()
		if got := CrackPIN(salt, sha256.Sum256(slices.Concat(salt, []byte(pin)))); got != pin {
			t.Errorf("got %q, want %q", got, pin)
		}
	}
}

func TestStoreAndCheck(t *testing.T) {
	stored, err := Store("open sesame")
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Salt) != 16 || len(stored.Hash) != 32 {
		t.Fatal("expected a 16-byte salt and a 32-byte hash")
	}
	if ok, err := Check(stored, "open sesame"); err != nil || !ok {
		t.Errorf("the right password was refused: %v", err)
	}
	if ok, _ := Check(stored, "open sesame!"); ok {
		t.Error("a wrong password was accepted")
	}
	if again, _ := Store("open sesame"); bytes.Equal(again.Hash, stored.Hash) {
		t.Error("two people with the same password have the same hash")
	}
}
