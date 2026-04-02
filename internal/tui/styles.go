package tui

import "github.com/charmbracelet/lipgloss"

// ── 색상 팔레트 ──────────────────────────────────────────
// Odoo 보라색 그라디언트 기반 팔레트
var (
	// 주요 브랜드 컬러
	ColorPrimary    = lipgloss.Color("#8B5CF6") // 보라색 (Odoo 느낌)
	ColorPrimaryDim = lipgloss.Color("#6D28D9") // 진한 보라
	ColorAccent     = lipgloss.Color("#A78BFA") // 연한 보라 (하이라이트)

	// 상태 컬러
	ColorSecondary = lipgloss.Color("#22D3EE") // 시안 (정보)
	ColorSuccess   = lipgloss.Color("#34D399") // 민트 그린
	ColorWarning   = lipgloss.Color("#FBBF24") // 앰버
	ColorError     = lipgloss.Color("#F87171") // 코랄 레드
	ColorMuted     = lipgloss.Color("#64748B") // 슬레이트 그레이

	// 배경/전경
	ColorBg      = lipgloss.Color("#0F172A") // 딥 네이비
	ColorBgLight = lipgloss.Color("#1E293B") // 밝은 네이비
	ColorBgHover = lipgloss.Color("#334155") // 호버 배경
	ColorFg      = lipgloss.Color("#F8FAFC") // 밝은 화이트
	ColorFgDim   = lipgloss.Color("#94A3B8") // 어두운 텍스트

	// 특수 컬러
	ColorGold   = lipgloss.Color("#F59E0B") // 골드
	ColorRose   = lipgloss.Color("#FB7185") // 로즈
	ColorIndigo = lipgloss.Color("#818CF8") // 인디고
)

// ── 헤더/푸터 스타일 ────────────────────────────────────
var (
	HeaderStyle = lipgloss.NewStyle().
			Background(ColorPrimaryDim).
			Foreground(ColorFg).
			Bold(true).
			Padding(0, 1)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Padding(0, 1)

	// 푸터 키 힌트: 둥근 뱃지 스타일
	FooterKeyStyle = lipgloss.NewStyle().
			Foreground(ColorBg).
			Background(ColorAccent).
			Bold(true).
			Padding(0, 1)

	FooterDescStyle = lipgloss.NewStyle().
			Foreground(ColorFgDim).
			Padding(0, 1, 0, 0)
)

// ── 콘텐츠 스타일 ───────────────────────────────────────
var (
	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(ColorFgDim)

	// 에러 배너: 둥근 테두리 + 아이콘
	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorError).
			Background(lipgloss.Color("#450A0A")).
			Bold(true).
			Padding(0, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorError).
			MarginLeft(1).
			MarginRight(1)

	// 상태 바 스타일
	StatusBarStyle = lipgloss.NewStyle().
			Foreground(ColorFgDim).
			Background(ColorBgLight).
			Padding(0, 2)

	// 뱃지 스타일 (태그, 상태 표시용)
	BadgeStyle = lipgloss.NewStyle().
			Foreground(ColorFg).
			Background(ColorPrimaryDim).
			Bold(true).
			Padding(0, 1)

	// 로딩 메시지 스타일
	LoadingStyle = lipgloss.NewStyle().
			Foreground(ColorAccent).
			Padding(2, 4)

	// 구분선 색상
	DividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#334155"))
)

// ── 필드 타입별 색상 ────────────────────────────────────
var (
	ColorFieldChar    = lipgloss.Color("#E2E8F0") // 문자열: 화이트
	ColorFieldNumber  = lipgloss.Color("#38BDF8") // 숫자: 스카이블루
	ColorFieldBool    = lipgloss.Color("#34D399") // 불리언: 민트
	ColorFieldDate    = lipgloss.Color("#C084FC") // 날짜: 라벤더
	ColorFieldM2O     = lipgloss.Color("#22D3EE") // many2one: 시안
	ColorFieldEmpty   = lipgloss.Color("#475569") // 비어있음: 진한 그레이
	ColorFieldSelect  = lipgloss.Color("#FBBF24") // selection: 앰버
)

// Divider는 지정된 너비의 수평 구분선을 렌더링한다
func Divider(width int) string {
	line := ""
	for i := 0; i < width; i++ {
		line += "─"
	}
	return DividerStyle.Render(line)
}
