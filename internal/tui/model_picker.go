package tui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// modelItem - 모델 리스트 항목
type modelItem struct {
	name        string
	displayName string
	icon        string
}

func (m modelItem) Title() string       { return m.name }
func (m modelItem) Description() string { return m.displayName }
func (m modelItem) FilterValue() string { return m.name + " " + m.displayName }

// 자주 사용하는 Odoo 모델 목록 (아이콘 포함)
var commonModels = []modelItem{
	{"crm.lead", "CRM - 파이프라인", "◆"},
	{"res.partner", "연락처", "◉"},
	{"sale.order", "판매 주문", "◈"},
	{"purchase.order", "구매 주문", "◇"},
	{"account.move", "회계 전표/청구서", "▣"},
	{"stock.picking", "재고 이동", "▥"},
	{"project.task", "프로젝트 작업", "▧"},
	{"hr.employee", "직원", "▩"},
	{"product.template", "제품", "◎"},
	{"calendar.event", "캘린더 이벤트", "◍"},
	{"helpdesk.ticket", "헬프데스크 티켓", "◐"},
	{"mail.channel", "채팅 채널", "◑"},
}

// ── 커스텀 리스트 Delegate ──────────────────────────────

type modelDelegate struct{}

func (d modelDelegate) Height() int                             { return 2 }
func (d modelDelegate) Spacing() int                            { return 0 }
func (d modelDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d modelDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	i, ok := item.(modelItem)
	if !ok {
		return
	}

	isSelected := index == m.Index()

	if isSelected {
		// 선택된 항목: 보라 배경 + 밝은 텍스트
		icon := lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true).Render(i.icon)
		title := lipgloss.NewStyle().Foreground(ColorFg).Bold(true).Render(" " + i.name)
		desc := lipgloss.NewStyle().Foreground(ColorAccent).Render("  " + i.displayName)

		line1 := lipgloss.NewStyle().
			Background(ColorPrimaryDim).
			Width(m.Width() - 2).
			Padding(0, 1).
			Render("▸ " + icon + title)
		line2 := lipgloss.NewStyle().
			Background(ColorBgLight).
			Width(m.Width() - 2).
			Padding(0, 1).
			Render("  " + desc)

		fmt.Fprintf(w, "%s\n%s", line1, line2)
	} else {
		// 비선택 항목
		icon := lipgloss.NewStyle().Foreground(ColorBgHover).Render(i.icon)
		title := lipgloss.NewStyle().Foreground(ColorFgDim).Render(" " + i.name)
		desc := lipgloss.NewStyle().Foreground(ColorMuted).Render("  " + i.displayName)

		line1 := fmt.Sprintf("  %s%s", icon, title)
		line2 := fmt.Sprintf("  %s", desc)

		fmt.Fprintf(w, "%s\n%s", line1, line2)
	}
}

// ── ModelPickerScreen ──────────────────────────────────

// ModelPickerScreen - 모델 선택 화면
type ModelPickerScreen struct {
	list     list.Model
	selected string
	width    int
	height   int
}

// NewModelPickerScreen - 새 모델 선택 화면 생성
func NewModelPickerScreen() *ModelPickerScreen {
	items := make([]list.Item, len(commonModels))
	for i, m := range commonModels {
		items[i] = m
	}

	l := list.New(items, modelDelegate{}, 0, 0)
	l.Title = "◈ 모델 선택"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)

	// 리스트 스타일
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(ColorAccent).
		Bold(true).
		Padding(0, 1)
	l.Styles.FilterPrompt = lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Bold(true)
	l.Styles.FilterCursor = lipgloss.NewStyle().
		Foreground(ColorAccent)

	// 상태 바 스타일 개선
	titleBarStyle := lipgloss.NewStyle().
		Foreground(ColorFgDim).
		Padding(0, 1)
	l.Styles.StatusBar = titleBarStyle

	return &ModelPickerScreen{
		list: l,
	}
}

func (m *ModelPickerScreen) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width-4, height-1)
}

// isListBusy는 list 컴포넌트가 필터링 중인지 반환한다.
func (m *ModelPickerScreen) isListBusy() bool {
	return m.list.FilterState() == list.Filtering
}

func (m *ModelPickerScreen) Init() tea.Cmd {
	return nil
}

func (m *ModelPickerScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		switch msg.String() {
		case "enter":
			if item, ok := m.list.SelectedItem().(modelItem); ok {
				m.selected = item.name
				return func() tea.Msg {
					return SwitchScreenMsg{Screen: ScreenRecordList, Model: item.name}
				}
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m *ModelPickerScreen) View() string {
	content := m.list.View()

	// 둥근 테두리 프레임
	frame := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimaryDim).
		Padding(0, 1).
		Width(m.width - 2)

	return frame.Render(content)
}
