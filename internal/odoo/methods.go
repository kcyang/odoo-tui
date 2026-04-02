package odoo

import (
	"encoding/json"
	"fmt"
)

// SearchRead - search_read 호출
func (c *OdooClient) SearchRead(model string, domain []interface{}, fields []string, limit, offset int, order string) ([]map[string]interface{}, int, error) {
	kwargs := map[string]interface{}{
		"fields": fields,
		"limit":  limit,
		"offset": offset,
	}
	if order != "" {
		kwargs["order"] = order
	}
	if domain == nil {
		domain = []interface{}{}
	}

	result, err := c.CallKW(model, "search_read", []interface{}{domain}, kwargs)
	if err != nil {
		return nil, 0, fmt.Errorf("search_read 실패: %w", err)
	}

	// Odoo 19: {records: [...], length: N}
	var searchResult struct {
		Records []map[string]interface{} `json:"records"`
		Length  int                      `json:"length"`
	}
	if err := json.Unmarshal(result, &searchResult); err != nil {
		// Odoo 16/17: 배열로 직접 응답
		var records []map[string]interface{}
		if err2 := json.Unmarshal(result, &records); err2 != nil {
			return nil, 0, fmt.Errorf("search_read 응답 파싱 실패: %w", err)
		}
		return records, len(records), nil
	}

	return searchResult.Records, searchResult.Length, nil
}

// FieldsGet - fields_get 호출
func (c *OdooClient) FieldsGet(model string) (map[string]FieldDef, error) {
	kwargs := map[string]interface{}{
		"attributes": []string{"string", "type", "required", "readonly", "selection", "relation", "help"},
	}
	result, err := c.CallKW(model, "fields_get", []interface{}{}, kwargs)
	if err != nil {
		return nil, fmt.Errorf("fields_get 실패: %w", err)
	}
	var fields map[string]FieldDef
	if err := json.Unmarshal(result, &fields); err != nil {
		return nil, fmt.Errorf("fields_get 응답 파싱 실패: %w", err)
	}
	return fields, nil
}

// SearchCount - search_count 호출
func (c *OdooClient) SearchCount(model string, domain []interface{}) (int, error) {
	if domain == nil {
		domain = []interface{}{}
	}
	result, err := c.CallKW(model, "search_count", []interface{}{domain}, nil)
	if err != nil {
		return 0, fmt.Errorf("search_count 실패: %w", err)
	}
	var count int
	if err := json.Unmarshal(result, &count); err != nil {
		return 0, fmt.Errorf("search_count 응답 파싱 실패: %w", err)
	}
	return count, nil
}

// Read - read 호출
func (c *OdooClient) Read(model string, ids []int, fields []string) ([]map[string]interface{}, error) {
	kwargs := map[string]interface{}{}
	if len(fields) > 0 {
		kwargs["fields"] = fields
	}
	result, err := c.CallKW(model, "read", []interface{}{ids}, kwargs)
	if err != nil {
		return nil, fmt.Errorf("read 실패: %w", err)
	}
	var records []map[string]interface{}
	if err := json.Unmarshal(result, &records); err != nil {
		return nil, fmt.Errorf("read 응답 파싱 실패: %w", err)
	}
	return records, nil
}

// NameSearch - name_search 호출
func (c *OdooClient) NameSearch(model string, name string, limit int) ([][2]interface{}, error) {
	kwargs := map[string]interface{}{"name": name, "limit": limit}
	result, err := c.CallKW(model, "name_search", []interface{}{}, kwargs)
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

// Write - write 호출
func (c *OdooClient) Write(model string, ids []int, values map[string]interface{}) error {
	_, err := c.CallKW(model, "write", []interface{}{ids, values}, nil)
	if err != nil {
		return fmt.Errorf("write 실패: %w", err)
	}
	return nil
}

// Create - create 호출
func (c *OdooClient) Create(model string, values map[string]interface{}) (int, error) {
	result, err := c.CallKW(model, "create", []interface{}{values}, nil)
	if err != nil {
		return 0, fmt.Errorf("create 실패: %w", err)
	}
	var id int
	if err := json.Unmarshal(result, &id); err != nil {
		return 0, fmt.Errorf("create 응답 파싱 실패: %w", err)
	}
	return id, nil
}

// Unlink - unlink 호출
func (c *OdooClient) Unlink(model string, ids []int) error {
	_, err := c.CallKW(model, "unlink", []interface{}{ids}, nil)
	if err != nil {
		return fmt.Errorf("unlink 실패: %w", err)
	}
	return nil
}
