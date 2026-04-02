package cmd

import (
	"fmt"
	"os"

	"odoo-tui/internal/config"

	"github.com/spf13/cobra"
)

var (
	cfgFile     string
	profileName string
	appConfig   *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "odoo-tui",
	Short: "Odoo Terminal UI - 터미널에서 Odoo를 조작하는 TUI 도구",
	Long: `odoo-tui는 Odoo 백엔드를 macOS 터미널에서 직접 조작할 수 있는
TUI(Terminal User Interface) CLI 도구입니다.

브라우저를 떠나지 않고 데이터 조회, 레코드 탐색, CRUD 작업을 수행할 수 있습니다.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// help와 completion 커맨드는 설정 로드 스킵
		if cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}
		return loadConfig()
	},
}

// Execute 함수는 루트 커맨드를 실행합니다
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// 전역 플래그 정의
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "설정 파일 경로 (기본: ~/.config/odoo-tui/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&profileName, "profile", "", "사용할 프로필 이름")
}

// loadConfig는 설정 파일을 로드하고 appConfig에 저장합니다
func loadConfig() error {
	path := cfgFile
	if path == "" {
		path = config.DefaultConfigPath()
	}

	// 설정 파일이 없으면 대화형 wizard 실행
	if !config.Exists(path) {
		fmt.Println("설정 파일이 없습니다. 초기 설정을 시작합니다...")
		cfg, err := config.RunWizard(path)
		if err != nil {
			return err
		}
		appConfig = cfg
		fmt.Printf("설정이 저장되었습니다: %s\n", path)
		return nil
	}

	// YAML에서 설정 로드
	cfg, err := config.LoadFromFile(path)
	if err != nil {
		return err
	}

	// 플래그에서 프로필이 지정된 경우 활성 프로필 변경
	if profileName != "" {
		cfg.ActiveProfile = profileName
	}

	appConfig = cfg
	return nil
}

// GetConfig는 로드된 설정을 반환합니다
func GetConfig() *config.Config {
	return appConfig
}

// MustGetProfile은 활성 프로필을 반환하거나 실패 시 종료합니다
func MustGetProfile() *config.Profile {
	if appConfig == nil {
		fmt.Fprintln(os.Stderr, "설정이 로드되지 않았습니다")
		os.Exit(1)
	}
	profile, err := appConfig.GetActiveProfile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return profile
}
