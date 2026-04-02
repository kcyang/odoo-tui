package odoo

import (
	"encoding/json"
	"fmt"
)

// SearchRead - 레코드 검색 + 데이터 읽기
// JSON-2 스타일 파라미터를 사용하며, Call()이 인증 모드에 따라 자동 라우팅한다.
func (c *OdooClient) SearchRead(model string, domain []interface{}, fields []string, limit, offset int, order string) ([]map[string]interface{}, int, error) {
	if domain == nil {
		domain = []interface{}{}
	}

	params := map[string]interface{}{
		"domain": domain,
		"fields": fields,
		"limit":  limit,
		"offset": offset,
	}
	if order != "" {
		params["order"] = order
	}

	result, err := c.Call(model, "search_read", params)
	if err != nil {
		return nil, 0, fmt.Errorf("search_read 실패: %w", err)
	}

	var records []map[string]interface{}
	if err := json.Unmarshal(result, &records); err != nil {
		return nil, 0, fmt.Errorf("search_read 응답 파싱 실패: %w", err)
	}

	// 전체 건수 계산: 결과가 limit 이상이면 별도 count 조회
	total := len(records)
	if total >= limit && limit > 0 {
		count, err := c.SearchCount(model, domain)
		if err == nil {
			total = count
		}
	}

	return records, total, nil
}

// FieldsGet - 모델 필드 메타데이터 조회
func (c *OdooClient) FieldsGet(model string) (map[string]FieldDef, error) {
	result, err := c.Call(model, "fields_get", map[string]interface{}{
		"attributes": []string{"string", "type", "required", "readonly", "selection", "relation", "help"},
	})
	if err != nil {
		return nil, fmt.Errorf("fields_get 실패: %w", err)
	}

	var fields map[string]FieldDef
	if err := json.Unmarshal(result, &fields); err != nil {
		return nil, fmt.Errorf("fields_get 응답 파싱 실패: %w", err)
	}
	return fields, nil
}

// SearchCount - 조건에 맞는 레코드 수 조회
func (c *OdooClient) SearchCount(model string, domain []interface{}) (int, error) {
	if domain == nil {
		domain = []interface{}{}
	}

	result, err := c.Call(model, "search_count", map[string]interface{}{
		"domain": domain,
	})
	if err != nil {
		return 0, fmt.Errorf("search_count 실패: %w", err)
	}

	var count int
	if err := json.Unmarshal(result, &count); err != nil {
		return 0, fmt.Errorf("search_count 응답 파싱 실패: %w", err)
	}
	return count, nil
}

// Read - ID로 레코드 읽기
func (c *OdooClient) Read(model string, ids []int, fields []string) ([]map[string]interface{}, error) {
	params := map[string]interface{}{
		"ids": ids,
	}
	if len(fields) > 0 {
		params["fields"] = fields
	}

	result, err := c.Call(model, "read", params)
	if err != nil {
		return nil, fmt.Errorf("read 실패: %w", err)
	}

	var records []map[string]interface{}
	if err := json.Unmarshal(result, &records); err != nil {
		return nil, fmt.Errorf("read 응답 파싱 실패: %w", err)
	}
	return records, nil
}

// NameSearch - 이름으로 레코드 검색 (자동완성용)
func (c *OdooClient) NameSearch(model string, name string, limit int) ([][2]interface{}, error) {
	result, err := c.Call(model, "name_search", map[string]interface{}{
		"name":  name,
		"limit": limit,
	})
	if err != nil {
		return nil, fmt.Errorf("name_search 실패: %w", err)
	}

	var raw [][]interface{}
	if err := json.Unmarshal(result, &raw); err != nil {
		return nil, fmt.Errorf("name_search 응답 파싱 실패: %w", err)
	}
	results := make([][2]interface{}, len(raw))
	for i, item := range raw {
		if len(item) >= 2 {
			results[i] = [2]interface{}{item[0], item[1]}
		}
	}
	return results, nil
}

// TODO: 편집/생성 기능 추가 시 아래 메서드들을 활성화
//
// // Write - 레코드 수정
// func (c *OdooClient) Write(model string, ids []int, values map[string]interface{}) error {
// 	_, err := c.Call(model, "write", map[string]interface{}{
// 		"ids":  ids,
// 		"vals": values,
// 	})
// 	if err != nil {
// 		return fmt.Errorf("write 실패: %w", err)
// 	}
// 	return nil
// }
//
// // Create - 레코드 생성
// func (c *OdooClient) Create(model string, values map[string]interface{}) (int, error) {
// 	result, err := c.Call(model, "create", map[string]interface{}{
// 		"vals_list": []interface{}{values},
// 	})
// 	if err != nil {
// 		return 0, fmt.Errorf("create 실패: %w", err)
// 	}
// 	var id int
// 	if err := json.Unmarshal(result, &id); err != nil {
// 		var ids []int
// 		if err2 := json.Unmarshal(result, &ids); err2 != nil {
// 			return 0, fmt.Errorf("create 응답 파싱 실패: %w", err)
// 		}
// 		if len(ids) > 0 {
// 			return ids[0], nil
// 		}
// 		return 0, fmt.Errorf("create 응답에 ID가 없음")
// 	}
// 	return id, nil
// }
//
// // Unlink - 레코드 삭제
// func (c *OdooClient) Unlink(model string, ids []int) error {
// 	_, err := c.Call(model, "unlink", map[string]interface{}{
// 		"ids": ids,
// 	})
// 	if err != nil {
// 		return fmt.Errorf("unlink 실패: %w", err)
// 	}
// 	return nil
// }
