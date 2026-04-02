package tui

import (
	"fmt"
	"sort"
	"strings"

	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/lipgloss"
)

// fieldPickerItem은 필드 선택 목록의 항목이다
type fieldPickerItem struct {
	name     string
	label    string // FieldDef.String (한글 레이블)
	typeName string // char, many2one, integer 등
	selected bool
}

// fieldPicker는 필드 선택 팝업의 상태를 관리한다
type fieldPicker struct {
	active       bool
	model        string
	items        []fieldPickerItem
	cursor       int
	offset       int // 스크롤 오프셋
	visibleLines int // 캐시된 보이는 행 수
}

// initFieldPicker는 모델의 필드 정보를 로드하여 필드 선택 팝업을 초기화한다.
// 선택된 필드는 currentFields 순서대로 상단에, 미선택 필드는 이름순으로 하단에 배치한다.
func initFieldPicker(model string, currentFields []string, fieldDefs map[string]odoo.FieldDef) fieldPicker {
	selected := make(map[string]bool)
	for _, f := range currentFields {
		selected[f] = true
	}

	// 1) 선택된 필드: currentFields 순서 유지
	var selectedItems []fieldPickerItem
	for _, name := range currentFields {
		fd, ok := fieldDefs[name]
		if !ok {
			continue
		}
		selectedItems = append(selectedItems, fieldPickerItem{
			name: name, label: fd.String, typeName: fd.Type, selected: true,
		})
	}

	// 2) 미선택 필드: 이름순 정렬
	var unselectedItems []fieldPickerItem
	for name, fd := range fieldDefs {
		if isInternalField(name) || selected[name] {
			continue
		}
		unselectedItems = append(unselectedItems, fieldPickerItem{
			name: name, label: fd.String, typeName: fd.Type, selected: false,
		})
	}
	sort.Slice(unselectedItems, func(i, j int) bool {
		return unselectedItems[i].name < unselectedItems[j].name
	})

	// 선택된 항목 먼저, 미선택 항목 뒤에
	items := append(selectedItems, unselectedItems...)

	return fieldPicker{
		active: true,
		model:  model,
		items:  items,
	}
}

// isInternalField는 내부 기술 필드를 판별한다
func isInternalField(name string) bool {
	internals := map[string]bool{
		"__last_update": true, "write_uid": true, "write_date": true,
		"create_uid": true, "create_date": true, "display_name": true, "id": true,
	}
	return internals[name] || strings.HasPrefix(name, "__")
}

// selectedFields는 선택된 필드를 현재 배열 순서대로 반환한다
func (fp *fieldPicker) selectedFields() []string {
	var fields []string
	for _, item := range fp.items {
		if item.selected {
			fields = append(fields, item.name)
		}
	}
	if len(fields) == 0 {
		fields = []string{"name"}
	}
	return fields
}

func (fp *fieldPicker) selectedCount() int {
	n := 0
	for _, item := range fp.items {
		if item.selected {
			n++
		}
	}
	return n
}

// toggle은 현재 커서 위치의 필드 선택을 토글한다
func (fp *fieldPicker) toggle() {
	if fp.cursor < len(fp.items) {
		fp.items[fp.cursor].selected = !fp.items[fp.cursor].selected
	}
}

func (fp *fieldPicker) selectAll(v bool) {
	for i := range fp.items {
		fp.items[i].selected = v
	}
}

// moveUp은 현재 커서의 항목을 한 칸 위로 이동한다
func (fp *fieldPicker) moveUp() {
	if fp.cursor <= 0 || fp.cursor >= len(fp.items) {
		return
	}
	fp.items[fp.cursor], fp.items[fp.cursor-1] = fp.items[fp.cursor-1], fp.items[fp.cursor]
	fp.cursor--
}

// moveDown은 현재 커서의 항목을 한 칸 아래로 이동한다
func (fp *fieldPicker) moveDown() {
	if fp.cursor < 0 || fp.cursor >= len(fp.items)-1 {
		return
	}
	fp.items[fp.cursor], fp.items[fp.cursor+1] = fp.items[fp.cursor+1], fp.items[fp.cursor]
	fp.cursor++
}

// pageUp/pageDown
func (fp *fieldPicker) pageUp() {
	step := fp.visibleLines
	if step < 1 {
		step = 10
	}
	fp.cursor -= step
	if fp.cursor < 0 {
		fp.cursor = 0
	}
}

func (fp *fieldPicker) pageDown() {
	step := fp.visibleLines
	if step < 1 {
		step = 10
	}
	fp.cursor += step
	if fp.cursor >= len(fp.items) {
		fp.cursor = len(fp.items) - 1
	}
}

func (fp *fieldPicker) ensureVisible() {
	vl := fp.visibleLines
	if vl < 1 {
		return
	}
	if fp.cursor < fp.offset {
		fp.offset = fp.cursor
	}
	if fp.cursor >= fp.offset+vl {
		fp.offset = fp.cursor - vl + 1
	}
}

// ── 렌더링 ──────────────────────────────────────────────

