package envicrypto

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// hexBytes reads a hex string from the vectors as bytes.
type hexBytes []byte

func (b *hexBytes) UnmarshalText(text []byte) (err error) {
	*b, err = hex.DecodeString(string(text))
	return err
}

type boxVector struct {
	MadeBy, Why, Context       string
	Key, PrivateKey, PublicKey hexBytes
	Plaintext, Box             hexBytes
}

func readVectors(t *testing.T) (v struct {
	XWing  []struct{ PrivateKey, PublicKey, Ciphertext, SharedSecret hexBytes }
	Derive []struct {
		Secret, Key hexBytes
		Purpose     string
	}
	Password []struct {
		Password  string
		Salt, Key hexBytes
		Cost      Cost
	}
	Encrypt, Seal, BadPublicKeys, BadBoxes []boxVector
}) {
	t.Helper()
	file, err := os.ReadFile("../vectors/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(file, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.XWing) == 0 || len(v.Derive) == 0 || len(v.Password) == 0 || len(v.Encrypt) == 0 || len(v.Seal) == 0 || len(v.BadPublicKeys) == 0 || len(v.BadBoxes) == 0 {
		t.Fatal("a group of vectors is missing")
	}
	return v
}

func same(t *testing.T, what string, got, want []byte, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s: got %x, want %x", what, got, want)
	}
}

func refused(t *testing.T, what string, err error) {
	t.Helper()
	if !errors.Is(err, ErrCannotOpen) {
		t.Fatalf("%s: got %v, want ErrCannotOpen", what, err)
	}
}

func flip(b []byte, at int) []byte {
	out := bytes.Clone(b)
	out[at] ^= 1
	return out
}

func TestSharedVectors(t *testing.T) {
	v := readVectors(t)
	for _, x := range v.XWing {
		public, err := PublicKeyOf(x.PrivateKey)
		same(t, "X-Wing public key", public, x.PublicKey, err)
		pair, err := expandXWing(x.PrivateKey)
		if err != nil {
			t.Fatal(err)
		}
		shared, err := pair.decapsulate(x.Ciphertext)
		same(t, "X-Wing shared secret", shared, x.SharedSecret, err)
	}
	for _, d := range v.Derive {
		key, err := DeriveKey(d.Secret, d.Purpose)
		same(t, d.Purpose, key, d.Key, err)
	}
	for _, p := range v.Password {
		key, err := KeyFromPassword(p.Password, p.Salt, p.Cost)
		same(t, p.Password, key, p.Key, err)
	}
	for _, b := range v.Encrypt {
		plain, err := Decrypt(b.Key, b.Box, b.Context)
		same(t, "encrypted by "+b.MadeBy, plain, b.Plaintext, err)
	}
	for _, b := range v.Seal {
		plain, err := Open(b.PrivateKey, b.Box, b.Context)
		same(t, "sealed by "+b.MadeBy, plain, b.Plaintext, err)
	}
	for _, b := range v.BadPublicKeys {
		if _, err := Seal(b.PublicKey, []byte("x"), "c"); err == nil || !strings.Contains(err.Error(), "isn't valid") {
			t.Fatalf("%s: got %v", b.Why, err)
		}
	}
	for _, b := range v.BadBoxes {
		_, err := Open(b.PrivateKey, b.Box, b.Context)
		refused(t, b.Why, err)
	}
}

func TestChangedBoxesNeverOpen(t *testing.T) {
	key := NewKey()
	box, err := Encrypt(key, []byte("hello"), "c")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Decrypt(key, box, "c")
	same(t, "round trip", plain, []byte("hello"), err)
	for at := range box {
		_, err := Decrypt(key, flip(box, at), "c")
		refused(t, "changed byte", err)
		_, err = Decrypt(key, box[:at], "c")
		refused(t, "cut short", err)
	}
	_, err = Decrypt(NewKey(), box, "c")
	refused(t, "wrong key", err)
	_, err = Decrypt(key, box, "d")
	refused(t, "wrong context", err)

	private, public, err := NewKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if box, err = Seal(public, []byte("hello"), "c"); err != nil {
		t.Fatal(err)
	}
	plain, err = Open(private, box, "c")
	same(t, "sealed round trip", plain, []byte("hello"), err)
	// Every byte: the header, both halves of the ciphertext, the nonce, the box and its tag.
	for at := range box {
		_, err := Open(private, flip(box, at), "c")
		refused(t, "changed byte", err)
		_, err = Open(private, box[:at], "c")
		refused(t, "cut short", err)
	}
	other, _, _ := NewKeyPair()
	_, err = Open(other, box, "c")
	refused(t, "wrong private key", err)
	_, err = Open(private, box, "d")
	refused(t, "wrong context", err)
}

func TestWrongArgumentsAreRefused(t *testing.T) {
	private, public, _ := NewKeyPair()
	_, emptyContext := Encrypt(NewKey(), nil, "")
	_, badContext := Encrypt(NewKey(), nil, "\xff")
	_, shortKey := Encrypt(make([]byte, 16), nil, "c")
	_, sealEmpty := Seal(public, nil, "")
	_, shortPublic := Seal(public[1:], nil, "c")
	_, shortPrivate := Open(private[1:], nil, "c")
	_, shortSecret := DeriveKey([]byte("too short"), "p")
	_, noPurpose := DeriveKey(NewKey(), "")
	_, noPassword := KeyFromPassword("", NewSalt(), DefaultCost())
	_, shortSalt := KeyFromPassword("p", make([]byte, 8), DefaultCost())
	_, weak := KeyFromPassword("p", NewSalt(), Cost{1024, 3, 1})
	_, noCost := KeyFromPassword("p", NewSalt(), Cost{})
	_, huge := KeyFromPassword("p", NewSalt(), Cost{1 << 21, 3, 1})
	for want, err := range map[string]error{
		"context must not be empty": emptyContext, "context must be valid Unicode": badContext, "key must be 32 bytes": shortKey,
		"context must not be": sealEmpty, "public key must be 1216 bytes": shortPublic, "private key must be 32 bytes": shortPrivate,
		"at least 16 bytes": shortSecret, "purpose must not be empty": noPurpose, "password must not be empty": noPassword,
		"salt must be 16 bytes": shortSalt, "memory must be from": weak, "memory must be": noCost, "memory must": huge,
	} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
