package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderHeader는 앱 상단 헤더를 렌더링한다.
// 그라디언트 배경과 아이콘이 포함된 정보 바를 표시한다.
func RenderHeader(width int, profileName, serverVersion, userName, currentModel string) string {
	// 로고
	logo := lipgloss.NewStyle().
		Background(ColorPrimary).
		Foreground(ColorFg).
		Bold(true).
		Padding(0, 1).
		Render(" ◈ odoo-tui ")

	// 프로필 + 버전 (시안 뱃지)
	profile := lipgloss.NewStyle().
		Background(ColorSecondary).
		Foreground(ColorBg).
		Bold(true).
		Padding(0, 1).
		Render(fmt.Sprintf(" %s  %s ", profileName, serverVersion))

	// 사용자 (어두운 뱃지)
	user := lipgloss.NewStyle().
		Background(ColorBgHover).
		Foreground(ColorFgDim).
		Padding(0, 1).
		Render(fmt.Sprintf(" %s ", userName))

	// 현재 모델 (보라색 뱃지 - 있을 때만)
	var modelBadge string
	if currentModel != "" {
		modelBadge = lipgloss.NewStyle().
			Background(ColorPrimaryDim).
			Foreground(ColorAccent).
			Bold(true).
			Padding(0, 1).
			Render(fmt.Sprintf(" %s ", currentModel))
	}

	// 세퍼레이터 (얇은 화살표)
	sep := lipgloss.NewStyle().
		Foreground(ColorBgHover).
		Render(" ")

	bar := lipgloss.JoinHorizontal(lipgloss.Center, logo, sep, profile, sep, user)
	if modelBadge != "" {
		bar = lipgloss.JoinHorizontal(lipgloss.Center, bar, sep, modelBadge)
	}

	// 나머지를 딥 네이비 배경으로 채움
	barWidth := lipgloss.Width(bar)
	if barWidth < width {
		padding := lipgloss.NewStyle().
			Background(ColorBg).
			Width(width - barWidth).
			Render("")
		bar = lipgloss.JoinHorizontal(lipgloss.Top, bar, padding)
	}

	// 하단 그라디언트 구분선
	gradientLine := renderGradientLine(width)

	return lipgloss.JoinVertical(lipgloss.Left, bar, gradientLine)
}

// renderGradientLine은 보라→시안 그라디언트 수평선을 렌더링한다
func renderGradientLine(width int) string {
	if width <= 0 {
		return ""
	}

	// 보라 → 시안 그라디언트 색상
	colors := []string{
		"#7C3AED", "#7C45ED", "#7C50EE", "#6D5BEF", "#5E66F0",
		"#4F71F1", "#3F7CF2", "#3087F3", "#2092F4", "#119DF5",
		"#06B6D4", "#06B6D4",
	}

	var b strings.Builder
	for i := 0; i < width; i++ {
		idx := i * len(colors) / width
		if idx >= len(colors) {
			idx = len(colors) - 1
		}
		style := lipgloss.NewStyle().Foreground(lipgloss.Color(colors[idx]))
		b.WriteString(style.Render("━"))
	}
	return b.String()
}
