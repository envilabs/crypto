package exercise

import "testing"

func TestSmallDiffieHellman(t *testing.T) {
	if got := Power(5, 6, 23); got != 8 {
		t.Fatalf("5^6 mod 23 = %d, want 8", got)
	}
	const prime, base = 7919, 7
	for _, secrets := range [][2]int{{6, 15}, {1234, 5678}, {7000, 42}} {
		ada, ben := secrets[0], secrets[1]
		fromAda, fromBen := PublicKey(ada, base, prime), PublicKey(ben, base, prime)
		one, two := SharedSecret(ada, fromBen, prime), SharedSecret(ben, fromAda, prime)
		if one != two || one == 0 {
			t.Fatalf("Ada got %d and Ben got %d", one, two)
		}
		if found := Break(fromAda, base, prime); Power(base, found, prime) != fromAda || SharedSecret(found, fromBen, prime) != one {
			t.Fatalf("Break found %d, which doesn't work", found)
		}
	}
}
