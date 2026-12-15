package vault

import (
	"encoding/json"
	"runtime"
	"strings"

	"github.com/99designs/keyring"
)

type Credential struct {
	Service  string `json:"service"`
	Username string `json:"username"`
	Password string `json:"password"`
	Session  string `json:"session,omitempty"`
}

const keyPrefix = "keymanager:"

type store struct {
	open func(keyring.Config) (keyring.Keyring, error)
}

var defaultStore = store{open: keyring.Open}

func (s store) openRing() (keyring.Keyring, error) {
	config := keyring.Config{
		ServiceName: "keymanager",
	}
	if runtime.GOOS == "linux" {
		config.AllowedBackends = []keyring.BackendType{keyring.SecretServiceBackend}
		config.LibSecretCollectionName = "login"
	}
	return s.open(config)
}

func Save(cred Credential) error {
	return defaultStore.save(cred)
}

func (s store) save(cred Credential) error {
	ring, err := s.openRing()
	if err != nil {
		return err
	}

	data, err := json.Marshal(cred)
	if err != nil {
		return err
	}

	return ring.Set(keyring.Item{
		Key:   keyPrefix + cred.Service,
		Data:  data,
		Label: "kmng: " + cred.Service,
	})
}

func Load(service string) (Credential, error) {
	return defaultStore.load(service)
}

func (s store) load(service string) (Credential, error) {
	var cred Credential
	ring, err := s.openRing()
	if err != nil {
		return cred, err
	}

	item, err := ring.Get(keyPrefix + service)
	if err != nil {
		return cred, err
	}

	err = json.Unmarshal(item.Data, &cred)
	return cred, err
}

func ListServices() ([]string, error) {
	return defaultStore.listServices()
}

func (s store) listServices() ([]string, error) {
	ring, err := s.openRing()
	if err != nil {
		return nil, err
	}

	keys, err := ring.Keys()
	if err != nil {
		return nil, err
	}
	var services []string
	for _, key := range keys {
		if service, ok := strings.CutPrefix(key, keyPrefix); ok {
			services = append(services, service)
		}
	}
	return services, nil
}

func Remove(service string) error {
	return defaultStore.remove(service)
}

func (s store) remove(service string) error {
	ring, err := s.openRing()
	if err != nil {
		return err
	}

	key := keyPrefix + service
	if _, err := ring.Get(key); err != nil {
		return err
	}
	return ring.Remove(key)
}
