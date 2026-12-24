//go:build answer

package exercise

const (
	Q = 97
	N = 4
)

type Row struct {
	A [N]int
	B int
}

func Encrypt(public []Row, pick []bool, bit int) (u [N]int, v int) {
	v = bit * (Q / 2)
	for i, row := range public {
		if pick[i] {
			for j := range N {
				u[j] = (u[j] + row.A[j]) % Q
			}
			v = (v + row.B) % Q
		}
	}
	return u, v
}

// Decrypt: with 20 rows and errors of at most 1, what is left is never more than 20 away from 0 or 48.
func Decrypt(secret, u [N]int, v int) int {
	left := v
	for i := range N {
		left -= u[i] * secret[i]
	}
	left = (left%Q + Q) % Q
	if left > Q/4 && left < 3*Q/4 {
		return 1
	}
	return 0
}
