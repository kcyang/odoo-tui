package config

import (
	"path/filepath"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	tmpDir := t.TempDir()
	keyPath := filepath.Join(tmpDir, ".key")

	key, err := getOrCreateKey(keyPath)
	if err != nil {
		t.Fatalf("키 생성 실패: %v", err)
	}
	if len(key) != 32 {
		t.Errorf("키 길이 = %d, want 32", len(key))
	}

	plaintext := "my-super-secret-api-key-12345"
	encrypted, err := encrypt(key, plaintext)
	if err != nil {
		t.Fatalf("암호화 실패: %v", err)
	}
	if encrypted == plaintext {
		t.Error("암호화된 값이 원문과 같으면 안됨")
	}

	decrypted, err := decrypt(key, encrypted)
	if err != nil {
		t.Fatalf("복호화 실패: %v", err)
	}
	if decrypted != plaintext {
		t.Errorf("복호화 결과 = %q, want %q", decrypted, plaintext)
	}

	// 키 파일에서 다시 로드해도 동일한지 확인
	key2, err := getOrCreateKey(keyPath)
	if err != nil {
		t.Fatalf("키 재로드 실패: %v", err)
	}
	decrypted2, err := decrypt(key2, encrypted)
	if err != nil {
		t.Fatalf("재로드된 키로 복호화 실패: %v", err)
	}
	if decrypted2 != plaintext {
		t.Errorf("재로드 복호화 결과 = %q, want %q", decrypted2, plaintext)
	}
}

func TestIsEncrypted(t *testing.T) {
	tests := []struct {
		val  string
		want bool
	}{
		{"enc:AES256:abc123", true},
		{"plain-text-key", false},
		{"enc:", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsEncrypted(tt.val); got != tt.want {
			t.Errorf("IsEncrypted(%q) = %v, want %v", tt.val, got, tt.want)
		}
	}
}
