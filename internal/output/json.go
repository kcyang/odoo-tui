package output

import (
	"encoding/json"
	"fmt"
	"io"
)

// WriteJSON - 레코드를 JSON 형태로 출력
func WriteJSON(w io.Writer, records []map[string]interface{}) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON 직렬화 실패: %w", err)
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}
