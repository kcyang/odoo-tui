package tui

import (
	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// App은 BubbleTea 루트 모델로, 전체 앱 상태를 관리한다
type App struct {
	config     *config.Config
	profile    *config.Profile
	client     *odoo.OdooClient
	width      int
	height     int
	ready      bool
	err        error
	screen     Screen
	model      string
	loading    bool
	recordList *RecordListScreen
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
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "q":
			// 리스트 화면에서만 q로 종료 허용
			if a.screen == ScreenRecordList {
				return a, tea.Quit
			}
		}

	case ErrorMsg:
		a.err = msg.Err
		a.loading = false
		return a, nil

	case SwitchScreenMsg:
		a.screen = msg.Screen
		a.model = msg.Model
		return a, nil
	}

	// 현재 화면의 Update로 메시지 전달
	var cmd tea.Cmd
	switch a.screen {
	case ScreenRecordList:
		if a.recordList != nil {
			cmd = a.recordList.Update(msg)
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
	default:
		content = "화면 준비 중..."
	}

	// 에러 배너를 콘텐츠 상단에 표시
	if a.err != nil {
		errBanner := ErrorStyle.Width(a.width).Render("⚠ " + a.err.Error())
		content = lipgloss.JoinVertical(lipgloss.Left, errBanner, content)
	}

	// 푸터 렌더링
	footer := RenderFooter(a.width, ListFooterItems())

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}
