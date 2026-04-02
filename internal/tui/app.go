package tui

import (
	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// App은 BubbleTea 루트 모델로, 전체 앱 상태를 관리한다
type App struct {
	config      *config.Config
	profile     *config.Profile
	client      *odoo.OdooClient
	width       int
	height      int
	ready       bool
	err         error
	screen      Screen
	model       string
	loading     bool
	recordList  *RecordListScreen
	modelPicker *ModelPickerScreen // 모델 선택 화면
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
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "q":
			// 리스트 화면 또는 모델 선택 화면에서 q로 종료 허용
			if a.screen == ScreenRecordList || a.screen == ScreenModelPicker {
				return a, tea.Quit
			}
		case "m":
			// 모델 선택 화면으로 전환 (레코드 리스트 화면에서만)
			if a.screen == ScreenRecordList {
				a.screen = ScreenModelPicker
				return a, nil
			}
		case "esc":
			// 모델 선택 화면에서 뒤로가기
			if a.screen == ScreenModelPicker {
				a.screen = ScreenRecordList
				return a, nil
			}
		}

	case ErrorMsg:
		a.err = msg.Err
		a.loading = false
		return a, nil

	case SwitchScreenMsg:
		// 모델이 변경된 경우 새 RecordListScreen 생성
		a.screen = msg.Screen
		if msg.Model != "" && msg.Model != a.model {
			a.model = msg.Model
			a.recordList = NewRecordListScreen(a.client, a.config, msg.Model)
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
	default:
		content = "화면 준비 중..."
	}

	// 에러 배너를 콘텐츠 상단에 표시
	if a.err != nil {
		errBanner := ErrorStyle.Width(a.width).Render("⚠ " + a.err.Error())
		content = lipgloss.JoinVertical(lipgloss.Left, errBanner, content)
	}

	// 화면별 푸터 렌더링
	var footer string
	switch a.screen {
	case ScreenModelPicker:
		footer = RenderFooter(a.width, []FooterItem{{"enter", "선택"}, {"/", "필터"}, {"esc", "뒤로"}, {"q", "종료"}})
	default:
		footer = RenderFooter(a.width, ListFooterItems())
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}
