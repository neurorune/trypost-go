package secret

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func testKey() []byte {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	return key
}

func TestRoundTrip(t *testing.T) {
	t.Parallel()
	c, err := New(testKey())
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := c.Encrypt("xoxb-secret", "channel-1")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("xoxb-secret")) {
		t.Fatal("ciphertext contains the plaintext")
	}
	plain, err := c.Decrypt(sealed, "channel-1")
	if err != nil {
		t.Fatal(err)
	}
	if plain != "xoxb-secret" {
		t.Fatalf("got %q", plain)
	}
}

func TestNonceIsRandom(t *testing.T) {
	t.Parallel()
	c, _ := New(testKey())
	a, _ := c.Encrypt("same", "aad")
	b, _ := c.Encrypt("same", "aad")
	if bytes.Equal(a, b) {
		t.Fatal("two encryptions of the same value must differ")
	}
}

func TestAADBindingAndTampering(t *testing.T) {
	t.Parallel()
	c, _ := New(testKey())
	sealed, _ := c.Encrypt("token", "channel-1")
	if _, err := c.Decrypt(sealed, "channel-2"); err == nil {
		t.Fatal("ciphertext must not decrypt under a different AAD")
	}
	sealed[len(sealed)-1] ^= 0xff
	if _, err := c.Decrypt(sealed, "channel-1"); err == nil {
		t.Fatal("tampered ciphertext must fail authentication")
	}
}

func TestWrongKey(t *testing.T) {
	t.Parallel()
	c, _ := New(testKey())
	other := testKey()
	other[0] ^= 0xff
	c2, _ := New(other)
	sealed, _ := c.Encrypt("token", "id")
	if _, err := c2.Decrypt(sealed, "id"); err == nil {
		t.Fatal("decrypting with the wrong key must fail")
	}
}

func TestKeyLength(t *testing.T) {
	t.Parallel()
	if _, err := New(make([]byte, 16)); err == nil {
		t.Fatal("a 16-byte key must be rejected")
	}
}

func TestEncodeGenerate(t *testing.T) {
	t.Parallel()
	key, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	if len(key) != 32 {
		t.Fatalf("want 32 bytes, got %d", len(key))
	}
	encoded := EncodeKey(key)
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, key) {
		t.Fatal("encoded key did not round-trip")
	}
}
