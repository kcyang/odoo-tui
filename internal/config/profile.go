package config

// Profile은 Odoo 서버 연결 정보를 나타냅니다.
type Profile struct {
	// 프로필 이름 (예: "prod", "dev")
	Name string `yaml:"name"`
	// Odoo 서버 URL (예: "https://odoo.example.com")
	URL string `yaml:"url"`
	// 데이터베이스 이름
	DB string `yaml:"db"`
	// 인증 설정
	Auth AuthConfig `yaml:"auth"`
	// 기본 모델 (예: "crm.lead")
	DefaultModel string `yaml:"default_model,omitempty"`
	// 언어 설정 (예: "ko_KR")
	Lang string `yaml:"lang,omitempty"`
	// 타임존 (예: "Asia/Seoul")
	TZ string `yaml:"tz,omitempty"`
}

// AuthConfig는 Odoo 인증 방식을 정의합니다.
type AuthConfig struct {
	// 인증 방법: "apikey" | "password"
	Method string `yaml:"method"`
	// 로그인 사용자명 또는 이메일
	Login string `yaml:"login"`
	// API 키 (method=apikey일 때 사용)
	APIKey string `yaml:"apikey,omitempty"`
	// 비밀번호 (method=password일 때 사용)
	Password string `yaml:"password,omitempty"`
}

// UIConfig는 TUI 사용자 인터페이스 설정을 정의합니다.
type UIConfig struct {
	// 테마: "dark" | "light"
	Theme string `yaml:"theme"`
	// 한 페이지당 표시할 항목 수
	PageSize int `yaml:"page_size"`
	// 날짜 형식 (Go time 포맷)
	DateFormat string `yaml:"date_format"`
}
