package tui

import "github.com/charmbracelet/lipgloss"

// 색상 팔레트 정의
var (
	ColorPrimary   = lipgloss.Color("#7C3AED")
	ColorSecondary = lipgloss.Color("#06B6D4")
	ColorSuccess   = lipgloss.Color("#10B981")
	ColorWarning   = lipgloss.Color("#F59E0B")
	ColorError     = lipgloss.Color("#EF4444")
	ColorMuted     = lipgloss.Color("#6B7280")
	ColorBg        = lipgloss.Color("#1F2937")
	ColorFg        = lipgloss.Color("#F9FAFB")
)

// 공통 스타일 컴포넌트 정의
var (
	HeaderStyle = lipgloss.NewStyle().
		Background(ColorPrimary).
		Foreground(ColorFg).
		Bold(true).
		Padding(0, 1)

	FooterStyle = lipgloss.NewStyle().
		Foreground(ColorMuted).
		Padding(0, 1)

	FooterKeyStyle = lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Bold(true)

	FooterDescStyle = lipgloss.NewStyle().
		Foreground(ColorMuted)

	ErrorStyle = lipgloss.NewStyle().
		Foreground(ColorError).
		Bold(true).
		Padding(0, 1)

	TitleStyle = lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true)

	SubtitleStyle = lipgloss.NewStyle().
		Foreground(ColorMuted)
)
