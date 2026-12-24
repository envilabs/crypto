//go:build answer

package exercise

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"errors"
)

type Offer struct{ PublicKey, Signature []byte }

func labelled(publicKey []byte) []byte { return append([]byte("myapp/exchange/v1|"), publicKey...) }

func MakeOffer(identity ed25519.PrivateKey, fresh *ecdh.PrivateKey) Offer {
	public := fresh.PublicKey().Bytes()
	return Offer{public, ed25519.Sign(identity, labelled(public))}
}

func SharedSecret(theirIdentity ed25519.PublicKey, offer Offer, fresh *ecdh.PrivateKey) ([]byte, error) {
	if !ed25519.Verify(theirIdentity, labelled(offer.PublicKey), offer.Signature) {
		return nil, errors.New("this key isn't from the person we expect")
	}
	theirs, err := ecdh.X25519().NewPublicKey(offer.PublicKey)
	if err != nil {
		return nil, err
	}
	return fresh.ECDH(theirs)
}
