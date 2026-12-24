package envicrypto

// X-Wing, from draft-connolly-cfrg-xwing-kem-11. The standard library has both halves, ML-KEM-768 and X25519,
// but no public function for the pair, so this file joins them exactly as the draft says. TypeScript and Rust
// use a library for this part. The draft's own test vectors check all three.

import (
	"crypto/ecdh"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/sha3"
	"slices"
)

const (
	xwingPrivate    = 32
	xwingPublic     = mlkem.EncapsulationKeySize768 + 32
	xwingCiphertext = mlkem.CiphertextSize768 + 32
	xwingLabel      = `\.//^\`
)

type xwingPair struct {
	mlkem  *mlkem.DecapsulationKey768
	x25519 *ecdh.PrivateKey
	public []byte
}

// expandXWing makes both private keys from the 32 random bytes that are stored.
func expandXWing(privateKey []byte) (xwingPair, error) {
	if err := checkLength(privateKey, xwingPrivate, "private key"); err != nil {
		return xwingPair{}, err
	}
	expanded := sha3.SumSHAKE256(privateKey, 96)
	m, err := mlkem.NewDecapsulationKey768(expanded[:64])
	if err != nil {
		return xwingPair{}, err
	}
	x, err := ecdh.X25519().NewPrivateKey(expanded[64:])
	if err != nil {
		return xwingPair{}, err
	}
	return xwingPair{m, x, slices.Concat(m.EncapsulationKey().Bytes(), x.PublicKey().Bytes())}, nil
}

// encapsulate makes a shared secret for a public key, and the ciphertext that carries it there.
func encapsulate(publicKey []byte) (shared, ciphertext []byte, err error) {
	m, err := mlkem.NewEncapsulationKey768(publicKey[:mlkem.EncapsulationKeySize768])
	if err != nil {
		return nil, nil, err
	}
	theirs, err := ecdh.X25519().NewPublicKey(publicKey[mlkem.EncapsulationKeySize768:])
	if err != nil {
		return nil, nil, err
	}
	ephemeral, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	fromX25519, err := ephemeral.ECDH(theirs)
	if err != nil {
		return nil, nil, err
	}
	fromMLKEM, sent := m.Encapsulate()
	ours := ephemeral.PublicKey().Bytes()
	return combine(fromMLKEM, fromX25519, ours, theirs.Bytes()), slices.Concat(sent, ours), nil
}

// decapsulate gets the shared secret back out of the ciphertext.
func (p xwingPair) decapsulate(ciphertext []byte) ([]byte, error) {
	fromMLKEM, err := p.mlkem.Decapsulate(ciphertext[:mlkem.CiphertextSize768])
	if err != nil {
		return nil, err
	}
	ephemeral, err := ecdh.X25519().NewPublicKey(ciphertext[mlkem.CiphertextSize768:])
	if err != nil {
		return nil, err
	}
	fromX25519, err := p.x25519.ECDH(ephemeral)
	if err != nil {
		return nil, err
	}
	return combine(fromMLKEM, fromX25519, ephemeral.Bytes(), p.x25519.PublicKey().Bytes()), nil
}

// combine hashes both secrets into one, so knowing only one of them is useless.
func combine(fromMLKEM, fromX25519, ephemeral, public []byte) []byte {
	sum := sha3.Sum256(slices.Concat(fromMLKEM, fromX25519, ephemeral, public, []byte(xwingLabel)))
	return sum[:]
}
