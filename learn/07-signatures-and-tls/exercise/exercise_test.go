package exercise

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func person(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey, *ecdh.PrivateKey) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return public, private, fresh
}

func TestExchange(t *testing.T) {
	adaPublic, adaPrivate, adaFresh := person(t)
	benPublic, benPrivate, benFresh := person(t)
	_, attacker, attackerFresh := person(t)

	fromAda, fromBen := MakeOffer(adaPrivate, adaFresh), MakeOffer(benPrivate, benFresh)
	one, err := SharedSecret(benPublic, fromBen, adaFresh)
	if err != nil {
		t.Fatal(err)
	}
	two, err := SharedSecret(adaPublic, fromAda, benFresh)
	if err != nil {
		t.Fatal(err)
	}
	if len(one) == 0 || !bytes.Equal(one, two) {
		t.Fatal("Ada and Ben didn't get the same secret")
	}

	if _, err := SharedSecret(benPublic, MakeOffer(attacker, attackerFresh), adaFresh); err == nil {
		t.Error("Ada accepted the attacker's own signature")
	}
	swapped := Offer{attackerFresh.PublicKey().Bytes(), fromBen.Signature}
	if _, err := SharedSecret(benPublic, swapped, adaFresh); err == nil {
		t.Error("Ada accepted the attacker's key with Ben's signature")
	}
}

func TestSignatureHasALabel(t *testing.T) {
	public, private, fresh := person(t)
	offer := MakeOffer(private, fresh)
	if ed25519.Verify(public, offer.PublicKey, offer.Signature) {
		t.Error("the signature covers only the key: put a label in front")
	}
}
