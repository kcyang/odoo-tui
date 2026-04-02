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
	fieldKeys []string // 정렬된 필드 이름 목록
	cursor    int      // 현재 선택된 필드 인덱스
	offset    int      // 스크롤 오프셋
	loading   bool

	spinner spinner.Model
	width   int
	height  int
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

// loadData는 Odoo에서 필드 메타데이터와 레코드 데이터를 비동기로 로드한다
func (r *RecordDetailScreen) loadData() tea.Cmd {
	return func() tea.Msg {
		// 필드 메타데이터 로드 (에러 무시 - 없어도 기본 동작 가능)
		fieldDefs, _ := r.client.FieldsGet(r.model)

		// 레코드 데이터 로드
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

// SetSize는 화면 크기를 설정한다
func (r *RecordDetailScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
}

// Update는 메시지를 처리하고 상태를 업데이트한다
func (r *RecordDetailScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case recordDetailDataMsg:
		r.record = msg.Record
		r.fieldDefs = msg.FieldDefs
		r.loading = false

		// 필드 이름 알파벳 순 정렬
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
			// 레코드 리스트 화면으로 돌아가기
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
		case "enter":
			// many2one 필드이면 관련 레코드로 드릴다운
			return r.drillDown()
		}
	}

	return nil
}

// drillDown - 현재 선택된 필드가 many2one이면 해당 레코드 상세 화면으로 이동한다
func (r *RecordDetailScreen) drillDown() tea.Cmd {
	if r.cursor >= len(r.fieldKeys) {
		return nil
	}

	fieldName := r.fieldKeys[r.cursor]
	val := r.record[fieldName]

	// many2one 필드는 [id, "name"] 형태의 배열
	arr, ok := val.([]interface{})
	if !ok || len(arr) != 2 {
		return nil
	}

	// fieldDefs에서 관련 모델(relation) 확인
	var relation string
	if r.fieldDefs != nil {
		if fd, ok := r.fieldDefs[fieldName]; ok && fd.Relation != "" {
			relation = fd.Relation
		}
	}
	if relation == "" {
		return nil
	}

	// ID 추출 (JSON 숫자는 float64로 파싱됨)
	var relID int
	switch id := arr[0].(type) {
	case float64:
		relID = int(id)
	}
	if relID == 0 {
		return nil
	}

	return func() tea.Msg {
		return SwitchScreenMsg{
			Screen: ScreenRecordDetail,
			Model:  relation,
			ID:     relID,
		}
	}
}

// ensureVisible - 커서가 보이는 영역 내에 있도록 오프셋을 조정한다
func (r *RecordDetailScreen) ensureVisible() {
	visibleLines := r.height - 4 // 타이틀 + 여백 제외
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

// View는 화면을 렌더링하고 문자열을 반환한다
func (r *RecordDetailScreen) View() string {
	if r.loading {
		return lipgloss.NewStyle().Padding(1, 2).Render(
			fmt.Sprintf("%s 레코드 #%d 로딩 중...", r.spinner.View(), r.recordID),
		)
	}

	if r.record == nil {
		return "데이터 없음"
	}

	var b strings.Builder

	title := TitleStyle.Render(fmt.Sprintf("  %s #%d", r.model, r.recordID))
	b.WriteString(title + "\n\n")

	labelStyle := lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Bold(true).
		Width(25).
		Align(lipgloss.Right)

	// 선택된 필드용 강조 스타일
	activeLabelStyle := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Width(25).
		Align(lipgloss.Right)

	valueStyle := lipgloss.NewStyle().
		Foreground(ColorFg).
		PaddingLeft(2)

	// many2one 드릴다운 힌트 스타일
	m2oHintStyle := lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Italic(true)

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

		ls := labelStyle
		prefix := "  "
		if i == r.cursor {
			ls = activeLabelStyle
			prefix = "▸ "
		}

		label := ls.Render(k)
		value := valueStyle.Render(formatDetailValue(v))

		// 선택된 many2one 필드이면 Enter 힌트 표시
		if i == r.cursor && r.isMany2one(k) {
			value += m2oHintStyle.Render("  ↵ 이동")
		}

		b.WriteString(prefix + label + value + "\n")
	}

	// 스크롤 상태 표시
	if len(r.fieldKeys) > visibleLines {
		scrollInfo := SubtitleStyle.Render(
			fmt.Sprintf("\n  %d/%d 필드  (↑↓/jk 이동, Enter: 관련 레코드 이동, b/Esc: 뒤로)", r.cursor+1, len(r.fieldKeys)),
		)
		b.WriteString(scrollInfo)
	}

	return b.String()
}

// isMany2one - 필드가 many2one 타입인지 확인한다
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
