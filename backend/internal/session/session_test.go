package session

import (
	"bytes"
	"strings"
	"testing"
)

func TestCipherRoundTripAndTamper(t *testing.T) {
	c, err := NewCipher(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	enc, err := c.Seal([]byte("refresh-token"), []byte("session:a"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(enc, []byte("refresh-token")) {
		t.Fatal("plaintext visible in ciphertext")
	}
	got, err := c.Open(enc, []byte("session:a"))
	if err != nil || string(got) != "refresh-token" {
		t.Fatalf("round trip failed: %q %v", got, err)
	}
	if _, err := c.Open(enc, []byte("session:b")); err == nil {
		t.Error("ciphertext must not open under another session key")
	}
	enc[len(enc)-1] ^= 1
	if _, err := c.Open(enc, []byte("session:a")); err == nil {
		t.Error("tampered ciphertext must not open")
	}
	if _, err := NewCipher([]byte("short")); err == nil {
		t.Error("short key must be rejected")
	}
}

func TestIDsAndKeys(t *testing.T) {
	a, _ := NewID()
	b, _ := NewID()
	if a == b || !ValidID(a) || ValidID("nope") || ValidID("") {
		t.Fatalf("bad ids %q %q", a, b)
	}
	s, err := NewStore(nil, bytes.Repeat([]byte{1}, 32), []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	k := s.key(a)
	if !strings.HasPrefix(k, "session:") || strings.Contains(k, a) {
		t.Errorf("redis key leaks the session id: %q", k)
	}
	if s.key(a) != k {
		t.Error("key derivation must be deterministic")
	}
}
