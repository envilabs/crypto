//go:build answer

package exercise

import envicrypto "github.com/envilabs/crypto/go"

func Rekey(old Project, by string, privateKey []byte, members map[string][]byte) (Project, error) {
	secrets, err := old.Read(by, privateKey)
	if err != nil {
		return Project{}, err
	}
	next := Project{Name: old.Name, Version: old.Version + 1, Secrets: map[string][]byte{}, Envelopes: map[string][]byte{}}
	dataKey := envicrypto.NewKey()
	for key, value := range secrets {
		if next.Secrets[key], err = envicrypto.Encrypt(dataKey, []byte(value), secretContext(next.Name, key)); err != nil {
			return Project{}, err
		}
	}
	for member, publicKey := range members {
		if next.Envelopes[member], err = envicrypto.Seal(publicKey, dataKey, envelopeContext(next.Name, next.Version)); err != nil {
			return Project{}, err
		}
	}
	return next, nil
}
