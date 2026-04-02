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
	colOffset int // 가로 스크롤: 보이는 컬럼 시작 인덱스
	loading   bool
	err       error
	table     table.Model
	spinner   spinner.Model
	search    textinput.Model
	searching bool
	width     int
	height    int
}

// NewRecordListScreenWithFields는 지정된 필드로 레코드 리스트 화면을 생성한다.
func NewRecordListScreenWithFields(client *odoo.OdooClient, cfg *config.Config, model string, customFields []string) *RecordListScreen {
	fields := customFields
	if len(fields) == 0 {
		fields = odoo.FieldsForModel(model)
	}
	return newRecordList(client, cfg, model, fields)
}

// NewRecordListScreen은 새 레코드 리스트 화면을 생성한다 (기본 필드 사용)
func NewRecordListScreen(client *odoo.OdooClient, cfg *config.Config, model string) *RecordListScreen {
	return newRecordList(client, cfg, model, odoo.FieldsForModel(model))
}

func newRecordList(client *odoo.OdooClient, cfg *config.Config, model string, fields []string) *RecordListScreen {
	s := spinner.New()
	s.Spinner = spinner.MiniDot
	s.Style = lipgloss.NewStyle().Foreground(ColorAccent)

	ti := textinput.New()
	ti.Placeholder = "검색어를 입력하세요..."
	ti.CharLimit = 100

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

func (r *RecordListScreen) Init() tea.Cmd {
	return tea.Batch(r.spinner.Tick, r.loadRecords(nil, 0))
}

func (r *RecordListScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.rebuildTable()
}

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

// visibleColCount는 현재 터미널 너비에 맞는 표시 가능한 컬럼 수를 계산한다
func (r *RecordListScreen) visibleColCount() int {
	if r.width == 0 || len(r.fields) == 0 {
		return len(r.fields)
	}
	idWidth := 7
	available := r.width - idWidth - 6 // 여백 + 보더
	minColWidth := 12
	maxCols := available / minColWidth
	if maxCols < 1 {
		maxCols = 1
	}
	if maxCols > len(r.fields) {
		maxCols = len(r.fields)
	}
	return maxCols
}

// visibleFields는 현재 가로 스크롤 오프셋에 맞는 보이는 필드 목록을 반환한다
func (r *RecordListScreen) visibleFields() []string {
	visCols := r.visibleColCount()
	end := r.colOffset + visCols
	if end > len(r.fields) {
		end = len(r.fields)
	}
	return r.fields[r.colOffset:end]
}

// scrollRight는 가로 스크롤을 오른쪽으로 이동한다
func (r *RecordListScreen) scrollRight() {
	maxOffset := len(r.fields) - r.visibleColCount()
	if maxOffset < 0 {
		maxOffset = 0
	}
	if r.colOffset < maxOffset {
		r.colOffset++
		r.rebuildTable()
	}
}

// scrollLeft는 가로 스크롤을 왼쪽으로 이동한다
func (r *RecordListScreen) scrollLeft() {
	if r.colOffset > 0 {
		r.colOffset--
		r.rebuildTable()
	}
}

// canScrollH는 가로 스크롤이 가능한지(필드가 화면보다 많은지) 반환한다
func (r *RecordListScreen) canScrollH() bool {
	return len(r.fields) > r.visibleColCount()
}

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
			r.searching = true
			r.search.Focus()
			return textinput.Blink
		case "enter":
			if row := r.table.SelectedRow(); row != nil {
				var id int
				fmt.Sscanf(row[0], "%d", &id)
				if id > 0 {
					return func() tea.Msg {
						return SwitchScreenMsg{Screen: ScreenRecordDetail, Model: r.model, ID: id}
					}
				}
			}
		case "r":
			r.loading = true
			r.page = 0
			return tea.Batch(r.spinner.Tick, r.loadRecords(nil, 0))

		// 세로 페이지: ←→ (Shift 없이)
		case "right":
			return r.nextPage()
		case "left":
			return r.prevPage()

		// 가로 스크롤: Shift+←→ 또는 tab/shift+tab
		case "shift+right", "tab":
			r.scrollRight()
			return nil
		case "shift+left", "shift+tab":
			r.scrollLeft()
			return nil

		default:
			var cmd tea.Cmd
			r.table, cmd = r.table.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...)
}

func (r *RecordListScreen) handleSearchInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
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