func (fp *fieldPicker) render(width, height int) string {
	popupWidth := 64
	if popupWidth > width-4 {
		popupWidth = width - 4
	}
	innerWidth := popupWidth - 6

	vl := height - 10
	if vl < 5 {
		vl = 5
	}
	if vl > len(fp.items) {
		vl = len(fp.items)
	}
	fp.visibleLines = vl
	fp.ensureVisible()

	var b strings.Builder

	// 헤더
	modelBadge := BadgeStyle.Render(fp.model)
	countBadge := lipgloss.NewStyle().
		Foreground(ColorBg).Background(ColorSecondary).Bold(true).Padding(0, 1).
		Render(fmt.Sprintf("%d개 선택", fp.selectedCount()))
	b.WriteString(modelBadge + "  " + countBadge + "\n")
	b.WriteString(Divider(innerWidth) + "\n")

	// 필드 목록
	endIdx := fp.offset + vl
	if endIdx > len(fp.items) {
		endIdx = len(fp.items)
	}

	for i := fp.offset; i < endIdx; i++ {
		item := fp.items[i]
		isCursor := i == fp.cursor

		// 순번 (선택된 항목만)
		var orderNum string
		if item.selected {
			idx := fp.selectedIndex(i)
			orderNum = lipgloss.NewStyle().Foreground(ColorGold).Bold(true).
				Width(3).Align(lipgloss.Right).
				Render(fmt.Sprintf("%d", idx+1))
		} else {
			orderNum = lipgloss.NewStyle().Width(3).Render(" ")
		}

		// 체크박스
		var checkbox string
		if item.selected {
			checkbox = lipgloss.NewStyle().Foreground(ColorSuccess).Bold(true).Render("◉")
		} else {
			checkbox = lipgloss.NewStyle().Foreground(ColorBgHover).Render("○")
		}

		// 타입
		typeBadge := lipgloss.NewStyle().
			Foreground(fieldTypeColor(item.typeName)).Width(4).
			Render(fieldTypeAbbr(item.typeName))

		// 이름
		nameWidth := 22
		nameStyle := lipgloss.NewStyle().Foreground(ColorFgDim).Width(nameWidth)
		if item.selected {
			nameStyle = nameStyle.Foreground(ColorFg).Bold(true)
		}
		name := item.name
		if len(name) > nameWidth {
			name = name[:nameWidth-1] + "…"
		}

		// 레이블
		maxLabel := innerWidth - 42
		if maxLabel < 5 {
			maxLabel = 5
		}
		label := item.label
		if len(label) > maxLabel {
			label = label[:maxLabel-1] + "…"
		}
		labelStyle := lipgloss.NewStyle().Foreground(ColorMuted)

		line := fmt.Sprintf("%s %s %s %s %s",
			orderNum, checkbox, typeBadge, nameStyle.Render(name), labelStyle.Render(label))

		if isCursor {
			b.WriteString(lipgloss.NewStyle().
				Background(ColorBgLight).Width(innerWidth).
				Render("▸"+line) + "\n")
		} else {
			b.WriteString(" " + line + "\n")
		}
	}

	// 스크롤바
	if len(fp.items) > vl {
		progress := float64(fp.cursor+1) / float64(len(fp.items))
		barW := 15
		filled := int(progress * float64(barW))
		bar := lipgloss.NewStyle().Foreground(ColorAccent).Render(strings.Repeat("█", filled))
		bar += lipgloss.NewStyle().Foreground(ColorBgHover).Render(strings.Repeat("░", barW-filled))
		b.WriteString("\n " + bar +
			lipgloss.NewStyle().Foreground(ColorFgDim).Render(fmt.Sprintf(" %d/%d", fp.cursor+1, len(fp.items))))
	}

	// 도움말
	b.WriteString("\n" + Divider(innerWidth) + "\n")
	help := lipgloss.NewStyle().Foreground(ColorFgDim)
	b.WriteString(help.Render(" Space 토글  Ctrl+↑↓ 순서이동  PgUp/Dn 페이지") + "\n")
	b.WriteString(help.Render(" a 전체선택  n 전체해제  Enter 적용  Esc 취소"))

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(ColorAccent).
		Padding(1, 2).Width(popupWidth).
		Render(b.String())

	return lipgloss.NewStyle().
		Width(width).Height(height - 2).
		Align(lipgloss.Center, lipgloss.Center).
		Render(box)
}

// selectedIndex는 i번째 항목이 선택된 항목 중 몇 번째인지 반환한다 (0-based)
func (fp *fieldPicker) selectedIndex(idx int) int {
	n := 0
	for i := 0; i < idx; i++ {
		if fp.items[i].selected {
			n++
		}
	}
	return n
}

// ── 유틸리티 ────────────────────────────────────────────

func fieldTypeAbbr(t string) string {
	switch t {
	case "char":
		return "chr"
	case "text":
		return "txt"
	case "html":
		return "htm"
	case "integer":
		return "int"
	case "float":
		return "flt"
	case "monetary":
		return "mon"
	case "boolean":
		return "bol"
	case "date":
		return "dat"
	case "datetime":
		return "dtm"
	case "many2one":
		return "m2o"
	case "one2many":
		return "o2m"
	case "many2many":
		return "m2m"
	case "selection":
		return "sel"
	case "binary":
		return "bin"
	default:
		if len(t) >= 3 {
			return t[:3]
		}
		return t
	}
}

func fieldTypeColor(t string) lipgloss.Color {
	switch t {
	case "char", "text", "html":
		return ColorFieldChar
	case "integer", "float", "monetary":
		return ColorFieldNumber
	case "boolean":
		return ColorFieldBool
	case "date", "datetime":
		return ColorFieldDate
	case "many2one":
		return ColorFieldM2O
	case "one2many", "many2many":
		return lipgloss.Color("#FB923C")
	case "selection":
		return ColorFieldSelect
	default:
		return ColorMuted
	}
}
