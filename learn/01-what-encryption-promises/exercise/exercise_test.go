package exercise

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"testing"
)

func lock(key, message []byte) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	out := make([]byte, len(message))
	cipher.NewCTR(block, make([]byte, aes.BlockSize)).XORKeyStream(out, message)
	return out
}

func TestRaiseAmount(t *testing.T) {
	for _, name := range []string{"ada", "bob"} {
		key := make([]byte, 32)
		rand.Read(key)
		changed := RaiseAmount(lock(key, []byte("PAY "+name+" 0100")))
		if got, want := string(lock(key, changed)), "PAY "+name+" 9999"; got != want {
			t.Errorf("the bank unlocked %q, want %q", got, want)
		}
	}
}
