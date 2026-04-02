package tui

import (
	"fmt"
	"strings"
	"time"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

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
	recordEdit    *RecordEditScreen   // 레코드 편집/생성 화면
	profileSwitch profileSwitch       // 프로필 전환 오버레이 상태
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
	app.recordList = NewRecordListScreen(client, cfg, initialModel)
	app.modelPicker = NewModelPickerScreen() // 모델 선택 화면 초기화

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
		if a.recordEdit != nil {
			a.recordEdit.SetSize(a.width, contentHeight)
		}
		return a, nil

	case tea.KeyMsg:
		// 프로필 전환 오버레이가 활성화된 경우 모든 키 입력을 가로챈다
		if a.profileSwitch.active {
			return a.handleProfileSwitch(msg)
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
		case "c":
			// 새 레코드 생성 화면으로 전환 (레코드 리스트 화면에서만)
			if a.screen == ScreenRecordList {
				a.screen = ScreenRecordEdit
				a.recordEdit = NewRecordEditScreen(a.client, a.config, a.model, 0, nil)
				if a.ready {
					a.recordEdit.SetSize(a.width, a.height-4)
				}
				return a, a.recordEdit.Init()
			}
		case "e":
			// 레코드 편집 화면으로 전환 (레코드 상세 화면에서만)
			if a.screen == ScreenRecordDetail && a.recordDetail != nil && a.recordDetail.record != nil {
				a.screen = ScreenRecordEdit
				a.recordEdit = NewRecordEditScreen(a.client, a.config, a.model, a.recordDetail.recordID, a.recordDetail.record)
				if a.ready {
					a.recordEdit.SetSize(a.width, a.height-4)
				}
				return a, a.recordEdit.Init()
			}
		case "esc":
			// 모델 선택 화면 또는 레코드 상세 화면에서 뒤로가기
			if a.screen == ScreenModelPicker || a.screen == ScreenRecordDetail {
				a.screen = ScreenRecordList
				return a, nil
			}
			// 편집 화면에서도 뒤로가기
			if a.screen == ScreenRecordEdit {
				a.screen = ScreenRecordList
				return a, nil
			}
		}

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

	case RecordSavedMsg:
		// 저장 완료 후 레코드 리스트로 돌아가며 리프레시
		a.screen = ScreenRecordList
		a.recordList = NewRecordListScreen(a.client, a.config, a.model)
		if a.ready {
			a.recordList.SetSize(a.width, a.height-4)
		}
		return a, a.recordList.Init()

	case profileSwitchedMsg:
		// 프로필 전환 완료 후 클라이언트와 프로필 교체, 화면 갱신
		a.profile = msg.profile
		a.client = msg.client
		a.config.ActiveProfile = msg.profile.Name
		a.recordList = NewRecordListScreen(a.client, a.config, a.model)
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
				a.recordList = NewRecordListScreen(a.client, a.config, msg.Model)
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
	case ScreenRecordEdit:
		if a.recordEdit != nil {
			cmd = a.recordEdit.Update(msg)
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
	case ScreenRecordEdit:
		if a.recordEdit != nil {
			content = a.recordEdit.View()
		}
	default:
		content = "화면 준비 중..."
	}

	// 에러 배너를 콘텐츠 상단에 표시
	if a.err != nil {
		errBanner := ErrorStyle.Width(a.width).Render("⚠ " + a.err.Error())
		content = lipgloss.JoinVertical(lipgloss.Left, errBanner, content)
	}

	// 프로필 전환 오버레이가 활성화된 경우 콘텐츠를 오버레이로 교체
	if a.profileSwitch.active {
		content = a.renderProfileOverlay()
	}

	// 화면별 푸터 렌더링
	var footer string
	switch a.screen {
	case ScreenModelPicker:
		footer = RenderFooter(a.width, []FooterItem{{"enter", "선택"}, {"/", "필터"}, {"esc", "뒤로"}, {"q", "종료"}})
	case ScreenRecordDetail:
		footer = RenderFooter(a.width, DetailFooterItems())
	case ScreenRecordEdit:
		footer = RenderFooter(a.width, []FooterItem{{"tab", "다음"}, {"ctrl+s", "저장"}, {"esc", "취소"}})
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

	titleStyle := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Padding(1, 2)

	b.WriteString(titleStyle.Render("프로필 전환 (Ctrl+P)") + "\n\n")

	normalStyle := lipgloss.NewStyle().Padding(0, 4)
	selectedStyle := lipgloss.NewStyle().
		Foreground(ColorFg).
		Background(lipgloss.Color("57")).
		Bold(true).
		Padding(0, 4)

	for i, name := range a.profileSwitch.items {
		marker := "  "
		if name == a.config.ActiveProfile {
			marker = "● "
		}

		style := normalStyle
		if i == a.profileSwitch.cursor {
			style = selectedStyle
		}

		b.WriteString(style.Render(marker+name) + "\n")
	}

	b.WriteString("\n" + FooterDescStyle.Render("  ↑↓: 이동  Enter: 선택  Esc: 취소"))

	return b.String()
}