// rebuildTable은 현재 보이는 컬럼만으로 테이블을 재구성한다
func (r *RecordListScreen) rebuildTable() {
	if r.width == 0 {
		return
	}

	visFields := r.visibleFields()
	if len(visFields) == 0 {
		return
	}

	// ID 컬럼(고정) + 보이는 필드 컬럼
	idWidth := 7
	remaining := r.width - idWidth - 4
	colWidth := remaining / len(visFields)
	if colWidth < 10 {
		colWidth = 10
	}
	if colWidth > 40 {
		colWidth = 40
	}

	columns := []table.Column{{Title: "  ID", Width: idWidth}}
	for _, f := range visFields {
		columns = append(columns, table.Column{Title: f, Width: colWidth})
	}

	// 행 데이터: id(고정) + 보이는 필드만
	allVisFields := append([]string{"id"}, visFields...)
	rows := make([]table.Row, len(r.records))
	for i, rec := range r.records {
		row := make(table.Row, len(allVisFields))
		for j, f := range allVisFields {
			row[j] = formatFieldValue(rec[f])
		}
		rows[i] = row
	}

	tableHeight := r.height - 1 // 상태바(1줄) 제외, 나머지 전부 테이블
	if tableHeight < 3 {
		tableHeight = 3
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(tableHeight),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(ColorPrimaryDim).
		BorderBottom(true).
		Bold(true).
		Foreground(ColorAccent).
		Background(ColorBgLight)
	s.Selected = s.Selected.
		Foreground(ColorFg).
		Background(ColorPrimaryDim).
		Bold(true)
	s.Cell = s.Cell.
		Foreground(ColorFgDim)
	t.SetStyles(s)

	r.table = t
}

func (r *RecordListScreen) View() string {
	if r.loading {
		loadingBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorAccent).
			Padding(1, 4).
			Foreground(ColorAccent).
			Render(fmt.Sprintf("%s  %s 데이터를 불러오는 중...", r.spinner.View(), r.model))
		return lipgloss.NewStyle().
			Width(r.width).
			Padding(2, 0).
			Align(lipgloss.Center).
			Render(loadingBox)
	}

	var b strings.Builder

	// ── 상태 바 ──
	pageSize := r.config.UI.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	maxPage := 0
	if r.total > 0 {
		maxPage = (r.total - 1) / pageSize
	}

	modelBadge := BadgeStyle.Render(r.model)
	countInfo := lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true).
		Render(fmt.Sprintf(" %d건", r.total))
	pageInfo := lipgloss.NewStyle().Foreground(ColorFgDim).
		Render(fmt.Sprintf(" ◂ %d/%d ▸", r.page+1, maxPage+1))

	statusLine := lipgloss.JoinHorizontal(lipgloss.Center,
		"  ", modelBadge, "  ", countInfo, "   ", pageInfo,
	)

	// 가로 스크롤 인디케이터
	if r.canScrollH() {
		visCols := r.visibleColCount()
		colEnd := r.colOffset + visCols
		if colEnd > len(r.fields) {
			colEnd = len(r.fields)
		}

		// 좌우 화살표 (스크롤 가능 방향만 하이라이트)
		leftArrow := lipgloss.NewStyle().Foreground(ColorBgHover).Render("◁")
		rightArrow := lipgloss.NewStyle().Foreground(ColorBgHover).Render("▷")
		if r.colOffset > 0 {
			leftArrow = lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true).Render("◀")
		}
		if colEnd < len(r.fields) {
			rightArrow = lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true).Render("▶")
		}

		colInfo := lipgloss.NewStyle().Foreground(ColorFgDim).
			Render(fmt.Sprintf(" %s %d-%d / %d 컬럼 %s",
				leftArrow, r.colOffset+1, colEnd, len(r.fields), rightArrow))
		statusLine = lipgloss.JoinHorizontal(lipgloss.Center, statusLine, "   ", colInfo)
	}

	// 검색 바
	if r.searching {
		searchBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSecondary).
			Padding(0, 1).
			Foreground(ColorFg).
			Render("🔍 " + r.search.View())
		statusLine = lipgloss.JoinHorizontal(lipgloss.Center, statusLine, "   ", searchBox)
	}

	b.WriteString(statusLine + "\n")
	b.WriteString(r.table.View())

	return b.String()
}

// formatFieldValue는 필드 값을 순수 텍스트로 변환한다.
// 주의: bubbles/table 셀에는 ANSI 스타일 코드를 넣으면 너비 계산이 깨지므로 순수 문자열만 반환한다.
func formatFieldValue(v interface{}) string {
	if v == nil || v == false {
		return "·"
	}
	switch val := v.(type) {
	case bool:
		if val {
			return "✓"
		}
		return "✗"
	case []interface{}:
		if len(val) == 2 {
			s := fmt.Sprintf("%v", val[1])
			if len(s) > 30 {
				return s[:27] + "…"
			}
			return s
		}
		return fmt.Sprintf("%v", val)
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 30 {
			return s[:27] + "…"
		}
		return s
	}
}
