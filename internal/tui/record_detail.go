package tui

import (
	"fmt"
	"sort"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// recordDetailDataMsg - 레코드 상세 데이터 + 필드 메타데이터 로드 완료 (내부 메시지)
type recordDetailDataMsg struct {
	Record    map[string]interface{}
	FieldDefs map[string]odoo.FieldDef
}

// RecordDetailScreen - 레코드 상세 화면
type RecordDetailScreen struct {
	client    *odoo.OdooClient
	config    *config.Config
	model     string
	recordID  int
	record    map[string]interface{}
	fieldDefs map[string]odoo.FieldDef
	fieldKeys []string
	cursor    int
	offset    int
	loading   bool

	spinner spinner.Model
	width   int
	height  int
}

func NewRecordDetailScreen(client *odoo.OdooClient, cfg *config.Config, model string, recordID int) *RecordDetailScreen {
	s := spinner.New()
	s.Spinner = spinner.MiniDot
	s.Style = lipgloss.NewStyle().Foreground(ColorAccent)

	return &RecordDetailScreen{
		client:   client,
		config:   cfg,
		model:    model,
		recordID: recordID,
		loading:  true,
		spinner:  s,
	}
}

func (r *RecordDetailScreen) Init() tea.Cmd {
	return tea.Batch(r.spinner.Tick, r.loadData())
}

func (r *RecordDetailScreen) loadData() tea.Cmd {
	return func() tea.Msg {
		fieldDefs, _ := r.client.FieldsGet(r.model)
		records, err := r.client.Read(r.model, []int{r.recordID}, nil)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("read 실패: %w", err)}
		}
		if len(records) == 0 {
			return ErrorMsg{Err: fmt.Errorf("레코드를 찾을 수 없음: %s/%d", r.model, r.recordID)}
		}
		return recordDetailDataMsg{Record: records[0], FieldDefs: fieldDefs}
	}
}

func (r *RecordDetailScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
}

func (r *RecordDetailScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case recordDetailDataMsg:
		r.record = msg.Record
		r.fieldDefs = msg.FieldDefs
		r.loading = false
		r.fieldKeys = make([]string, 0, len(r.record))
		for k := range r.record {
			r.fieldKeys = append(r.fieldKeys, k)
		}
		sort.Strings(r.fieldKeys)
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
			return func() tea.Msg {
				return SwitchScreenMsg{Screen: ScreenRecordList, Model: r.model}
			}
		case "up", "k":
			if r.cursor > 0 {
				r.cursor--
				r.ensureVisible()
			}
			return nil
		case "down", "j":
			if r.cursor < len(r.fieldKeys)-1 {
				r.cursor++
				r.ensureVisible()
			}
			return nil
		case "pgup":
			step := r.height - 4
			if step < 1 {
				step = 10
			}
			r.cursor -= step
			if r.cursor < 0 {
				r.cursor = 0
			}
			r.ensureVisible()
			return nil
		case "pgdown":
			step := r.height - 4
			if step < 1 {
				step = 10
			}
			r.cursor += step
			if r.cursor >= len(r.fieldKeys) {
				r.cursor = len(r.fieldKeys) - 1
			}
			r.ensureVisible()
			return nil
		case "home":
			r.cursor = 0
			r.ensureVisible()
			return nil
		case "end":
			r.cursor = len(r.fieldKeys) - 1
			r.ensureVisible()
			return nil
		case "enter":
			return r.drillDown()
		}
	}

	return nil
}

func (r *RecordDetailScreen) drillDown() tea.Cmd {
	if r.cursor >= len(r.fieldKeys) {
		return nil
	}
	fieldName := r.fieldKeys[r.cursor]
	val := r.record[fieldName]
	arr, ok := val.([]interface{})
	if !ok || len(arr) != 2 {
		return nil
	}
	var relation string
	if r.fieldDefs != nil {
		if fd, ok := r.fieldDefs[fieldName]; ok && fd.Relation != "" {
			relation = fd.Relation
		}
	}
	if relation == "" {
		return nil
	}
	var relID int
	if id, ok := arr[0].(float64); ok {
		relID = int(id)
	}
	if relID == 0 {
		return nil
	}
	return func() tea.Msg {
		return SwitchScreenMsg{Screen: ScreenRecordDetail, Model: relation, ID: relID}
	}
}

func (r *RecordDetailScreen) ensureVisible() {
	visibleLines := r.height - 4
	if visibleLines < 1 {
		visibleLines = 1
	}
	if r.cursor < r.offset {
		r.offset = r.cursor
	}
	if r.cursor >= r.offset+visibleLines {
		r.offset = r.cursor - visibleLines + 1
	}
}

