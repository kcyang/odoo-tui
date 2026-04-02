// cmd/root.go
package cmd

import "github.com/spf13/cobra"

// 루트 커맨드 정의
var rootCmd = &cobra.Command{
	Use:   "odoo-tui",
	Short: "Odoo Terminal UI - 터미널에서 Odoo를 조작하는 TUI 도구",
}

// Execute 함수는 루트 커맨드를 실행합니다
func Execute() error {
	return rootCmd.Execute()
}
