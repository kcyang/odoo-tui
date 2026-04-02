package output

import (
	"fmt"
	"io"
	"strings"
)

// WriteTable - 레코드를 터미널 테이블 형태로 출력
func WriteTable(w io.Writer, records []map[string]interface{}, fields []string) {
	if len(records) == 0 {
		fmt.Fprintln(w, "레코드 없음")
		return
	}

	if len(fields) == 0 {
		for k := range records[0] {
			fields = append(fields, k)
		}
	}

	// 컬럼 너비 계산
	widths := make([]int, len(fields))
	for i, f := range fields {
		widths[i] = len(f)
	}
	for _, rec := range records {
		for i, f := range fields {
			val := formatValue(rec[f])
			if len(val) > widths[i] {
				widths[i] = len(val)
			}
		}
	}

	// 최대 너비 제한
	for i := range widths {
		if widths[i] > 40 {
			widths[i] = 40
		}
	}

	// 헤더 출력
	printRow(w, fields, widths)
	printSeparator(w, widths)

	// 데이터 행 출력
	for _, rec := range records {
		vals := make([]string, len(fields))
		for i, f := range fields {
			vals[i] = formatValue(rec[f])
		}
		printRow(w, vals, widths)
	}
}

func formatValue(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case bool:
		if val {
			return "✓"
		}
		return "✗"
	case []interface{}:
		if len(val) == 2 {
			return fmt.Sprintf("%v", val[1])
		}
		return fmt.Sprintf("%v", val)
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 40 {
			return s[:37] + "..."
		}
		return s
	}
}

func printRow(w io.Writer, vals []string, widths []int) {
	parts := make([]string, len(vals))
	for i, v := range vals {
		if len(v) > widths[i] {
			v = v[:widths[i]-3] + "..."
		}
		parts[i] = fmt.Sprintf("%-*s", widths[i], v)
	}
	fmt.Fprintf(w, "  %s\n", strings.Join(parts, "  "))
}

func printSeparator(w io.Writer, widths []int) {
	parts := make([]string, len(widths))
	for i, width := range widths {
		parts[i] = strings.Repeat("─", width)
	}
	fmt.Fprintf(w, "  %s\n", strings.Join(parts, "──"))
}
