package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"
	"odoo-tui/internal/output"

	"github.com/spf13/cobra"
)

var (
	queryModel  string
	queryFields string
	queryDomain string
	queryLimit  int
	queryOffset int
	queryOrder  string
	queryOutput string
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Odoo 데이터를 조회하여 stdout으로 출력 (파이프/스크립트용)",
	Example: `  odoo-tui query --model crm.lead --fields name,stage_id --limit 10
  odoo-tui query --model crm.lead --domain "[['stage_id.name','=','New']]" --output json
  odoo-tui query --model res.partner --output table`,
	RunE: runQuery,
}

func init() {
	queryCmd.Flags().StringVarP(&queryModel, "model", "m", "", "조회할 Odoo 모델 (필수)")
	queryCmd.Flags().StringVarP(&queryFields, "fields", "f", "", "표시할 필드 (쉼표 구분)")
	queryCmd.Flags().StringVarP(&queryDomain, "domain", "d", "[]", "검색 도메인 (JSON 배열)")
	queryCmd.Flags().IntVarP(&queryLimit, "limit", "l", 20, "결과 수 제한")
	queryCmd.Flags().IntVar(&queryOffset, "offset", 0, "결과 오프셋")
	queryCmd.Flags().StringVar(&queryOrder, "order", "", "정렬 (예: 'name asc')")
	queryCmd.Flags().StringVarP(&queryOutput, "output", "o", "table", "출력 형식: table | json | csv")
	queryCmd.MarkFlagRequired("model")

	rootCmd.AddCommand(queryCmd)
}

func runQuery(cmd *cobra.Command, args []string) error {
	profile := MustGetProfile()

	client := odoo.NewClient(profile.URL, profile.DB)
	defer client.Close()

	if err := authenticateClient(client, profile); err != nil {
		return err
	}

	fields := odoo.FieldsForModel(queryModel)
	if queryFields != "" {
		fields = strings.Split(queryFields, ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
	}

	var domain []interface{}
	if err := json.Unmarshal([]byte(queryDomain), &domain); err != nil {
		return fmt.Errorf("도메인 파싱 실패: %w", err)
	}

	records, total, err := client.SearchRead(queryModel, domain, fields, queryLimit, queryOffset, queryOrder)
	if err != nil {
		return err
	}

	switch queryOutput {
	case "json":
		return output.WriteJSON(os.Stdout, records)
	case "table":
		fmt.Fprintf(os.Stderr, "%s: %d건 (전체 %d건)\n\n", queryModel, len(records), total)
		output.WriteTable(os.Stdout, records, fields)
	case "csv":
		return output.WriteCSV(os.Stdout, records, fields)
	default:
		return fmt.Errorf("알 수 없는 출력 형식: %q", queryOutput)
	}

	return nil
}

func authenticateClient(client *odoo.OdooClient, profile *config.Profile) error {
	switch profile.Auth.Method {
	case "apikey":
		return client.AuthenticateWithAPIKey(profile.Auth.Login, profile.Auth.APIKey)
	case "password":
		return client.Authenticate(profile.Auth.Login, profile.Auth.Password)
	default:
		return fmt.Errorf("알 수 없는 인증 방식: %q", profile.Auth.Method)
	}
}
