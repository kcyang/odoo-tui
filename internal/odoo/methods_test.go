package odoo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func mockOdooServer(handler func(model, method string) interface{}) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody struct {
			Params struct {
				Model  string `json:"model"`
				Method string `json:"method"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&reqBody)
		result := handler(reqBody.Params.Model, reqBody.Params.Method)
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"result":  result,
		}
		json.NewEncoder(w).Encode(resp)
	}))
}

func TestSearchRead(t *testing.T) {
	server := mockOdooServer(func(model, method string) interface{} {
		return map[string]interface{}{
			"records": []interface{}{
				map[string]interface{}{"id": 1, "name": "Lead 1"},
				map[string]interface{}{"id": 2, "name": "Lead 2"},
			},
			"length": 2,
		}
	})
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	client.UID = 1

	records, total, err := client.SearchRead("crm.lead", []interface{}{}, []string{"name"}, 10, 0, "")
	if err != nil {
		t.Fatalf("SearchRead 실패: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(records) != 2 {
		t.Errorf("records 수 = %d, want 2", len(records))
	}
	if records[0]["name"] != "Lead 1" {
		t.Errorf("records[0][name] = %v, want 'Lead 1'", records[0]["name"])
	}
}

func TestFieldsGet(t *testing.T) {
	server := mockOdooServer(func(model, method string) interface{} {
		return map[string]interface{}{
			"name": map[string]interface{}{
				"string": "Name", "type": "char", "required": true, "readonly": false,
			},
			"stage_id": map[string]interface{}{
				"string": "Stage", "type": "many2one", "relation": "crm.stage", "required": false, "readonly": false,
			},
		}
	})
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	client.UID = 1

	fields, err := client.FieldsGet("crm.lead")
	if err != nil {
		t.Fatalf("FieldsGet 실패: %v", err)
	}
	if len(fields) != 2 {
		t.Errorf("필드 수 = %d, want 2", len(fields))
	}
	if fields["name"].Type != "char" {
		t.Errorf("name.Type = %q, want %q", fields["name"].Type, "char")
	}
	if fields["stage_id"].Relation != "crm.stage" {
		t.Errorf("stage_id.Relation = %q, want %q", fields["stage_id"].Relation, "crm.stage")
	}
}

func TestSearchCount(t *testing.T) {
	server := mockOdooServer(func(model, method string) interface{} {
		return 42
	})
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	client.UID = 1

	count, err := client.SearchCount("crm.lead", []interface{}{})
	if err != nil {
		t.Fatalf("SearchCount 실패: %v", err)
	}
	if count != 42 {
		t.Errorf("count = %d, want 42", count)
	}
}
