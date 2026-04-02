package tui

import (
	"fmt"
	"strings"
	"time"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// profileSwitch는 프로필 전환 오버레이 상태를 관리한다
type profileSwitch struct {
	active bool
	items  []string
	cursor int
}

// profileSwitchedMsg는 프로필 전환 완료 메시지다
type profileSwitchedMsg struct {
	profile *config.Profile
	client  *odoo.OdooClient
}

// App은 BubbleTea 루트 모델로, 전체 앱 상태를 관리한다
type App struct {
	config        *config.Config
	profile       *config.Profile
	client        *odoo.OdooClient
	width         int
	height        int
	ready         bool
	err           error
	screen        Screen
	model         string
	loading       bool
	recordList    *RecordListScreen
	modelPicker   *ModelPickerScreen  // 모델 선택 화면
	recordDetail  *RecordDetailScreen // 레코드 상세 화면
	// recordEdit *RecordEditScreen  // TODO: 편집/생성 기능 추가 시 활성화
	profileSwitch profileSwitch    // 프로필 전환 오버레이 상태
	fieldPicker   fieldPicker      // 필드 선택 팝업 상태
	fieldPrefs    *FieldPrefs      // 모델별 필드 선택 저장
	modelSearch   modelSearchOverlay // 모델 검색 오버레이 상태
}

// NewApp은 새 앱 인스턴스를 생성한다
func NewApp(cfg *config.Config, profile *config.Profile, client *odoo.OdooClient, initialModel string) *App {
	app := &App{
		config:  cfg,
		profile: profile,
		client:  client,
		screen:  ScreenRecordList,
	}

	// 초기 모델 결정: 인자 > 프로필 기본값 > res.partner
	if initialModel == "" {
		initialModel = profile.DefaultModel
	}
	if initialModel == "" {
		initialModel = "res.partner"
	}
	app.model = initialModel
	app.fieldPrefs = LoadFieldPrefs()
	app.recordList = NewRecordListScreenWithFields(client, cfg, initialModel, app.fieldPrefs.GetFields(initialModel))
	app.modelPicker = NewModelPickerScreen()

	return app
}

// Init는 앱 초기화 커맨드를 반환한다
func (a *App) Init() tea.Cmd {
	return a.recordList.Init()
}

// Update는 메시지를 처리하고 앱 상태를 업데이트한다
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// 터미널 크기 변경 처리
		a.width = msg.Width
		a.height = msg.Height
		a.ready = true
		// 헤더(1줄) + 푸터(1줄) + 여백(2줄) 제외한 높이를 콘텐츠 영역에 할당
		contentHeight := a.height - 4
		if a.recordList != nil {
			a.recordList.SetSize(a.width, contentHeight)
		}
		if a.modelPicker != nil {
			a.modelPicker.SetSize(a.width, contentHeight)
		}
		if a.recordDetail != nil {
			a.recordDetail.SetSize(a.width, contentHeight)
		}
		return a, nil

	case tea.KeyMsg:
		// 모델 검색 오버레이
		if a.modelSearch.active {
			return a.handleModelSearch(msg)
		}
		// 프로필 전환 오버레이
		if a.profileSwitch.active {
			return a.handleProfileSwitch(msg)
		}
		// 필드 선택 팝업
		if a.fieldPicker.active {
			return a.handleFieldPicker(msg)
		}
		// 텍스트 입력 모드 활성화 시 글로벌 단축키 무시 (입력에 집중)
		if a.screen == ScreenRecordList && a.recordList != nil && a.recordList.searching {
			cmd := a.recordList.Update(msg)
			return a, cmd
		}
		// 모델 선택 화면: list 필터링 중이면 글로벌 단축키 무시
		if a.screen == ScreenModelPicker && a.modelPicker != nil && a.modelPicker.isListBusy() {
			cmd := a.modelPicker.Update(msg)
			return a, cmd
		}
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "q":
			// 리스트 화면 또는 모델 선택 화면에서 q로 종료 허용 (상세 화면에서는 종료 금지)
			if a.screen == ScreenRecordList || a.screen == ScreenModelPicker {
				return a, tea.Quit
			}
		case "ctrl+p":
			// 프로필 전환 오버레이 표시
			var items []string
			for _, p := range a.config.Profiles {
				items = append(items, p.Name)
			}
			a.profileSwitch = profileSwitch{active: true, items: items}
			return a, nil
		case "m":
			// 모델 선택 화면으로 전환 (레코드 리스트 화면에서만)
			if a.screen == ScreenRecordList {
				a.screen = ScreenModelPicker
				return a, nil
			}
		case ":":
			// 모델 검색 오버레이 열기 (레코드 리스트 또는 모델 선택 화면에서)
			if a.screen == ScreenRecordList || a.screen == ScreenModelPicker {
				a.modelSearch = initModelSearch()
				return a, textinput.Blink
			}
		case "f":
			// 필드 선택 팝업 열기 (레코드 리스트 화면에서만)
			if a.screen == ScreenRecordList {
				return a, a.openFieldPicker()
			}
		// TODO: 편집/생성 기능 추가 시 활성화
		// case "c": 새 레코드 생성
		// case "e": 레코드 편집
		case "esc":
			// 모델 선택 화면 또는 레코드 상세 화면에서 뒤로가기
			if a.screen == ScreenModelPicker || a.screen == ScreenRecordDetail {
				a.screen = ScreenRecordList
				return a, nil
			}
		}

	case modelSearchResultMsg:
		// 모델 검색 결과 수신
		if msg.err != nil {
			a.modelSearch.state = msResult
			a.modelSearch.err = msg.err.Error()
		} else {
			a.modelSearch.state = msResult
			a.modelSearch.results = msg.results
			a.modelSearch.cursor = 0
			a.modelSearch.input.Blur()
		}
		return a, nil

	case ErrorMsg:
		a.err = msg.Err
		a.loading = false
		// 5초 후 에러 자동 소거
		return a, tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
			return ClearErrorMsg{}
		})

	case ClearErrorMsg:
		// 에러 배너 자동 소거
		a.err = nil
		return a, nil

	case fieldsLoadedForPickerMsg:
		// 필드 메타데이터 로드 완료 → 필드 선택 팝업 초기화
		currentFields := a.recordList.fields
		a.fieldPicker = initFieldPicker(a.model, currentFields, msg.fieldDefs)
		return a, nil

	// TODO: 편집/생성 기능 추가 시 활성화
	// case RecordSavedMsg: 저장 완료 후 리프레시

	case profileSwitchedMsg:
		// 이전 클라이언트의 연결 정리
		if a.client != nil {
			a.client.Close()
		}
		// 프로필 전환 완료 후 클라이언트와 프로필 교체, 화면 갱신
		a.profile = msg.profile
		a.client = msg.client
		a.config.ActiveProfile = msg.profile.Name
		a.recordList = NewRecordListScreenWithFields(a.client, a.config, a.model, a.fieldPrefs.GetFields(a.model))
		if a.ready {
			a.recordList.SetSize(a.width, a.height-4)
		}
		a.screen = ScreenRecordList
		return a, a.recordList.Init()

	case SwitchScreenMsg:
		a.screen = msg.Screen
		switch msg.Screen {
		case ScreenRecordDetail:
			// 레코드 상세 화면으로 전환
			a.recordDetail = NewRecordDetailScreen(a.client, a.config, msg.Model, msg.ID)
			if a.ready {
				a.recordDetail.SetSize(a.width, a.height-4)
			}
			return a, a.recordDetail.Init()
		case ScreenRecordList:
			// 모델이 변경되었거나 편집 후 돌아올 때 리프레시
			if msg.Model != "" && msg.Model != a.model {
				a.model = msg.Model
				a.recordList = NewRecordListScreenWithFields(a.client, a.config, msg.Model, a.fieldPrefs.GetFields(msg.Model))
			}
			if a.ready {
				a.recordList.SetSize(a.width, a.height-4)
			}
			return a, a.recordList.Init()
		}
		return a, nil
	}

	// 현재 화면의 Update로 메시지 전달
	var cmd tea.Cmd
	switch a.screen {
	case ScreenRecordList:
		if a.recordList != nil {
			cmd = a.recordList.Update(msg)
		}
	case ScreenModelPicker:
		if a.modelPicker != nil {
			cmd = a.modelPicker.Update(msg)
		}
	case ScreenRecordDetail:
		if a.recordDetail != nil {
			cmd = a.recordDetail.Update(msg)
		}
	}

	return a, cmd
}

