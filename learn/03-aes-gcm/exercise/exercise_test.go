package exercise

import (
	"bytes"
	"testing"

	envicrypto "github.com/envilabs/crypto/go"
)

func TestYourBoxes(t *testing.T) {
	key, message := envicrypto.NewKey(), []byte("hello")
	yours, err := Encrypt(key, message, "note|1")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := envicrypto.Decrypt(key, yours, "note|1"); err != nil || !bytes.Equal(got, message) {
		t.Fatalf("the library can't open your box: %v", err)
	}
	theirs, err := envicrypto.Encrypt(key, message, "note|1")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Decrypt(key, theirs, "note|1"); err != nil || !bytes.Equal(got, message) {
		t.Fatalf("you can't open the library's box: %v", err)
	}
	again, _ := Encrypt(key, message, "note|1")
	if bytes.Equal(yours[:12], again[:12]) {
		t.Fatal("you used the same nonce twice")
	}
	if _, err := Decrypt(key, theirs, "note|2"); err == nil {
		t.Fatal("the box opened with another context")
	}
	for n := range len(theirs) {
		if _, err := Decrypt(key, theirs[:n], "note|1"); err == nil {
			t.Fatal("a box that was cut short opened")
		}
	}
}
