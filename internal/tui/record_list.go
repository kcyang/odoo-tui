package tui

import (
	"fmt"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RecordListScreen은 레코드 목록을 표시하는 화면 컴포넌트다
type RecordListScreen struct {
	client    *odoo.OdooClient
	config    *config.Config
	model     string
	fields    []string
	records   []map[string]interface{}
	total     int
	page      int
	loading   bool
	err       error
	table     table.Model
	spinner   spinner.Model
	search    textinput.Model
	searching bool
	width     int
	height    int
}

// NewRecordListScreen은 새 레코드 리스트 화면을 생성한다
func NewRecordListScreen(client *odoo.OdooClient, cfg *config.Config, model string) *RecordListScreen {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	ti := textinput.New()
	ti.Placeholder = "검색어 입력..."
	ti.CharLimit = 100

	fields := odoo.FieldsForModel(model)

	return &RecordListScreen{
		client:  client,
		config:  cfg,
		model:   model,
		fields:  fields,
		spinner: s,
		search:  ti,
		loading: true,
	}
}

// Init는 화면 초기화 커맨드를 반환한다
func (r *RecordListScreen) Init() tea.Cmd {
	return tea.Batch(r.spinner.Tick, r.loadRecords(nil, 0))
}

// SetSize는 화면 크기를 설정하고 테이블을 재구성한다
func (r *RecordListScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.rebuildTable()
}

// loadRecords는 Odoo에서 레코드를 비동기로 로드한다
func (r *RecordListScreen) loadRecords(domain []interface{}, offset int) tea.Cmd {
	return func() tea.Msg {
		if domain == nil {
			domain = []interface{}{}
		}
		pageSize := r.config.UI.PageSize
		if pageSize == 0 {
			pageSize = 20
		}
		records, total, err := r.client.SearchRead(r.model, domain, r.fields, pageSize, offset, "")
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return RecordsLoadedMsg{Records: records, Total: total, Model: r.model, Fields: r.fields}
	}
}

// Update는 메시지를 처리하고 상태를 업데이트한다
func (r *RecordListScreen) Update(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case RecordsLoadedMsg:
		r.records = msg.Records
		r.total = msg.Total
		r.loading = false
		r.rebuildTable()
		return nil

	case ErrorMsg:
		r.err = msg.Err
		r.loading = false
		return nil

	case spinner.TickMsg:
		if r.loading {
			var cmd tea.Cmd
			r.spinner, cmd = r.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case tea.KeyMsg:
		if r.searching {
			return r.handleSearchInput(msg)
		}
		switch msg.String() {
		case "/":
			// 검색 모드 진입
			r.searching = true
			r.search.Focus()
			return textinput.Blink
		case "enter":
			// 선택된 레코드 상세 화면으로 이동
			if row := r.table.SelectedRow(); row != nil {
				var id int
				fmt.Sscanf(row[0], "%d", &id)
				if id > 0 {
					return func() tea.Msg {
						return SwitchScreenMsg{
							Screen: ScreenRecordDetail,
							Model:  r.model,
							ID:     id,
						}
					}
				}
			}
		case "r":
			// 레코드 새로고침
			r.loading = true
			r.page = 0
			return tea.Batch(r.spinner.Tick, r.loadRecords(nil, 0))
		case "right", "l":
			return r.nextPage()
		case "left", "h":
			return r.prevPage()
		default:
			var cmd tea.Cmd
			r.table, cmd = r.table.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...)
}

// handleSearchInput은 검색 입력 중 키 입력을 처리한다
func (r *RecordListScreen) handleSearchInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		// 검색 실행
		query := r.search.Value()
		r.searching = false
		r.search.Blur()
		r.loading = true
		r.page = 0
		var domain []interface{}
		if query != "" {
			domain = []interface{}{[]interface{}{"name", "ilike", query}}
		}
		return tea.Batch(r.spinner.Tick, r.loadRecords(domain, 0))
	case "esc":
		// 검색 취소
		r.searching = false
		r.search.Blur()
		r.search.SetValue("")
		return nil
	default:
		var cmd tea.Cmd
		r.search, cmd = r.search.Update(msg)
		return cmd
	}
}

// nextPage는 다음 페이지로 이동한다
func (r *RecordListScreen) nextPage() tea.Cmd {
	pageSize := r.config.UI.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	maxPage := (r.total - 1) / pageSize
	if r.page < maxPage {
		r.page++
		r.loading = true
		return tea.Batch(r.spinner.Tick, r.loadRecords(nil, r.page*pageSize))
	}
	return nil
}

// prevPage는 이전 페이지로 이동한다
func (r *RecordListScreen) prevPage() tea.Cmd {
	if r.page > 0 {
		r.page--
		pageSize := r.config.UI.PageSize
		if pageSize == 0 {
			pageSize = 20
		}
		r.loading = true
		return tea.Batch(r.spinner.Tick, r.loadRecords(nil, r.page*pageSize))
	}
	return nil
}

// rebuildTable은 현재 레코드와 크기에 맞게 테이블을 재구성한다
func (r *RecordListScreen) rebuildTable() {
	if r.width == 0 {
		return
	}

	allFields := append([]string{"id"}, r.fields...)
	colWidth := (r.width - 4) / len(allFields)
	if colWidth < 8 {
		colWidth = 8
	}
	if colWidth > 30 {
		colWidth = 30
	}

	// 컬럼 정의 생성
	columns := []table.Column{{Title: "ID", Width: 6}}
	for _, f := range r.fields {
		columns = append(columns, table.Column{Title: f, Width: colWidth})
	}

	// 행 데이터 변환
	rows := make([]table.Row, len(r.records))
	for i, rec := range r.records {
		row := make(table.Row, len(allFields))
		for j, f := range allFields {
			row[j] = formatFieldValue(rec[f])
		}
		rows[i] = row
	}

	// 테이블 높이 계산 (헤더/푸터 공간 제외)
	tableHeight := r.height - 3
	if tableHeight < 3 {
		tableHeight = 3
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(tableHeight),
	)

	// 테이블 스타일 설정
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Bold(true).
		Foreground(ColorPrimary)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(true)
	t.SetStyles(s)

	r.table = t
}

// View는 화면을 렌더링하고 문자열을 반환한다
func (r *RecordListScreen) View() string {
	// 로딩 중 스피너 표시
	if r.loading {
		return lipgloss.NewStyle().Padding(1, 2).Render(
			fmt.Sprintf("%s %s 로딩 중...", r.spinner.View(), r.model),
		)
	}

	var b strings.Builder

	// 상태 표시줄 (모델명, 레코드 수, 페이지 정보)
	pageSize := r.config.UI.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	maxPage := 0
	if r.total > 0 {
		maxPage = (r.total - 1) / pageSize
	}
	statusLine := SubtitleStyle.Render(
		fmt.Sprintf("  %s  │  %d건  │  페이지 %d/%d", r.model, r.total, r.page+1, maxPage+1),
	)

	// 검색 중이면 검색 입력란 표시
	if r.searching {
		statusLine += "  │  검색: " + r.search.View()
	}

	b.WriteString(statusLine + "\n")
	b.WriteString(r.table.View())

	return b.String()
}

// formatFieldValue는 필드 값을 표시용 문자열로 변환한다
func formatFieldValue(v interface{}) string {
	if v == nil || v == false {
		return ""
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
			return fmt.Sprintf("%v", val[1])
		}
		return fmt.Sprintf("%v", val)
	case float64:
		// 정수로 표현 가능한 경우 소수점 제거
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 30 {
			return s[:27] + "..."
		}
		return s
	}
}
