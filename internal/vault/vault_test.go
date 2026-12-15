package vault

import (
	"errors"
	"reflect"
	"testing"

	"github.com/99designs/keyring"
)

func TestStoreRoundTrip(t *testing.T) {
	ring := &memoryRing{items: map[string]keyring.Item{
		"other-app": {Key: "other-app"},
	}}
	v := store{open: func(keyring.Config) (keyring.Keyring, error) { return ring, nil }}
	want := Credential{Service: "example", Username: "alice", Password: "fake secret", Session: "https://example.test"}
	if err := v.save(want); err != nil {
		t.Fatal(err)
	}
	if _, ok := ring.items["keymanager:example"]; !ok {
		t.Fatal("credential lacks the application namespace")
	}
	got, err := v.load("example")
	if err != nil || got != want {
		t.Fatalf("credential did not round-trip, error: %v", err)
	}
	want.Password = "new fake secret"
	if err := v.save(want); err != nil {
		t.Fatal(err)
	}
	got, err = v.load("example")
	if err != nil || got != want {
		t.Fatalf("credential was not updated, error: %v", err)
	}
	services, err := v.listServices()
	if err != nil || !reflect.DeepEqual(services, []string{"example"}) {
		t.Fatalf("unexpected services %v, error: %v", services, err)
	}
}

func TestStoreErrors(t *testing.T) {
	failure := errors.New("backend unavailable")
	ring := &memoryRing{items: map[string]keyring.Item{
		"keymanager:broken": {Data: []byte("invalid JSON")},
	}}
	v := store{open: func(keyring.Config) (keyring.Keyring, error) { return ring, nil }}
	if _, err := v.load("missing"); !errors.Is(err, keyring.ErrKeyNotFound) {
		t.Fatalf("expected missing item error, got %v", err)
	}
	if _, err := v.load("broken"); err == nil {
		t.Fatal("expected invalid JSON error")
	}
	ring.err = failure
	if err := v.save(Credential{}); !errors.Is(err, failure) {
		t.Fatalf("expected write error, got %v", err)
	}
	if _, err := v.listServices(); !errors.Is(err, failure) {
		t.Fatalf("expected list error, got %v", err)
	}

	v.open = func(keyring.Config) (keyring.Keyring, error) { return nil, failure }
	if err := v.save(Credential{}); !errors.Is(err, failure) {
		t.Fatalf("expected open error from save, got %v", err)
	}
	if _, err := v.load("missing"); !errors.Is(err, failure) {
		t.Fatalf("expected open error from load, got %v", err)
	}
	if _, err := v.listServices(); !errors.Is(err, failure) {
		t.Fatalf("expected open error from list, got %v", err)
	}
}

type memoryRing struct {
	keyring.Keyring
	items map[string]keyring.Item
	err   error
}

func (r *memoryRing) Set(item keyring.Item) error {
	if r.err != nil {
		return r.err
	}
	r.items[item.Key] = item
	return nil
}

func (r *memoryRing) Get(key string) (keyring.Item, error) {
	item, ok := r.items[key]
	if !ok {
		return item, keyring.ErrKeyNotFound
	}
	return item, nil
}

func (r *memoryRing) Keys() ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	keys := make([]string, 0, len(r.items))
	for key := range r.items {
		keys = append(keys, key)
	}
	return keys, nil
}

func TestStoreRemove(t *testing.T) {
	ring := &memoryRing{items: map[string]keyring.Item{
		"keymanager:example": {},
		"example":            {},
	}}
	v := store{open: func(keyring.Config) (keyring.Keyring, error) { return ring, nil }}

	if err := v.remove("example"); err != nil {
		t.Fatal(err)
	}
	if _, ok := ring.items["keymanager:example"]; ok {
		t.Fatal("credential was not removed")
	}
	if _, ok := ring.items["example"]; !ok {
		t.Fatal("entry outside the KeyManager namespace was removed")
	}

	if err := v.remove("example"); !errors.Is(err, keyring.ErrKeyNotFound) {
		t.Fatalf("expected missing service error, got %v", err)
	}

	ring.items["keymanager:example"] = keyring.Item{}
	failure := errors.New("keyring unavailable")
	ring.err = failure
	if err := v.remove("example"); !errors.Is(err, failure) {
		t.Fatalf("expected remove error, got %v", err)
	}
	v.open = func(keyring.Config) (keyring.Keyring, error) { return nil, failure }
	if err := v.remove("example"); !errors.Is(err, failure) {
		t.Fatalf("expected open error, got %v", err)
	}
}

func (r *memoryRing) Remove(key string) error {
	if r.err != nil {
		return r.err
	}
	delete(r.items, key)
	return nil
}
