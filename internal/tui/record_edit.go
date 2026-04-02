package tui

import (
	"fmt"
	"strconv"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// editField - 편집 가능한 필드 정의
type editField struct {
	name      string
	label     string
	fieldType string
	input     textinput.Model
}

// RecordEditScreen - 레코드 편집/생성 화면
type RecordEditScreen struct {
	client   *odoo.OdooClient
	config   *config.Config
	model    string
	recordID int // 0이면 생성 모드
	fields   []editField
	cursor   int
	saving   bool
	err      error

	spinner spinner.Model
	width   int
	height  int
}

// NewRecordEditScreen은 새 레코드 편집/생성 화면을 생성한다
func NewRecordEditScreen(client *odoo.OdooClient, cfg *config.Config, model string, recordID int, record map[string]interface{}) *RecordEditScreen {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	// 편집 가능한 필드 목록 조회
	editableFields := odoo.FieldsForModel(model)
	var fields []editField

	for _, fname := range editableFields {
		ti := textinput.New()
		ti.Placeholder = fname
		ti.CharLimit = 256

		// 기존 레코드 값이 있으면 입력란에 설정
		var currentVal string
		if record != nil {
			currentVal = formatEditValue(record[fname])
		}
		ti.SetValue(currentVal)

		fields = append(fields, editField{
			name:      fname,
			label:     fname,
			fieldType: guessFieldType(fname),
			input:     ti,
		})
	}

	// 첫 번째 필드에 포커스
	if len(fields) > 0 {
		fields[0].input.Focus()
	}

	return &RecordEditScreen{
		client:   client,
		config:   cfg,
		model:    model,
		recordID: recordID,
		fields:   fields,
		spinner:  s,
	}
}

// SetSize는 화면 크기를 설정한다
func (r *RecordEditScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
}

// Init는 화면 초기화 커맨드를 반환한다
func (r *RecordEditScreen) Init() tea.Cmd {
	if len(r.fields) > 0 {
		return textinput.Blink
	}
	return nil
}

// Update는 메시지를 처리하고 상태를 업데이트한다
func (r *RecordEditScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			// 취소하고 레코드 리스트로 돌아가기
			return func() tea.Msg {
				return SwitchScreenMsg{Screen: ScreenRecordList, Model: r.model}
			}
		case "tab", "down":
			// 다음 필드로 이동
			if len(r.fields) > 0 {
				r.fields[r.cursor].input.Blur()
				r.cursor = (r.cursor + 1) % len(r.fields)
				r.fields[r.cursor].input.Focus()
				return textinput.Blink
			}
		case "shift+tab", "up":
			// 이전 필드로 이동
			if len(r.fields) > 0 {
				r.fields[r.cursor].input.Blur()
				r.cursor = (r.cursor - 1 + len(r.fields)) % len(r.fields)
				r.fields[r.cursor].input.Focus()
				return textinput.Blink
			}
		case "ctrl+s":
			// 저장 실행
			return r.save()
		}

	case RecordSavedMsg:
		// 저장 완료 후 레코드 리스트로 이동
		r.saving = false
		return func() tea.Msg {
			return SwitchScreenMsg{Screen: ScreenRecordList, Model: r.model}
		}

	case ErrorMsg:
		// 에러 표시
		r.err = msg.Err
		r.saving = false
		return nil

	case spinner.TickMsg:
		// 저장 중 스피너 업데이트
		if r.saving {
			var cmd tea.Cmd
			r.spinner, cmd = r.spinner.Update(msg)
			return cmd
		}
	}

	// 현재 포커스된 필드 입력 업데이트
	if r.cursor < len(r.fields) {
		var cmd tea.Cmd
		r.fields[r.cursor].input, cmd = r.fields[r.cursor].input.Update(msg)
		return cmd
	}

	return nil
}

// save는 현재 입력값을 Odoo에 저장하는 커맨드를 반환한다
func (r *RecordEditScreen) save() tea.Cmd {
	r.saving = true
	return tea.Batch(r.spinner.Tick, func() tea.Msg {
		// 필드 값을 타입에 맞게 변환
		values := make(map[string]interface{})
		for _, f := range r.fields {
			val := f.input.Value()
			if val == "" {
				continue
			}
			switch f.fieldType {
			case "integer":
				if n, err := strconv.Atoi(val); err == nil {
					values[f.name] = n
				}
			case "float":
				if n, err := strconv.ParseFloat(val, 64); err == nil {
					values[f.name] = n
				}
			case "boolean":
				values[f.name] = strings.ToLower(val) == "true" || val == "1"
			default:
				values[f.name] = val
			}
		}

		// 편집 모드: Write, 생성 모드: Create
		if r.recordID > 0 {
			if err := r.client.Write(r.model, []int{r.recordID}, values); err != nil {
				return ErrorMsg{Err: err}
			}
			return RecordSavedMsg{ID: r.recordID, Model: r.model}
		}

		id, err := r.client.Create(r.model, values)
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return RecordSavedMsg{ID: id, Model: r.model}
	})
}

// View는 화면을 렌더링하고 문자열을 반환한다
func (r *RecordEditScreen) View() string {
	var b strings.Builder

	// 제목 렌더링 (편집/생성 모드 구분)
	mode := "편집"
	if r.recordID == 0 {
		mode = "생성"
	}
	var title string
	if r.recordID > 0 {
		title = TitleStyle.Render(fmt.Sprintf("  %s %s #%d", r.model, mode, r.recordID))
	} else {
		title = TitleStyle.Render(fmt.Sprintf("  %s %s", r.model, mode))
	}
	b.WriteString(title + "\n\n")

	// 저장 중이면 스피너 표시
	if r.saving {
		b.WriteString(fmt.Sprintf("  %s 저장 중...\n", r.spinner.View()))
		return b.String()
	}

	// 에러 배너 표시
	if r.err != nil {
		b.WriteString(ErrorStyle.Render("  ⚠ "+r.err.Error()) + "\n\n")
	}

	// 필드 목록 렌더링
	labelStyle := lipgloss.NewStyle().Width(20).Foreground(ColorSecondary)
	activeLabel := labelStyle.Copy().Bold(true).Foreground(ColorPrimary)

	for i, f := range r.fields {
		ls := labelStyle
		if i == r.cursor {
			ls = activeLabel
			b.WriteString("▸ ")
		} else {
			b.WriteString("  ")
		}
		b.WriteString(ls.Render(f.label) + " " + f.input.View() + "\n")
	}

	b.WriteString("\n  " + FooterDescStyle.Render("Tab: 다음 필드  Ctrl+S: 저장  Esc: 취소"))

	return b.String()
}

// formatEditValue는 필드 값을 편집용 문자열로 변환한다
func formatEditValue(v interface{}) string {
	if v == nil || v == false {
		return ""
	}
	switch val := v.(type) {
	case []interface{}:
		// many2one 필드: [id, name] → name만 표시
		if len(val) == 2 {
			return fmt.Sprintf("%v", val[1])
		}
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	}
	return fmt.Sprintf("%v", v)
}

// guessFieldType은 필드 이름으로 타입을 추측한다 (휴리스틱)
func guessFieldType(name string) string {
	if strings.HasSuffix(name, "_id") || strings.HasSuffix(name, "_ids") {
		return "many2one"
	}
	if strings.Contains(name, "amount") || strings.Contains(name, "price") ||
		strings.Contains(name, "revenue") || strings.Contains(name, "probability") {
		return "float"
	}
	if strings.Contains(name, "active") || strings.HasPrefix(name, "is_") {
		return "boolean"
	}
	return "char"
}
