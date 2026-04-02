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

// RenderFooter는 앱 하단 푸터를 렌더링한다
func RenderFooter(width int, items []FooterItem) string {
	var parts []string
	for _, item := range items {
		k := FooterKeyStyle.Render("[" + item.Key + "]")
		d := FooterDescStyle.Render(item.Desc)
		parts = append(parts, k+d)
	}
	content := strings.Join(parts, "  ")
	return lipgloss.NewStyle().Width(width).Padding(0, 1).Render(content)
}

// ListFooterItems는 레코드 리스트 화면 푸터 항목을 반환한다
func ListFooterItems() []FooterItem {
	return []FooterItem{
		{"m", "모델"}, {"/", "검색"}, {"f", "필터"},
		{"c", "생성"}, {"r", "새로고침"}, {"?", "도움말"}, {"q", "종료"},
	}
}

// DetailFooterItems는 레코드 상세 화면 푸터 항목을 반환한다
func DetailFooterItems() []FooterItem {
	return []FooterItem{
		{"e", "편집"}, {"d", "삭제"}, {"b", "뒤로"}, {"?", "도움말"}, {"q", "종료"},
	}
}
