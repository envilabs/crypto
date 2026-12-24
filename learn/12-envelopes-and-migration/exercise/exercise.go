//go:build !answer

package exercise

import "errors"

// Rekey returns a new Project with a new data key. The old one must not change, in case something fails half way.
//
//   - by and privateKey belong to a member who can read the project now.
//   - members holds the public key of everyone who may read it from now on. Anyone missing is removed.
//
// Steps: read every secret, make a new data key, encrypt every secret with it, raise the version by one, and seal the new
// key to each member. project.go has everything that you need.
func Rekey(old Project, by string, privateKey []byte, members map[string][]byte) (Project, error) {
	return Project{}, errors.New("not written yet")
}
