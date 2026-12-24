package exercise

import (
	"math/rand/v2"
	"testing"
)

func TestOneBit(t *testing.T) {
	for range 200 {
		var secret [N]int
		for i := range secret {
			secret[i] = rand.IntN(Q)
		}
		public, pick := make([]Row, 20), make([]bool, 20)
		for i := range public {
			sum := rand.IntN(3) - 1 // the error
			for j := range N {
				public[i].A[j] = rand.IntN(Q)
				sum += public[i].A[j] * secret[j]
			}
			public[i].B = (sum + Q) % Q
			pick[i] = rand.IntN(2) == 1
		}
		pick[0] = true
		for bit := range 2 {
			u, v := Encrypt(public, pick, bit)
			if u == ([N]int{}) {
				t.Fatal("u is all zeros: add up the rows")
			}
			if got := Decrypt(secret, u, v); got != bit {
				t.Fatalf("sent %d, got %d", bit, got)
			}
		}
	}
}
