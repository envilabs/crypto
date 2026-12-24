package exercise

import (
	"crypto/rand"
	"strings"
	"testing"
)

const english = "THE TREES BEHIND THE HOUSE WERE GREEN WHEN WE WENT THERE, AND THE STREET WAS SILENT EXCEPT FOR THE BEES."

func TestBreakCaesar(t *testing.T) {
	for key := range 26 {
		ciphertext := strings.Map(func(r rune) rune {
			if r < 'A' || r > 'Z' {
				return r
			}
			return 'A' + (r-'A'+rune(key))%26
		}, english)
		if got := BreakCaesar(ciphertext); got != key {
			t.Fatalf("got key %d, want %d", got, key)
		}
	}
}

func TestReadSecond(t *testing.T) {
	first, second := []byte("send more money"), []byte("the safe is 742")
	c1, c2 := make([]byte, 15), make([]byte, 15)
	for i := range first {
		pad := make([]byte, 1)
		rand.Read(pad)
		c1[i], c2[i] = first[i]^pad[0], second[i]^pad[0]
	}
	if got := ReadSecond(c1, c2, first); string(got) != string(second) {
		t.Fatalf("got %q, want %q", got, second)
	}
}
