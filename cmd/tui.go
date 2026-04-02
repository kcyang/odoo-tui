package cmd

import (
	"fmt"

	"odoo-tui/internal/odoo"
	"odoo-tui/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var urlFlag string

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "대화형 TUI 모드 실행",
	RunE:  runTUI,
}

func init() {
	tuiCmd.Flags().StringVar(&urlFlag, "url", "", "Odoo URL (자동으로 모델 판별)")
	rootCmd.AddCommand(tuiCmd)

	// TUI를 기본 실행 모드로 설정
	rootCmd.RunE = runTUI
}

// runTUI는 TUI 앱을 초기화하고 실행한다
func runTUI(cmd *cobra.Command, args []string) error {
	profile := MustGetProfile()

	// Odoo 클라이언트 생성 및 인증
	client := odoo.NewClient(profile.URL, profile.DB)
	if err := authenticateClient(client, profile); err != nil {
		return fmt.Errorf("인증 실패: %w", err)
	}

	// URL에서 초기 모델 판별
	var initialModel string
	if urlFlag != "" {
		model, err := odoo.ModelFromURL(urlFlag)
		if err != nil {
			return fmt.Errorf("URL에서 모델 판별 실패: %w", err)
		}
		initialModel = model
	}

	// 종료 시 HTTP 연결 정리 보장
	defer client.Close()

	// BubbleTea 앱 시작
	app := tui.NewApp(appConfig, profile, client, initialModel)
	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
