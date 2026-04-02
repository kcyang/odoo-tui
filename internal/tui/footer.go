package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// FooterItem은 푸터에 표시되는 키 힌트 항목이다
type FooterItem struct {
	Key  string
	Desc string
}

// RenderFooter는 앱 하단 푸터를 렌더링한다.
// 키 힌트를 뱃지 스타일로 표시하고 그라디언트 상단선을 포함한다.
func RenderFooter(width int, items []FooterItem) string {
	// 상단 구분선 (시안 → 보라 그라디언트, 헤더의 역방향)
	gradientLine := renderFooterGradientLine(width)

	var parts []string
	for _, item := range items {
		k := FooterKeyStyle.Render(item.Key)
		d := FooterDescStyle.Render(item.Desc)
		parts = append(parts, k+" "+d)
	}

	sep := lipgloss.NewStyle().Foreground(lipgloss.Color("#334155")).Render("  │  ")
	content := strings.Join(parts, sep)

	footerBar := lipgloss.NewStyle().
		Width(width).
		Background(ColorBg).
		Padding(0, 1).
		Render(content)

	return lipgloss.JoinVertical(lipgloss.Left, gradientLine, footerBar)
}

// renderFooterGradientLine은 시안→보라 그라디언트 수평선 (헤더 역방향)
func renderFooterGradientLine(width int) string {
	if width <= 0 {
		return ""
	}
	colors := []string{
		"#06B6D4", "#119DF5", "#2092F4", "#3087F3",
		"#3F7CF2", "#4F71F1", "#5E66F0", "#6D5BEF",
		"#7C50EE", "#7C45ED", "#7C3AED",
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

// ListFooterItems는 레코드 리스트 화면 푸터 항목을 반환한다
func ListFooterItems() []FooterItem {
	return []FooterItem{
		{"m", "모델"}, {":", "모델검색"}, {"/", "검색"}, {"f", "필드선택"},
		{"r", "새로고침"}, {"←→", "페이지"}, {"Tab", "컬럼스크롤"}, {"q", "종료"},
	}
}

// DetailFooterItems는 레코드 상세 화면 푸터 항목을 반환한다
func DetailFooterItems() []FooterItem {
	return []FooterItem{
		{"↑↓", "이동"}, {"enter", "드릴다운"}, {"b", "뒤로"}, {"q", "종료"},
	}
}
