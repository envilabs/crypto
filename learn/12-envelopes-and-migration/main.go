// Chapter 12: an attacker with an old copy of the database, against the wrong fix and the right one.
package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	"slices"

	envicrypto "github.com/envilabs/crypto/go"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// sealOld is the kind of envelope that Shor breaks: X25519 alone, then AES-GCM.
func sealOld(to *ecdh.PublicKey, plaintext []byte, context string) []byte {
	ephemeral := must(ecdh.X25519().GenerateKey(rand.Reader))
	key := must(envicrypto.DeriveKey(must(ephemeral.ECDH(to)), "old-envelope"))
	return slices.Concat(ephemeral.PublicKey().Bytes(), must(envicrypto.Encrypt(key, plaintext, context)))
}

func openOld(private *ecdh.PrivateKey, box []byte, context string) []byte {
	ephemeral := must(ecdh.X25519().NewPublicKey(box[:32]))
	key := must(envicrypto.DeriveKey(must(private.ECDH(ephemeral)), "old-envelope"))
	return must(envicrypto.Decrypt(key, box[32:], context))
}

func try(what string, key, box []byte, context string) {
	plaintext, err := envicrypto.Decrypt(key, box, context)
	if err != nil {
		fmt.Printf("  %-28s stays closed\n", what)
		return
	}
	fmt.Printf("  %-28s OPENS: %s\n", what, plaintext)
}

func main() {
	const secret, envelope = "shop|DATABASE_URL", "shop|data key"
	ada := must(ecdh.X25519().GenerateKey(rand.Reader))
	dataKey := envicrypto.NewKey()

	// Last year. The attacker copies the database.
	oldEnvelope := sealOld(ada.PublicKey(), dataKey, envelope)
	oldSecret := must(envicrypto.Encrypt(dataKey, []byte("password from last year"), secret))

	// This year. Ada gets a new key pair, not made from her old one.
	adaPrivate, adaPublic, err := envicrypto.NewKeyPair()
	if err != nil {
		panic(err)
	}

	// The wrong fix: the same data key in a new envelope.
	must(envicrypto.Seal(adaPublic, dataKey, envelope))
	afterWrongFix := must(envicrypto.Encrypt(dataKey, []byte("password from this year"), secret))

	// The right fix: a new data key.
	newKey := envicrypto.NewKey()
	newEnvelope := must(envicrypto.Seal(adaPublic, newKey, envelope))
	afterRightFix := must(envicrypto.Encrypt(newKey, []byte("password from this year"), secret))

	// One day the attacker has a quantum computer, and gets Ada's old private key from her old public key.
	stolen := openOld(ada, oldEnvelope, envelope)
	fmt.Println("The attacker opens the old envelope, and has last year's data key.")
	try("last year's secret", stolen, oldSecret, secret)
	try("this year's, wrong fix", stolen, afterWrongFix, secret)
	try("this year's, right fix", stolen, afterRightFix, secret)
	fmt.Println("\nOnly changing last year's password at the database itself makes that old copy worthless.")

	key := must(envicrypto.Open(adaPrivate, newEnvelope, envelope))
	fmt.Printf("\nAda still reads: %s\n", must(envicrypto.Decrypt(key, afterRightFix, secret)))
}
