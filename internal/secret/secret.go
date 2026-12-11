// Package secret implements authenticated encryption for social network
// tokens at rest. AES-256-GCM with a random nonce per value and the account
// identifier as additional authenticated data means a ciphertext copied from
// one row cannot be replayed into another.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// Cipher encrypts and decrypts short secrets.
type Cipher struct {
	aead cipher.AEAD
}

// New builds a Cipher from a 32-byte key.
func New(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// GenerateKey returns a new random 32-byte key.
func GenerateKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

// EncodeKey renders a key for TRYPOST_ENCRYPTION_KEY.
func EncodeKey(key []byte) string {
	return base64.StdEncoding.EncodeToString(key)
}

// Encrypt returns nonce || ciphertext. aad binds the value to a context such
// as the channel ID.
func (c *Cipher) Encrypt(plaintext string, aad string) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), []byte(aad))
	return sealed, nil
}

// Decrypt reverses Encrypt.
func (c *Cipher) Decrypt(value []byte, aad string) (string, error) {
	nonceSize := c.aead.NonceSize()
	if len(value) < nonceSize {
		return "", errors.New("ciphertext is too short")
	}
	nonce, body := value[:nonceSize], value[nonceSize:]
	plain, err := c.aead.Open(nil, nonce, body, []byte(aad))
	if err != nil {
		return "", errors.New("cannot decrypt token: wrong key or corrupted data")
	}
	return string(plain), nil
}
