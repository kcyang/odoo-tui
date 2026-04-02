package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"gopkg.in/yaml.v3"
)

// RunWizard - 초기 설정 대화형 wizard 실행
// 사용자로부터 Odoo 연결 정보 및 UI 설정을 입력받아 설정 파일로 저장합니다.
func RunWizard(outputPath string) (*Config, error) {
	var (
		profileName string
		url         string
		db          string
		authMethod  string
		login       string
		password    string
		apiKey      string
		theme       string
	)

	// huh 폼 구성: 여러 그룹으로 단계별 입력 유도
	form := huh.NewForm(
		// 1단계: 기본 연결 정보 입력
		huh.NewGroup(
			huh.NewInput().
				Title("프로필 이름").
				Description("이 연결 설정의 이름을 지정하세요").
				Placeholder("예: my-production").
				Value(&profileName),
			huh.NewInput().
				Title("Odoo URL").
				Description("Odoo 서버 주소").
				Placeholder("https://mycompany.odoo.com").
				Value(&url),
			huh.NewInput().
				Title("데이터베이스 이름").
				Placeholder("mycompany").
				Value(&db),
		),
		// 2단계: 인증 방식 및 로그인 정보 입력
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("인증 방식").
				Options(
					huh.NewOption("API Key (권장)", "apikey"),
					huh.NewOption("비밀번호", "password"),
				).
				Value(&authMethod),
			huh.NewInput().
				Title("로그인 (이메일)").
				Placeholder("admin@mycompany.com").
				Value(&login),
		),
		// 3단계: API Key 입력 (apikey 인증 방식 선택 시만 표시)
		huh.NewGroup(
			huh.NewInput().
				Title("API Key").
				Description("Odoo > 설정 > API Keys에서 생성").
				EchoMode(huh.EchoModePassword).
				Value(&apiKey),
		).WithHideFunc(func() bool { return authMethod != "apikey" }),
		// 4단계: 비밀번호 입력 (password 인증 방식 선택 시만 표시)
		huh.NewGroup(
			huh.NewInput().
				Title("비밀번호").
				EchoMode(huh.EchoModePassword).
				Value(&password),
		).WithHideFunc(func() bool { return authMethod != "password" }),
		// 5단계: UI 테마 선택
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("테마").
				Options(
					huh.NewOption("다크", "dark"),
					huh.NewOption("라이트", "light"),
				).
				Value(&theme),
		),
	)

	// 폼 실행 (사용자 입력 수집)
	if err := form.Run(); err != nil {
		return nil, fmt.Errorf("설정 wizard 취소: %w", err)
	}

	// 입력값으로 Config 구조체 생성
	cfg := &Config{
		Profiles: []Profile{
			{
				Name: profileName,
				URL:  url,
				DB:   db,
				Auth: AuthConfig{
					Method:   authMethod,
					Login:    login,
					APIKey:   apiKey,
					Password: password,
				},
				Lang: "ko_KR",
				TZ:   "Asia/Seoul",
			},
		},
		ActiveProfile: profileName,
		UI: UIConfig{
			Theme:      theme,
			PageSize:   20,
			DateFormat: "2006-01-02",
		},
	}

	// 설정 파일로 저장
	if err := SaveConfig(cfg, outputPath); err != nil {
		return nil, err
	}

	return cfg, nil
}

// SaveConfig - 설정을 YAML 파일로 저장
// 지정된 경로에 디렉토리를 생성하고 설정을 YAML 형식으로 저장합니다.
func SaveConfig(cfg *Config, path string) error {
	// 설정 파일 상위 디렉토리 생성
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("디렉토리 생성 실패: %w", err)
	}

	// YAML 직렬화
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("YAML 직렬화 실패: %w", err)
	}

	// 파일 저장 (권한: 소유자만 읽기/쓰기)
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("파일 저장 실패: %w", err)
	}

	return nil
}
