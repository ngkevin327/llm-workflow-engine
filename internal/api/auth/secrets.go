package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"sync"
)

// SecretStore encrypts tenant API key material at rest.
type SecretStore struct {
	mu  sync.RWMutex
	gcm cipher.AEAD
	enc map[string]string // tenant_id -> ciphertext b64
}

// NewSecretStore creates an AES-GCM backed secret store.
func NewSecretStore(masterKey []byte) (*SecretStore, error) {
	if len(masterKey) != 32 {
		return nil, errors.New("master key must be 32 bytes")
	}
	block, err := aes.NewCipher(masterKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &SecretStore{gcm: gcm, enc: make(map[string]string)}, nil
}

// Put encrypts and stores an API key for a tenant.
func (s *SecretStore) Put(tenantID, apiKey string) error {
	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	ciphertext := s.gcm.Seal(nonce, nonce, []byte(apiKey), nil)
	s.mu.Lock()
	s.enc[tenantID] = base64.StdEncoding.EncodeToString(ciphertext)
	s.mu.Unlock()
	return nil
}

// Get decrypts a stored API key.
func (s *SecretStore) Get(tenantID string) (string, error) {
	s.mu.RLock()
	raw, ok := s.enc[tenantID]
	s.mu.RUnlock()
	if !ok {
		return "", errors.New("secret not found")
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	nonceSize := s.gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	plain, err := s.gcm.Open(nil, data[:nonceSize], data[nonceSize:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
