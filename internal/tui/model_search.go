package tui

import (
	"fmt"
	"strings"

	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// modelSearchState - 모델 검색 오버레이 상태
type modelSearchState int

const (
	msInput   modelSearchState = iota // 검색어 입력 중
	msLoading                         // 서버 조회 중
	msResult                          // 결과 목록 표시
)

// modelSearchOverlay - 모델 검색 오버레이 (':'로 활성화)
type modelSearchOverlay struct {
	active  bool
	state   modelSearchState
	input   textinput.Model
	results []modelSearchResult // 검색 결과
	cursor  int
	err     string
}

// modelSearchResult - 검색 결과 항목
type modelSearchResult struct {
	model       string // 예: account.move
	displayName string // 예: Journal Entries
}

// modelSearchResultMsg - 서버 검색 완료 메시지
type modelSearchResultMsg struct {
	results []modelSearchResult
	err     error
}

// initModelSearch - 오버레이 초기화
func initModelSearch() modelSearchOverlay {
	ti := textinput.New()
	ti.Placeholder = "모델명 (예: account, sale, stock ...)"
	ti.CharLimit = 100
	ti.Focus()
	return modelSearchOverlay{
		active: true,
		state:  msInput,
		input:  ti,
	}
}

// searchModels - ir.model에서 모델명 ilike 검색
func searchModels(client *odoo.OdooClient, query string) tea.Cmd {
	return func() tea.Msg {
		domain := []interface{}{
			[]interface{}{"model", "ilike", query},
		}
		records, _, err := client.SearchRead(
			"ir.model", domain,
			[]string{"model", "name"},
			50, 0, "model",
		)
		if err != nil {
			return modelSearchResultMsg{err: err}
		}

		var results []modelSearchResult
		for _, r := range records {
			model, _ := r["model"].(string)
			name, _ := r["name"].(string)
			if model != "" {
				results = append(results, modelSearchResult{
					model:       model,
					displayName: name,
				})
			}
		}
		return modelSearchResultMsg{results: results}
	}
}

// handleModelSearch - 오버레이 키 입력 처리
func (a *App) handleModelSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	ms := &a.modelSearch

	switch ms.state {
	case msInput:
		switch msg.String() {
		case "enter":
			query := strings.TrimSpace(ms.input.Value())
			if query == "" {
				return a, nil
			}
			ms.state = msLoading
			ms.err = ""
			return a, searchModels(a.client, query)
		case "esc":
			ms.active = false
			return a, nil
		default:
			var cmd tea.Cmd
			ms.input, cmd = ms.input.Update(msg)
			return a, cmd
		}

	case msResult:
		switch msg.String() {
		case "up", "k":
			if ms.cursor > 0 {
				ms.cursor--
			}
		case "down", "j":
			if ms.cursor < len(ms.results)-1 {
				ms.cursor++
			}
		case "enter":
			if len(ms.results) > 0 {
				selected := ms.results[ms.cursor]
				ms.active = false
				return a, func() tea.Msg {
					return SwitchScreenMsg{Screen: ScreenRecordList, Model: selected.model}
				}
			}
		case "esc":
			// 결과 목록에서 Esc → 검색어 입력으로 복귀
			ms.state = msInput
			ms.input.Focus()
			ms.cursor = 0
			ms.results = nil
			return a, textinput.Blink
		}
	}

	return a, nil
}

// renderModelSearchOverlay - 오버레이 렌더링
func (a *App) renderModelSearchOverlay() string {
	ms := &a.modelSearch

	var body strings.Builder

	// 제목
	title := lipgloss.NewStyle().Foreground(ColorAccent).Bold(true).Render("◈ 모델 검색")
	body.WriteString(title + "\n")
	body.WriteString(Divider(46) + "\n\n")

	// 입력 필드
	inputLabel := lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true).Render("검색: ")
	body.WriteString(inputLabel + ms.input.View() + "\n")

	switch ms.state {
	case msLoading:
		body.WriteString("\n")
		body.WriteString(lipgloss.NewStyle().Foreground(ColorFgDim).Render("  검색 중..."))

	case msResult:
		body.WriteString("\n")
		if ms.err != "" {
			body.WriteString(lipgloss.NewStyle().Foreground(ColorError).Render("  ✗ " + ms.err))
		} else if len(ms.results) == 0 {
			body.WriteString(lipgloss.NewStyle().Foreground(ColorFgDim).Render("  검색 결과 없음"))
		} else {
			countText := lipgloss.NewStyle().Foreground(ColorFgDim).Render(
				fmt.Sprintf("  %d개 결과", len(ms.results)))
			body.WriteString(countText + "\n\n")

			// 스크롤 가능한 결과 목록 (최대 15개 표시)
			visibleMax := 15
			start := 0
			if ms.cursor >= visibleMax {
				start = ms.cursor - visibleMax + 1
			}
			end := start + visibleMax
			if end > len(ms.results) {
				end = len(ms.results)
			}

			for i := start; i < end; i++ {
				r := ms.results[i]
				if i == ms.cursor {
					model := lipgloss.NewStyle().Foreground(ColorFg).Bold(true).Render(r.model)
					desc := lipgloss.NewStyle().Foreground(ColorAccent).Render(" (" + r.displayName + ")")
					line := lipgloss.NewStyle().
						Background(ColorPrimaryDim).
						Padding(0, 1).
						Width(46).
						Render("▸ " + model + desc)
					body.WriteString(line + "\n")
				} else {
					model := lipgloss.NewStyle().Foreground(ColorFgDim).Render(r.model)
					desc := lipgloss.NewStyle().Foreground(ColorMuted).Render(" (" + r.displayName + ")")
					body.WriteString("  " + model + desc + "\n")
				}
			}

			if len(ms.results) > visibleMax {
				scrollInfo := lipgloss.NewStyle().Foreground(ColorMuted).Render(
					fmt.Sprintf("\n  ↕ %d/%d", ms.cursor+1, len(ms.results)))
				body.WriteString(scrollInfo)
			}
		}
	}

	// 하단 힌트
	body.WriteString("\n\n")
	var hints string
	switch ms.state {
	case msInput:
		hints = "Enter 검색  Esc 취소"
	case msResult:
		hints = "↑↓ 이동  Enter 선택  Esc 다시검색"
	}
	body.WriteString(lipgloss.NewStyle().Foreground(ColorFgDim).Render("  " + hints))

	// 박스
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent).
		Padding(1, 2).
		Width(52).
		Render(body.String())

	// 화면 중앙 정렬
	return lipgloss.NewStyle().
		Width(a.width).
		Height(a.height - 6).
		Align(lipgloss.Center, lipgloss.Center).
		Render(box)
}
