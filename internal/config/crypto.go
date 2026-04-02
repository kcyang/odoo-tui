package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const encryptedPrefix = "enc:AES256:"

// IsEncrypted - 값이 암호화되어 있는지 확인
func IsEncrypted(val string) bool {
	return strings.HasPrefix(val, encryptedPrefix) && len(val) > len(encryptedPrefix)
}

// getOrCreateKey - 암호화 키 파일에서 읽거나 새로 생성
func getOrCreateKey(keyPath string) ([]byte, error) {
	if data, err := os.ReadFile(keyPath); err == nil && len(data) == 32 {
		return data, nil
	}

	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("랜덤 키 생성 실패: %w", err)
	}

	dir := filepath.Dir(keyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(keyPath, key, 0600); err != nil {
		return nil, fmt.Errorf("키 파일 저장 실패: %w", err)
	}

	return key, nil
}

// encrypt - AES-256-GCM 암호화
func encrypt(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt - AES-256-GCM 복호화
func decrypt(key []byte, encoded string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("암호문이 너무 짧음")
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// DefaultKeyPath - 기본 키 파일 경로
func DefaultKeyPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "odoo-tui", ".key")
}

// EncryptValue - 값을 암호화하여 "enc:AES256:..." 형태로 반환
func EncryptValue(value string) (string, error) {
	key, err := getOrCreateKey(DefaultKeyPath())
	if err != nil {
		return "", err
	}
	encrypted, err := encrypt(key, value)
	if err != nil {
		return "", err
	}
	return encryptedPrefix + encrypted, nil
}

// DecryptValue - "enc:AES256:..." 형태의 값을 복호화
func DecryptValue(value string) (string, error) {
	if !IsEncrypted(value) {
		return value, nil
	}
	encoded := strings.TrimPrefix(value, encryptedPrefix)
	key, err := getOrCreateKey(DefaultKeyPath())
	if err != nil {
		return "", err
	}
	return decrypt(key, encoded)
}
