package exercise

import (
	"maps"
	"testing"

	envicrypto "github.com/envilabs/crypto/go"
)

func TestRekey(t *testing.T) {
	adaPrivate, adaPublic, _ := envicrypto.NewKeyPair()
	benPrivate, benPublic, _ := envicrypto.NewKeyPair()
	secrets := map[string]string{"DATABASE_URL": "postgres://made-up", "API_KEY": "made-up too"}

	first, err := New("shop", "ada", adaPublic, secrets)
	if err != nil {
		t.Fatal(err)
	}
	both, err := Rekey(first, "ada", adaPrivate, map[string][]byte{"ada": adaPublic, "ben": benPublic})
	if err != nil {
		t.Fatal(err)
	}
	for member, private := range map[string][]byte{"ada": adaPrivate, "ben": benPrivate} {
		if got, err := both.Read(member, private); err != nil || !maps.Equal(got, secrets) {
			t.Fatalf("%s can't read the project: %v", member, err)
		}
	}
	if got, err := first.Read("ada", adaPrivate); err != nil || !maps.Equal(got, secrets) || first.Version != 1 {
		t.Fatal("the old project was changed")
	}

	// Ben leaves, but he kept the data key.
	kept, err := envicrypto.Open(benPrivate, both.Envelopes["ben"], envelopeContext("shop", both.Version))
	if err != nil {
		t.Fatal(err)
	}
	after, err := Rekey(both, "ada", adaPrivate, map[string][]byte{"ada": adaPublic})
	if err != nil {
		t.Fatal(err)
	}
	if after.Version != 3 {
		t.Errorf("version is %d, want 3", after.Version)
	}
	if _, found := after.Envelopes["ben"]; found {
		t.Error("Ben still has an envelope")
	}
	if len(after.Secrets) != len(secrets) {
		t.Errorf("%d secrets left, want %d", len(after.Secrets), len(secrets))
	}
	for key, box := range after.Secrets {
		if _, err := envicrypto.Decrypt(kept, box, secretContext("shop", key)); err == nil {
			t.Errorf("Ben's old data key still opens %s: did you make a new one?", key)
		}
	}
	if _, err := Rekey(after, "ben", benPrivate, nil); err == nil {
		t.Error("Ben could change the project after he left")
	}
}
