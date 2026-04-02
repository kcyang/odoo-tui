package odoo

import (
	"encoding/json"
	"testing"
)

func TestBuildRPCRequest(t *testing.T) {
	req := buildRPCRequest("search_read", RPCParams{
		Model:  "crm.lead",
		Method: "search_read",
		Args:   []interface{}{[]interface{}{}},
		KWArgs: map[string]interface{}{
			"fields": []string{"name", "stage_id"},
			"limit":  10,
		},
	})

	if req.JSONRPC != "2.0" {
		t.Errorf("JSONRPC = %q, want %q", req.JSONRPC, "2.0")
	}
	if req.Method != "call" {
		t.Errorf("Method = %q, want %q", req.Method, "call")
	}
	if req.Params.Model != "crm.lead" {
		t.Errorf("Params.Model = %q, want %q", req.Params.Model, "crm.lead")
	}

	// JSON 직렬화 테스트
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("JSON marshal 실패: %v", err)
	}
	if len(data) == 0 {
		t.Error("직렬화 결과가 비어있음")
	}
}

func TestParseRPCResponse_Success(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"result":{"records":[{"id":1,"name":"Test Lead"}],"length":1}}`
	var resp RPCResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("파싱 실패: %v", err)
	}
	if resp.Error != nil {
		t.Errorf("에러가 없어야 하는데 있음: %v", resp.Error)
	}
	if resp.Result == nil {
		t.Error("Result가 nil이면 안됨")
	}
}

func TestParseRPCResponse_Error(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"error":{"code":200,"message":"Odoo Server Error","data":{"message":"Access Denied"}}}`
	var resp RPCResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("파싱 실패: %v", err)
	}
	if resp.Error == nil {
		t.Error("에러가 있어야 하는데 없음")
	}
	if resp.Error.Data.Message != "Access Denied" {
		t.Errorf("에러 메시지 = %q, want %q", resp.Error.Data.Message, "Access Denied")
	}
}
