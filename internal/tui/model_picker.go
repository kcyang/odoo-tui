package tui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// modelItem - 모델 리스트 항목
type modelItem struct {
	name        string
	displayName string
}

func (m modelItem) Title() string       { return m.name }
func (m modelItem) Description() string { return m.displayName }
func (m modelItem) FilterValue() string { return m.name + " " + m.displayName }

// commonModels - 자주 사용하는 Odoo 모델 목록
var commonModels = []modelItem{
	{"crm.lead", "CRM - 파이프라인"},
	{"res.partner", "연락처"},
	{"sale.order", "판매 주문"},
	{"purchase.order", "구매 주문"},
	{"account.move", "회계 전표/청구서"},
	{"stock.picking", "재고 이동"},
	{"project.task", "프로젝트 작업"},
	{"hr.employee", "직원"},
	{"product.template", "제품"},
	{"calendar.event", "캘린더 이벤트"},
	{"helpdesk.ticket", "헬프데스크 티켓"},
	{"mail.channel", "채팅 채널"},
}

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

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "모델 선택"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = TitleStyle

	return &ModelPickerScreen{
		list: l,
	}
}

// SetSize - 화면 크기 설정
func (m *ModelPickerScreen) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width-2, height)
}

// Init - 초기화 커맨드 반환
func (m *ModelPickerScreen) Init() tea.Cmd {
	return nil
}

// Update - 메시지 처리 및 상태 업데이트
func (m *ModelPickerScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// 리스트가 필터링 모드일 때는 리스트에 키 전달
		if m.list.FilterState() == list.Filtering {
			break
		}
		switch msg.String() {
		case "enter":
			// 선택한 모델로 레코드 목록 화면으로 전환
			if item, ok := m.list.SelectedItem().(modelItem); ok {
				m.selected = item.name
				return func() tea.Msg {
					return SwitchScreenMsg{
						Screen: ScreenRecordList,
						Model:  item.name,
					}
				}
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

// View - 현재 화면 렌더링
func (m *ModelPickerScreen) View() string {
	return lipgloss.NewStyle().Padding(0, 1).Render(m.list.View())
}