// View는 현재 앱 화면을 렌더링한다
func (a *App) View() string {
	if !a.ready {
		return "로딩 중..."
	}

	// 헤더 렌더링
	header := RenderHeader(a.width, a.profile.Name, a.client.ServerVersion, a.profile.Auth.Login, a.model)

	// 현재 화면 콘텐츠 렌더링
	var content string
	switch a.screen {
	case ScreenRecordList:
		if a.recordList != nil {
			content = a.recordList.View()
		}
	case ScreenModelPicker:
		if a.modelPicker != nil {
			content = a.modelPicker.View()
		}
	case ScreenRecordDetail:
		if a.recordDetail != nil {
			content = a.recordDetail.View()
		}
	default:
		content = "화면 준비 중..."
	}

	// 에러 배너 (둥근 테두리 + 아이콘)
	if a.err != nil {
		errBanner := ErrorStyle.Width(a.width - 4).Render("  ✗  " + a.err.Error())
		content = lipgloss.JoinVertical(lipgloss.Left, errBanner, content)
	}

	// 오버레이 (프로필 전환, 필드 선택, 모델 검색)
	if a.modelSearch.active {
		content = a.renderModelSearchOverlay()
	} else if a.profileSwitch.active {
		content = a.renderProfileOverlay()
	} else if a.fieldPicker.active {
		content = a.fieldPicker.render(a.width, a.height-4)
	}

	// 화면별 푸터 렌더링
	var footer string
	switch a.screen {
	case ScreenModelPicker:
		footer = RenderFooter(a.width, []FooterItem{{"enter", "선택"}, {"/", "필터"}, {":", "직접입력"}, {"esc", "뒤로"}, {"q", "종료"}})
	case ScreenRecordDetail:
		footer = RenderFooter(a.width, DetailFooterItems())
	default:
		footer = RenderFooter(a.width, ListFooterItems())
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

// handleProfileSwitch는 프로필 전환 오버레이의 키 입력을 처리한다
func (a *App) handleProfileSwitch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if a.profileSwitch.cursor > 0 {
			a.profileSwitch.cursor--
		}
	case "down", "j":
		if a.profileSwitch.cursor < len(a.profileSwitch.items)-1 {
			a.profileSwitch.cursor++
		}
	case "enter":
		selectedName := a.profileSwitch.items[a.profileSwitch.cursor]
		a.profileSwitch.active = false
		return a, a.switchProfile(selectedName)
	case "esc", "ctrl+p":
		// 오버레이 닫기
		a.profileSwitch.active = false
	}
	return a, nil
}

