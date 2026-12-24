//go:build !answer

// Package exercise: a key exchange that an attacker in the middle can't join.
package exercise

import (
	"crypto/ecdh"
	"crypto/ed25519"
)

// Offer is what one side sends: a fresh X25519 public key, and a signature that says whose it is.
type Offer struct{ PublicKey, Signature []byte }

// MakeOffer signs a fresh public key. Sign it with a label in front, such as "myapp/exchange/v1|", so that this signature
// can never be mistaken for a signature on something else.
func MakeOffer(identity ed25519.PrivateKey, fresh *ecdh.PrivateKey) Offer {
	return Offer{} // your code here
}

// SharedSecret checks that the offer was signed by the person we expect, and only then does the exchange.
// Return an error if it wasn't.
func SharedSecret(theirIdentity ed25519.PublicKey, offer Offer, fresh *ecdh.PrivateKey) ([]byte, error) {
	return nil, nil // your code here
}
