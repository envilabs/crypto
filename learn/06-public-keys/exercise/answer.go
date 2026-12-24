//go:build answer

package exercise

func Power(base, exponent, prime int) int {
	result := 1
	for range exponent {
		result = result * base % prime
	}
	return result
}

func PublicKey(secret, base, prime int) int { return Power(base, secret, prime) }

func SharedSecret(secret, theirPublicKey, prime int) int { return Power(theirPublicKey, secret, prime) }

// Break takes longer in step with the size of the prime. Add one digit and it takes ten times as long.
func Break(publicKey, base, prime int) int {
	value := 1
	for secret := 1; secret < prime; secret++ {
		value = value * base % prime
		if value == publicKey {
			return secret
		}
	}
	return 0
}
