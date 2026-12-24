package exercise

import (
	"crypto/ecdh"
	"crypto/mlkem"
	"crypto/sha3"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestPublishedVectors(t *testing.T) {
	file, err := os.ReadFile("../../../vectors/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors struct {
		XWing []struct{ PrivateKey, Ciphertext, SharedSecret string }
	}
	if err := json.Unmarshal(file, &vectors); err != nil || len(vectors.XWing) == 0 {
		t.Fatalf("no vectors: %v", err)
	}
	for _, v := range vectors.XWing {
		private, _ := hex.DecodeString(v.PrivateKey)
		ciphertext, _ := hex.DecodeString(v.Ciphertext)

		// Grow both keys from the 32 bytes, and get each half's secret.
		grown := sha3.SumSHAKE256(private, 96)
		m, err := mlkem.NewDecapsulationKey768(grown[:64])
		if err != nil {
			t.Fatal(err)
		}
		x, err := ecdh.X25519().NewPrivateKey(grown[64:])
		if err != nil {
			t.Fatal(err)
		}
		fromMLKEM, err := m.Decapsulate(ciphertext[:1088])
		if err != nil {
			t.Fatal(err)
		}
		ephemeral, err := ecdh.X25519().NewPublicKey(ciphertext[1088:])
		if err != nil {
			t.Fatal(err)
		}
		fromX25519, err := x.ECDH(ephemeral)
		if err != nil {
			t.Fatal(err)
		}

		got := hex.EncodeToString(Combine(fromMLKEM, fromX25519, ephemeral.Bytes(), x.PublicKey().Bytes()))
		if got != v.SharedSecret {
			t.Fatalf("got %s, want %s", got, v.SharedSecret)
		}
	}
}