// switchProfile은 지정한 이름의 프로필로 전환하는 커맨드를 반환한다
func (a *App) switchProfile(name string) tea.Cmd {
	return func() tea.Msg {
		profile, err := a.config.GetProfile(name)
		if err != nil {
			return ErrorMsg{Err: err}
		}

		// 새 클라이언트 생성 및 인증
		client := odoo.NewClient(profile.URL, profile.DB)
		var authErr error
		switch profile.Auth.Method {
		case "apikey":
			authErr = client.AuthenticateWithAPIKey(profile.Auth.Login, profile.Auth.APIKey)
		case "password":
			authErr = client.Authenticate(profile.Auth.Login, profile.Auth.Password)
		}
		if authErr != nil {
			return ErrorMsg{Err: fmt.Errorf("프로필 '%s' 인증 실패: %w", name, authErr)}
		}

		return profileSwitchedMsg{profile: profile, client: client}
	}
}

// renderProfileOverlay는 프로필 전환 오버레이를 렌더링한다
func (a *App) renderProfileOverlay() string {
	var b strings.Builder

	// 프로필 목록 렌더링
	for i, name := range a.profileSwitch.items {
		marker := "  "
		markerStyle := lipgloss.NewStyle().Foreground(ColorBgHover)
		if name == a.config.ActiveProfile {
			marker = "● "
			markerStyle = lipgloss.NewStyle().Foreground(ColorSuccess)
		}

		if i == a.profileSwitch.cursor {
			line := lipgloss.NewStyle().
				Foreground(ColorFg).
				Background(ColorPrimaryDim).
				Bold(true).
				Padding(0, 2).
				Render(markerStyle.Render(marker) + name)
			b.WriteString("  " + line + "\n")
		} else {
			line := lipgloss.NewStyle().
				Foreground(ColorFgDim).
				Padding(0, 2).
				Render(markerStyle.Render(marker) + name)
			b.WriteString("  " + line + "\n")
		}
	}

	listContent := b.String()

	// 전체를 둥근 테두리 박스로 감싸기
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent).
		Padding(1, 2).
		Width(40).
		Render(
			lipgloss.NewStyle().Foreground(ColorAccent).Bold(true).Render("◈ 프로필 전환") + "\n" +
				Divider(36) + "\n" +
				listContent + "\n" +
				lipgloss.NewStyle().Foreground(ColorFgDim).Render("  ↑↓ 이동  Enter 선택  Esc 취소"),
		)

	// 화면 중앙 정렬
	return lipgloss.NewStyle().
		Width(a.width).
		Height(a.height - 6).
		Align(lipgloss.Center, lipgloss.Center).
		Render(box)
}

