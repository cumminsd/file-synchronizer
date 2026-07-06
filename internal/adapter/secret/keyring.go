package secret

import (
	"github.com/zalando/go-keyring"
	"synchronizer/internal/port"
)

const serviceName = "file-synchronizer"

type KeyringStore struct{}

func NewKeyringStore() port.SecretStore {
	return &KeyringStore{}
}

func (s *KeyringStore) Store(ref string, secret string) error {
	return keyring.Set(serviceName, ref, secret)
}

func (s *KeyringStore) Fetch(ref string) (string, error) {
	return keyring.Get(serviceName, ref)
}

func (s *KeyringStore) Delete(ref string) error {
	return keyring.Delete(serviceName, ref)
}
