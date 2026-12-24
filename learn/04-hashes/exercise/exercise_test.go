package exercise

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"testing"

	envicrypto "github.com/envilabs/crypto/go"
)

func TestHKDF(t *testing.T) {
	secret := envicrypto.NewKey()
	for _, purpose := range []string{"myapp/files/v1", "myapp/messages/v1"} {
		want, err := envicrypto.DeriveKey(secret, purpose)
		if err != nil {
			t.Fatal(err)
		}
		if got := HKDF(secret, purpose); !bytes.Equal(got, want) {
			t.Errorf("%s: got %x, want %x", purpose, got, want)
		}
	}
}

func TestCheckWebhook(t *testing.T) {
	key, body := envicrypto.NewKey(), []byte(`{"paid":true}`)
	h := hmac.New(sha256.New, key)
	h.Write(body)
	tag := h.Sum(nil)
	if !CheckWebhook(key, body, tag) {
		t.Error("refused a real webhook")
	}
	if CheckWebhook(key, []byte(`{"paid":false}`), tag) {
		t.Error("accepted a changed body")
	}
	if CheckWebhook(key, body, tag[:16]) || CheckWebhook(key, body, nil) {
		t.Error("accepted a short tag")
	}
}