// ── 필드 선택 팝업 ─────────────────────────────────────

// fieldsLoadedForPickerMsg는 필드 메타데이터 로드 완료 메시지다
type fieldsLoadedForPickerMsg struct {
	fieldDefs map[string]odoo.FieldDef
}

// openFieldPicker는 현재 모델의 필드 메타데이터를 비동기로 로드한다
func (a *App) openFieldPicker() tea.Cmd {
	model := a.model
	client := a.client
	return func() tea.Msg {
		fieldDefs, err := client.FieldsGet(model)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("필드 정보 로드 실패: %w", err)}
		}
		return fieldsLoadedForPickerMsg{fieldDefs: fieldDefs}
	}
}

// handleFieldPicker는 필드 선택 팝업의 키 입력을 처리한다
func (a *App) handleFieldPicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	// 커서 이동
	case "up", "k":
		if a.fieldPicker.cursor > 0 {
			a.fieldPicker.cursor--
		}
	case "down", "j":
		if a.fieldPicker.cursor < len(a.fieldPicker.items)-1 {
			a.fieldPicker.cursor++
		}
	case "pgup":
		a.fieldPicker.pageUp()
	case "pgdown":
		a.fieldPicker.pageDown()
	case "home":
		a.fieldPicker.cursor = 0
	case "end":
		a.fieldPicker.cursor = len(a.fieldPicker.items) - 1

	// 순서 이동 (Ctrl+↑↓ 또는 Shift+↑↓)
	case "ctrl+up", "shift+up":
		a.fieldPicker.moveUp()
	case "ctrl+down", "shift+down":
		a.fieldPicker.moveDown()

	// 선택 토글
	case " ":
		a.fieldPicker.toggle()
	case "a":
		a.fieldPicker.selectAll(true)
	case "n":
		a.fieldPicker.selectAll(false)

	// 적용
	case "enter":
		fields := a.fieldPicker.selectedFields()
		a.fieldPicker.active = false
		a.fieldPrefs.SetFields(a.model, fields)
		a.fieldPrefs.Save()
		a.recordList = NewRecordListScreenWithFields(a.client, a.config, a.model, fields)
		if a.ready {
			a.recordList.SetSize(a.width, a.height-4)
		}
		return a, a.recordList.Init()

	// 취소
	case "esc":
		a.fieldPicker.active = false
	}
	return a, nil
}
