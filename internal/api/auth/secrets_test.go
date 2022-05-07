package auth

import (
	"testing"
)

func TestSecretStore_roundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	s, err := NewSecretStore(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put("tenant-1", "sk_live_test"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get("tenant-1")
	if err != nil || got != "sk_live_test" {
		t.Fatalf("got %q err %v", got, err)
	}
}
