package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestVault_EncryptDecrypt(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "vault_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	keyPath := filepath.Join(tempDir, ".vault.key")
	v, err := NewVaultWithKeyFile(keyPath)
	if err != nil {
		t.Fatalf("Failed to initialize vault: %v", err)
	}

	secret := []byte(`{"apiKey": "sk-secret-12345", "token": "Bearer abcxyz"}`)

	encrypted, err := v.Encrypt(secret)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if encrypted == "" {
		t.Fatal("Encrypted string is empty")
	}

	decrypted, err := v.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if !bytes.Equal(decrypted, secret) {
		t.Fatalf("Expected decrypted bytes %s, got %s", string(secret), string(decrypted))
	}

	// Test reload with same key file
	v2, err := NewVaultWithKeyFile(keyPath)
	if err != nil {
		t.Fatalf("Failed to reload vault: %v", err)
	}

	decrypted2, err := v2.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decryption with reloaded vault failed: %v", err)
	}

	if !bytes.Equal(decrypted2, secret) {
		t.Fatalf("Mismatch with reloaded vault: %s vs %s", string(secret), string(decrypted2))
	}
}

func TestVaultKeepsInvalidKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".vault.key")
	key := []byte("incomplete key")
	if err := os.WriteFile(path, key, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewVaultWithKeyFile(path); err == nil {
		t.Fatal("An invalid key must return an error")
	}
	stored, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(stored, key) {
		t.Fatal("The existing key file must stay unchanged")
	}
}