func (r *RecordDetailScreen) View() string {
	if r.loading {
		loadingBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorAccent).
			Padding(1, 4).
			Foreground(ColorAccent).
			Render(fmt.Sprintf("%s  레코드 #%d 데이터를 불러오는 중...", r.spinner.View(), r.recordID))

		return lipgloss.NewStyle().
			Width(r.width).
			Padding(2, 0).
			Align(lipgloss.Center).
			Render(loadingBox)
	}

	if r.record == nil {
		return "데이터 없음"
	}

	var b strings.Builder

	// 타이틀: 모델 뱃지 + ID 뱃지
	modelBadge := BadgeStyle.Render(r.model)
	idBadge := lipgloss.NewStyle().
		Foreground(ColorBg).
		Background(ColorSecondary).
		Bold(true).
		Padding(0, 1).
		Render(fmt.Sprintf("#%d", r.recordID))

	b.WriteString(fmt.Sprintf("  %s  %s\n", modelBadge, idBadge))
	b.WriteString(Divider(r.width) + "\n")

	// 스타일 정의
	labelWidth := 25
	labelNormal := lipgloss.NewStyle().
		Foreground(ColorFgDim).
		Width(labelWidth).
		Align(lipgloss.Right)
	labelActive := lipgloss.NewStyle().
		Foreground(ColorAccent).
		Bold(true).
		Width(labelWidth).
		Align(lipgloss.Right)
	sepStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#334155"))

	// 보이는 영역 계산
	visibleLines := r.height - 4
	if visibleLines < 1 {
		visibleLines = len(r.fieldKeys)
	}
	endIdx := r.offset + visibleLines
	if endIdx > len(r.fieldKeys) {
		endIdx = len(r.fieldKeys)
	}

	for i := r.offset; i < endIdx; i++ {
		k := r.fieldKeys[i]
		v := r.record[k]

		// 필드 타입 판별 및 색상 적용
		isM2O := r.isMany2one(k)
		fieldType := r.getFieldType(k)

		ls := labelNormal
		prefix := "  "
		if i == r.cursor {
			ls = labelActive
			prefix = lipgloss.NewStyle().Foreground(ColorAccent).Bold(true).Render("▸ ")
		}

		label := ls.Render(k)
		sep := sepStyle.Render(" │ ")
		value := r.renderValue(v, fieldType, isM2O, i == r.cursor)

		b.WriteString(prefix + label + sep + value + "\n")
	}

	// 스크롤 인디케이터 바
	if len(r.fieldKeys) > visibleLines {
		b.WriteString("\n")
		// 프로그레스 바 스타일
		progress := float64(r.cursor+1) / float64(len(r.fieldKeys))
		barWidth := 20
		filled := int(progress * float64(barWidth))
		bar := lipgloss.NewStyle().Foreground(ColorAccent).Render(strings.Repeat("█", filled))
		bar += lipgloss.NewStyle().Foreground(ColorBgHover).Render(strings.Repeat("░", barWidth-filled))

		info := lipgloss.NewStyle().Foreground(ColorFgDim).Render(
			fmt.Sprintf("  %s  %d / %d 필드", bar, r.cursor+1, len(r.fieldKeys)),
		)
		b.WriteString(info)
	}

	return b.String()
}

// getFieldType은 필드의 Odoo 타입을 반환한다
func (r *RecordDetailScreen) getFieldType(fieldName string) string {
	if r.fieldDefs != nil {
		if fd, ok := r.fieldDefs[fieldName]; ok {
			return fd.Type
		}
	}
	return ""
}

// isMany2one은 필드가 many2one 타입인지 확인한다
func (r *RecordDetailScreen) isMany2one(fieldName string) bool {
	val := r.record[fieldName]
	arr, ok := val.([]interface{})
	if !ok || len(arr) != 2 {
		return false
	}
	if r.fieldDefs != nil {
		if fd, ok := r.fieldDefs[fieldName]; ok {
			return fd.Relation != ""
		}
	}
	return false
}

// renderValue는 필드 값을 타입별 색상으로 렌더링한다
func (r *RecordDetailScreen) renderValue(v interface{}, fieldType string, isM2O, isActive bool) string {
	if v == nil || v == false {
		return lipgloss.NewStyle().Foreground(ColorFieldEmpty).Italic(true).Render("— 비어있음 —")
	}

	switch val := v.(type) {
	case bool:
		if val {
			return lipgloss.NewStyle().Foreground(ColorFieldBool).Bold(true).Render("✓ true")
		}
		return lipgloss.NewStyle().Foreground(ColorFieldEmpty).Render("✗ false")

	case []interface{}:
		if len(val) == 2 {
			// many2one: 링크 스타일
			id := fmt.Sprintf("%v", val[0])
			name := fmt.Sprintf("%v", val[1])

			idPart := lipgloss.NewStyle().Foreground(ColorFieldEmpty).Render("[" + id + "]")
			namePart := lipgloss.NewStyle().Foreground(ColorFieldM2O).Bold(true).Render(" " + name)
			result := idPart + namePart

			if isActive && isM2O {
				hint := lipgloss.NewStyle().
					Foreground(ColorBg).
					Background(ColorSecondary).
					Bold(true).
					Padding(0, 1).
					Render("↵ Enter")
				result += "  " + hint
			}
			return result
		}
		// 일반 배열
		items := make([]string, len(val))
		for i, item := range val {
			items[i] = fmt.Sprintf("%v", item)
		}
		return lipgloss.NewStyle().Foreground(ColorFieldChar).Render(strings.Join(items, ", "))

	case float64:
		color := ColorFieldNumber
		var s string
		if val == float64(int(val)) {
			s = fmt.Sprintf("%d", int(val))
		} else {
			s = fmt.Sprintf("%.2f", val)
		}
		return lipgloss.NewStyle().Foreground(color).Render(s)

	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 120 {
			s = s[:117] + "…"
		}

		// 타입별 색상
		color := ColorFieldChar
		switch fieldType {
		case "date", "datetime":
			color = ColorFieldDate
		case "selection":
			color = ColorFieldSelect
		}
		return lipgloss.NewStyle().Foreground(color).Render(s)
	}
}

// formatDetailValue는 상세 화면용 필드 값을 포맷팅한다 (외부 사용)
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
		if len(val) == 2 {
			return fmt.Sprintf("[%v] %v", val[0], val[1])
		}
		items := make([]string, len(val))
		for i, item := range val {
			items[i] = fmt.Sprintf("%v", item)
		}
		return strings.Join(items, ", ")
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 200 {
			return s[:197] + "…"
		}
		return s
	}
}
