package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Vault xử lý mã hóa và giải mã dữ liệu bảo mật (Credentials) bằng AES-256-GCM
type Vault struct {
	key []byte
}

// NewVault khởi tạo Vault với một khóa 32 bytes
func NewVault(key []byte) (*Vault, error) {
	if len(key) != 32 {
		return nil, errors.New("vault encryption key must be exactly 32 bytes for AES-256")
	}
	return &Vault{key: key}, nil
}

// NewVaultWithKeyFile tải khóa từ file hoặc tự sinh khóa mới nếu chưa có
func NewVaultWithKeyFile(keyPath string) (*Vault, error) {
	if err := os.MkdirAll(filepath.Dir(keyPath), 0700); err != nil {
		return nil, fmt.Errorf("failed to create directory for vault key: %w", err)
	}

	key, err := os.ReadFile(keyPath)
	if err == nil {
		return NewVault(key)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to read vault key: %w", err)
	}

	// Tự sinh khóa 32 bytes ngẫu nhiên
	newKey := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, newKey); err != nil {
		return nil, fmt.Errorf("failed to generate random vault key: %w", err)
	}

	file, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("failed to persist vault key: %w", err)
	}
	_, writeErr := file.Write(newKey)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return nil, fmt.Errorf("failed to persist vault key: %w", writeErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("failed to close vault key: %w", closeErr)
	}

	return NewVault(newKey)
}

// Encrypt mã hóa chuỗi plaintext thành base64 của (nonce + ciphertext)
func (v *Vault) Encrypt(plaintext []byte) (string, error) {
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt giải mã chuỗi base64 về lại plaintext ban đầu
func (v *Vault) Decrypt(cipherTextB64 string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(cipherTextB64)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 cipher data: %w", err)
	}

	block, err := aes.NewCipher(v.key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decryption failed: %w", err)
	}

	return plaintext, nil
}
