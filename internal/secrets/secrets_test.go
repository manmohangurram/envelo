package secrets

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	cipher, err := New([]byte("0123456789012345678901234567890123"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	encrypted, err := cipher.Encrypt("app-password-2483")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if !IsEncrypted(encrypted) {
		t.Fatalf("ciphertext is missing its prefix: %s", encrypted)
	}
	if strings.Contains(encrypted, "app-password") {
		t.Fatal("ciphertext contains the plaintext")
	}

	plain, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if plain != "app-password-2483" {
		t.Fatalf("Decrypt = %q", plain)
	}
}

func TestDecryptLeavesPlainValuesAlone(t *testing.T) {
	cipher, err := New([]byte("0123456789012345678901234567890123"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got, err := cipher.Decrypt("not-encrypted"); err != nil || got != "not-encrypted" {
		t.Fatalf("Decrypt(plain) = %q, %v", got, err)
	}
}

func TestWrongKeyFailsLoudly(t *testing.T) {
	one, err := New([]byte("0123456789012345678901234567890123"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	two, err := New([]byte("another-key-that-is-also-32-bytes"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	encrypted, err := one.Encrypt("secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := two.Decrypt(encrypted); err == nil {
		t.Fatal("a different key decrypted the value")
	}
}

func TestTamperedCiphertextFails(t *testing.T) {
	cipher, err := New([]byte("0123456789012345678901234567890123"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	encrypted, err := cipher.Encrypt("secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(encrypted, prefix))
	if err != nil {
		t.Fatalf("decoding ciphertext: %v", err)
	}
	raw[len(raw)-1] ^= 0x01
	tampered := prefix + base64.RawURLEncoding.EncodeToString(raw)
	if _, err := cipher.Decrypt(tampered); err == nil {
		t.Fatal("a tampered value decrypted")
	}
}

func TestShortKeyIsRejected(t *testing.T) {
	if _, err := New([]byte("too-short")); err == nil {
		t.Fatal("a short key was accepted")
	}
}
