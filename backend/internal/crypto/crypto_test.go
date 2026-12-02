package crypto

import (
	"bytes"
	"testing"
)

func TestRoundTripAndAAD(t *testing.T) {
	b, err := New(GenerateKey())
	if err != nil {
		t.Fatal(err)
	}
	ct, _ := b.Seal([]byte("sk-ant-secret"), []byte("org-1"))
	if bytes.Contains(ct, []byte("sk-ant")) {
		t.Fatal("plaintext leaked in ciphertext")
	}
	pt, err := b.Open(ct, []byte("org-1"))
	if err != nil || string(pt) != "sk-ant-secret" {
		t.Fatalf("pt=%q err=%v", pt, err)
	}
	if _, err := b.Open(ct, []byte("org-2")); err == nil {
		t.Fatal("decrypted under wrong AAD (cross-tenant)")
	}
	ct[len(ct)-1] ^= 1
	if _, err := b.Open(ct, []byte("org-1")); err == nil {
		t.Fatal("tampered ciphertext accepted")
	}
}

func TestNewRejectsBadKey(t *testing.T) {
	for _, k := range []string{"", "abc", "AAAA"} {
		if _, err := New(k); err == nil {
			t.Fatalf("accepted %q", k)
		}
	}
}

func TestNoncesDiffer(t *testing.T) {
	b, _ := New(GenerateKey())
	a, _ := b.Seal([]byte("x"), nil)
	c, _ := b.Seal([]byte("x"), nil)
	if bytes.Equal(a, c) {
		t.Fatal("nonce reuse")
	}
}
