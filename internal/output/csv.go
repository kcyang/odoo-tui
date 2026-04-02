package output

import (
	"encoding/csv"
	"fmt"
	"io"
)

// WriteCSV - 레코드를 CSV 형태로 출력
func WriteCSV(w io.Writer, records []map[string]interface{}, fields []string) error {
	if len(records) == 0 {
		return nil
	}

	if len(fields) == 0 {
		for k := range records[0] {
			fields = append(fields, k)
		}
	}

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// 헤더
	if err := writer.Write(fields); err != nil {
		return fmt.Errorf("CSV 헤더 쓰기 실패: %w", err)
	}

	// 데이터
	for _, rec := range records {
		row := make([]string, len(fields))
		for i, f := range fields {
			row[i] = formatCSVValue(rec[f])
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("CSV 행 쓰기 실패: %w", err)
		}
	}

	return nil
}

func formatCSVValue(v interface{}) string {
	if v == nil || v == false {
		return ""
	}
	switch val := v.(type) {
	case []interface{}:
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
