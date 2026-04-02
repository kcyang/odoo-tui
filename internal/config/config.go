package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config는 odoo-tui의 전체 설정을 나타냅니다.
type Config struct {
	// Odoo 서버 프로필 목록
	Profiles []Profile `yaml:"profiles"`
	// 현재 활성화된 프로필 이름
	ActiveProfile string `yaml:"active_profile"`
	// UI 설정
	UI UIConfig `yaml:"ui"`
}

// DefaultConfigPath는 기본 설정 파일 경로를 반환합니다.
// 사용자 홈 디렉토리의 .config/odoo-tui/config.yaml 경로를 사용합니다.
func DefaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "odoo-tui", "config.yaml")
}

// LoadFromFile은 주어진 경로에서 설정 파일을 읽고 파싱합니다.
// YAML 형식의 설정 파일을 읽어 Config 구조체로 변환하고,
// 누락된 값에 대해 기본값을 적용합니다.
func LoadFromFile(path string) (*Config, error) {
	// 파일 읽기
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("설정 파일 읽기 실패: %w", err)
	}

	// YAML 파싱
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("YAML 파싱 실패: %w", err)
	}

	// 기본값 적용
	cfg.applyDefaults()
	return cfg, nil
}

// applyDefaults는 설정의 빈 필드에 기본값을 설정합니다.
func (c *Config) applyDefaults() {
	// 테마 기본값: dark
	if c.UI.Theme == "" {
		c.UI.Theme = "dark"
	}
	// 페이지 크기 기본값: 20
	if c.UI.PageSize == 0 {
		c.UI.PageSize = 20
	}
	// 날짜 형식 기본값: YYYY-MM-DD
	if c.UI.DateFormat == "" {
		c.UI.DateFormat = "2006-01-02"
	}
}

// GetActiveProfile은 현재 활성화된 프로필을 반환합니다.
// ActiveProfile 필드에 지정된 이름의 프로필을 찾아서 반환합니다.
// 프로필을 찾을 수 없으면 에러를 반환합니다.
func (c *Config) GetActiveProfile() (*Profile, error) {
	for i := range c.Profiles {
		if c.Profiles[i].Name == c.ActiveProfile {
			return &c.Profiles[i], nil
		}
	}
	return nil, fmt.Errorf("프로필을 찾을 수 없음: %q", c.ActiveProfile)
}

// GetProfile은 주어진 이름의 프로필을 반환합니다.
// 프로필을 찾을 수 없으면 에러를 반환합니다.
func (c *Config) GetProfile(name string) (*Profile, error) {
	for i := range c.Profiles {
		if c.Profiles[i].Name == name {
			return &c.Profiles[i], nil
		}
	}
	return nil, fmt.Errorf("프로필을 찾을 수 없음: %q", name)
}

// Exists는 주어진 경로의 파일이 존재하는지 확인합니다.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
