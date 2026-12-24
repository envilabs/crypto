// Package exercise: change the data key of a shared project.
package exercise

import (
	"fmt"

	envicrypto "github.com/envilabs/crypto/go"
)

// Project is what the database holds. Nothing in it opens without a private key.
type Project struct {
	Name      string
	Version   int               // goes up by one with each new data key
	Secrets   map[string][]byte // encrypted with the data key
	Envelopes map[string][]byte // the data key, sealed to each member
}

// The contexts. The version is part of the envelope's, so an old envelope can't be put back.
func secretContext(project, name string) string { return "secret|" + project + "|" + name }
func envelopeContext(project string, version int) string {
	return fmt.Sprintf("envelope|%s|%d", project, version)
}

// New makes a project with one member.
func New(name, member string, publicKey []byte, secrets map[string]string) (Project, error) {
	p := Project{Name: name, Version: 1, Secrets: map[string][]byte{}, Envelopes: map[string][]byte{}}
	dataKey := envicrypto.NewKey()
	for key, value := range secrets {
		box, err := envicrypto.Encrypt(dataKey, []byte(value), secretContext(name, key))
		if err != nil {
			return Project{}, err
		}
		p.Secrets[key] = box
	}
	envelope, err := envicrypto.Seal(publicKey, dataKey, envelopeContext(name, p.Version))
	p.Envelopes[member] = envelope
	return p, err
}

// Read opens every secret for one member.
func (p Project) Read(member string, privateKey []byte) (map[string]string, error) {
	dataKey, err := envicrypto.Open(privateKey, p.Envelopes[member], envelopeContext(p.Name, p.Version))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for key, box := range p.Secrets {
		value, err := envicrypto.Decrypt(dataKey, box, secretContext(p.Name, key))
		if err != nil {
			return nil, err
		}
		out[key] = string(value)
	}
	return out, nil
}
