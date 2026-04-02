package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadConfig_FromFile은 YAML 파일에서 설정을 정상적으로 로드하는지 테스트합니다.
func TestLoadConfig_FromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `
profiles:
  - name: test-prod
    url: https://test.odoo.com
    db: testdb
    auth:
      method: apikey
      login: admin@test.com
      apikey: my-secret-key
    default_model: crm.lead
    lang: ko_KR
    tz: Asia/Seoul

active_profile: test-prod

ui:
  theme: dark
  page_size: 20
  date_format: "2006-01-02"
`
	// 임시 설정 파일 작성
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// 파일에서 설정 로드
	cfg, err := LoadFromFile(configPath)
	if err != nil {
		t.Fatalf("설정 로드 실패: %v", err)
	}

	// 활성 프로필 확인
	if cfg.ActiveProfile != "test-prod" {
		t.Errorf("ActiveProfile = %q, want %q", cfg.ActiveProfile, "test-prod")
	}

	// 프로필 개수 확인
	if len(cfg.Profiles) != 1 {
		t.Fatalf("프로필 수 = %d, want 1", len(cfg.Profiles))
	}

	// 첫 번째 프로필 내용 확인
	p := cfg.Profiles[0]
	if p.Name != "test-prod" {
		t.Errorf("Profile.Name = %q, want %q", p.Name, "test-prod")
	}
	if p.URL != "https://test.odoo.com" {
		t.Errorf("Profile.URL = %q", p.URL)
	}
	if p.Auth.Method != "apikey" {
		t.Errorf("Auth.Method = %q, want %q", p.Auth.Method, "apikey")
	}

	// UI 설정 확인
	if cfg.UI.PageSize != 20 {
		t.Errorf("UI.PageSize = %d, want 20", cfg.UI.PageSize)
	}
}

// TestGetActiveProfile은 활성 프로필을 정상적으로 조회하는지 테스트합니다.
func TestGetActiveProfile(t *testing.T) {
	cfg := &Config{
		Profiles: []Profile{
			{Name: "prod", URL: "https://prod.odoo.com", DB: "prod"},
			{Name: "dev", URL: "http://localhost:8069", DB: "dev"},
		},
		ActiveProfile: "dev",
	}

	// 활성 프로필 조회
	p, err := cfg.GetActiveProfile()
	if err != nil {
		t.Fatalf("프로필 조회 실패: %v", err)
	}

	// 올바른 프로필인지 확인
	if p.Name != "dev" {
		t.Errorf("Name = %q, want %q", p.Name, "dev")
	}
}

// TestGetActiveProfile_NotFound는 존재하지 않는 프로필 조회 시 에러를 반환하는지 테스트합니다.
func TestGetActiveProfile_NotFound(t *testing.T) {
	cfg := &Config{ActiveProfile: "nonexistent"}

	// 존재하지 않는 프로필 조회 시도
	_, err := cfg.GetActiveProfile()
	if err == nil {
		t.Error("존재하지 않는 프로필에 대해 에러가 발생해야 함")
	}
}

// TestLoadConfig_DefaultValues는 누락된 UI 설정에 기본값이 적용되는지 테스트합니다.
func TestLoadConfig_DefaultValues(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `
profiles:
  - name: minimal
    url: https://test.odoo.com
    db: testdb
    auth:
      method: password
      login: admin
      password: admin
active_profile: minimal
`
	// 최소한의 설정만 포함한 파일 작성
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// 파일에서 설정 로드
	cfg, err := LoadFromFile(configPath)
	if err != nil {
		t.Fatalf("설정 로드 실패: %v", err)
	}

	// 기본값이 올바르게 적용되었는지 확인
	if cfg.UI.PageSize != 20 {
		t.Errorf("기본 PageSize = %d, want 20", cfg.UI.PageSize)
	}
	if cfg.UI.Theme != "dark" {
		t.Errorf("기본 Theme = %q, want %q", cfg.UI.Theme, "dark")
	}
}
