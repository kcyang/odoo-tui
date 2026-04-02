package tui

import (
	"fmt"
	"sort"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RecordDetailLoadedMsg - 레코드 상세 데이터 로드 완료
type RecordDetailLoadedMsg struct {
	Record map[string]interface{}
}

// RecordDetailScreen - 레코드 상세 화면
type RecordDetailScreen struct {
	client   *odoo.OdooClient
	config   *config.Config
	model    string
	recordID int
	record   map[string]interface{}
	loading  bool

	viewport viewport.Model
	spinner  spinner.Model
	width    int
	height   int
}

// NewRecordDetailScreen은 새 레코드 상세 화면을 생성한다
func NewRecordDetailScreen(client *odoo.OdooClient, cfg *config.Config, model string, recordID int) *RecordDetailScreen {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	return &RecordDetailScreen{
		client:   client,
		config:   cfg,
		model:    model,
		recordID: recordID,
		loading:  true,
		spinner:  s,
	}
}

// Init는 화면 초기화 커맨드를 반환한다
func (r *RecordDetailScreen) Init() tea.Cmd {
	return tea.Batch(r.spinner.Tick, r.loadData())
}

// loadData는 Odoo에서 레코드 상세 데이터를 비동기로 로드한다
func (r *RecordDetailScreen) loadData() tea.Cmd {
	return func() tea.Msg {
		records, err := r.client.Read(r.model, []int{r.recordID}, nil)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("read 실패: %w", err)}
		}
		if len(records) == 0 {
			return ErrorMsg{Err: fmt.Errorf("레코드를 찾을 수 없음: %s/%d", r.model, r.recordID)}
		}
		return RecordDetailLoadedMsg{Record: records[0]}
	}
}

// SetSize는 화면 크기를 설정하고 뷰포트를 재구성한다
func (r *RecordDetailScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.viewport = viewport.New(width-2, height-2)
	if r.record != nil {
		r.viewport.SetContent(r.renderRecord())
	}
}

// Update는 메시지를 처리하고 상태를 업데이트한다
func (r *RecordDetailScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case RecordDetailLoadedMsg:
		r.record = msg.Record
		r.loading = false
		if r.width > 0 {
			r.viewport.SetContent(r.renderRecord())
		}
		return nil

	case ErrorMsg:
		r.loading = false
		return nil

	case spinner.TickMsg:
		if r.loading {
			var cmd tea.Cmd
			r.spinner, cmd = r.spinner.Update(msg)
			return cmd
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "b", "esc":
			// 레코드 리스트 화면으로 돌아가기
			return func() tea.Msg {
				return SwitchScreenMsg{Screen: ScreenRecordList, Model: r.model}
			}
		}
		var cmd tea.Cmd
		r.viewport, cmd = r.viewport.Update(msg)
		return cmd
	}

	return nil
}

// View는 화면을 렌더링하고 문자열을 반환한다
func (r *RecordDetailScreen) View() string {
	if r.loading {
		return lipgloss.NewStyle().Padding(1, 2).Render(
			fmt.Sprintf("%s 레코드 #%d 로딩 중...", r.spinner.View(), r.recordID),
		)
	}

	title := TitleStyle.Render(fmt.Sprintf("  %s #%d", r.model, r.recordID))
	return lipgloss.JoinVertical(lipgloss.Left, title, r.viewport.View())
}

// renderRecord는 레코드 필드를 키-값 형태로 렌더링한다
func (r *RecordDetailScreen) renderRecord() string {
	if r.record == nil {
		return "데이터 없음"
	}

	var b strings.Builder

	// 필드명을 알파벳 순으로 정렬
	var keys []string
	for k := range r.record {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	labelStyle := lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Bold(true).
		Width(25).
		Align(lipgloss.Right)

	valueStyle := lipgloss.NewStyle().
		Foreground(ColorFg).
		PaddingLeft(2)

	for _, k := range keys {
		v := r.record[k]
		label := labelStyle.Render(k)
		value := valueStyle.Render(formatDetailValue(v))
		b.WriteString(label + value + "\n")
	}

	return b.String()
}

// formatDetailValue는 상세 화면용 필드 값을 포맷팅한다
func formatDetailValue(v interface{}) string {
	if v == nil || v == false {
		return "-"
	}
	switch val := v.(type) {
	case bool:
		if val {
			return "✓"
		}
		return "✗"
	case []interface{}:
		// many2one 필드: [id, name] 형태
		if len(val) == 2 {
			return fmt.Sprintf("[%v] %v", val[0], val[1])
		}
		items := make([]string, len(val))
		for i, item := range val {
			items[i] = fmt.Sprintf("%v", item)
		}
		return strings.Join(items, ", ")
	case float64:
		// 정수로 표현 가능한 경우 소수점 제거
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		// 200자 초과 시 잘라내기
		if len(s) > 200 {
			return s[:197] + "..."
		}
		return s
	}
}
