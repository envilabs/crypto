//go:build answer

package exercise

// BreakCaesar finds the most common letter and assumes that it was E.
func BreakCaesar(ciphertext string) int {
	var count [26]int
	for _, r := range ciphertext {
		if r >= 'A' && r <= 'Z' {
			count[r-'A']++
		}
	}
	most := 0
	for letter, n := range count {
		if n > count[most] {
			most = letter
		}
	}
	return (most - int('E'-'A') + 26) % 26
}

// ReadSecond uses c1 XOR c2 = first XOR second.
func ReadSecond(c1, c2, first []byte) []byte {
	second := make([]byte, len(c1))
	for i := range second {
		second[i] = c1[i] ^ c2[i] ^ first[i]
	}
	return second
}
