package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// RenderHeader는 앱 상단 헤더를 렌더링한다
func RenderHeader(width int, profileName, serverVersion, userName, currentModel string) string {
	left := HeaderStyle.Render(" odoo-tui ")
	middle := HeaderStyle.Copy().Background(ColorSecondary).
		Render(fmt.Sprintf(" %s (%s) ", profileName, serverVersion))
	right := HeaderStyle.Copy().Background(ColorMuted).
		Render(fmt.Sprintf(" %s ", userName))

	// 현재 모델 표시 (모델이 설정된 경우)
	var modelInfo string
	if currentModel != "" {
		modelInfo = HeaderStyle.Copy().Background(lipgloss.Color("#374151")).
			Render(fmt.Sprintf(" %s ", currentModel))
	}

	bar := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", middle, " ", right)
	if modelInfo != "" {
		bar = lipgloss.JoinHorizontal(lipgloss.Top, bar, " ", modelInfo)
	}

	// 나머지 공간을 배경색으로 채움
	barWidth := lipgloss.Width(bar)
	if barWidth < width {
		padding := HeaderStyle.Copy().Background(ColorBg).Width(width - barWidth).Render("")
		bar = lipgloss.JoinHorizontal(lipgloss.Top, bar, padding)
	}

	return bar
}
