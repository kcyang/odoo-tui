package odoo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthenticate_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]interface{}{
				"uid":            2,
				"username":       "admin",
				"server_version": "saas~19.2",
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	err := client.Authenticate("admin", "admin")
	if err != nil {
		t.Fatalf("인증 실패: %v", err)
	}
	if client.UID != 2 {
		t.Errorf("UID = %d, want 2", client.UID)
	}
	if client.authMode != AuthSession {
		t.Errorf("authMode = %d, want AuthSession", client.authMode)
	}
}

func TestAuthenticate_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"result":  false,
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	err := client.Authenticate("wrong", "wrong")
	if err == nil {
		t.Error("잘못된 자격증명으로 인증이 성공하면 안됨")
	}
}

func TestAuthenticateWithAPIKey_Bearer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Bearer 토큰 확인
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "bearer ") {
			t.Errorf("Authorization 헤더가 없거나 잘못됨: %q", auth)
			w.WriteHeader(401)
			return
		}
		// X-Odoo-Database 확인
		if db := r.Header.Get("X-Odoo-Database"); db != "testdb" {
			t.Errorf("X-Odoo-Database = %q, want %q", db, "testdb")
		}

		// /json/2/ 경로 처리
		if strings.Contains(r.URL.Path, "/json/2/res.users/") {
			json.NewEncoder(w).Encode([]map[string]interface{}{
				{"id": 5, "name": "Admin", "login": "admin"},
			})
			return
		}
		if strings.Contains(r.URL.Path, "/json/2/ir.module.module/") {
			json.NewEncoder(w).Encode([]map[string]interface{}{
				{"id": 1, "latest_version": "saas~19.2"},
			})
			return
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	err := client.AuthenticateWithAPIKey("admin", "test-api-key")
	if err != nil {
		t.Fatalf("Bearer 인증 실패: %v", err)
	}
	if client.UID != 5 {
		t.Errorf("UID = %d, want 5", client.UID)
	}
	if client.authMode != AuthBearer {
		t.Errorf("authMode = %d, want AuthBearer", client.authMode)
	}
	if client.ServerVersion != "saas~19.2" {
		t.Errorf("ServerVersion = %q, want %q", client.ServerVersion, "saas~19.2")
	}
}

func TestAuthenticateWithAPIKey_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"message": "Invalid API key"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	err := client.AuthenticateWithAPIKey("admin", "bad-key")
	if err == nil {
		t.Error("잘못된 API Key로 인증이 성공하면 안됨")
	}
	if client.authMode != AuthNone {
		t.Errorf("실패 후 authMode = %d, want AuthNone", client.authMode)
	}
}

func TestCall_Bearer_SearchRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/json/2/crm.lead/search_read") {
			t.Errorf("잘못된 경로: %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{"id": 1, "name": "Lead 1"},
			{"id": 2, "name": "Lead 2"},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	client.authMode = AuthBearer
	client.apiKey = "test"

	records, total, err := client.SearchRead("crm.lead", nil, []string{"name"}, 10, 0, "")
	if err != nil {
		t.Fatalf("SearchRead 실패: %v", err)
	}
	if len(records) != 2 {
		t.Errorf("records 수 = %d, want 2", len(records))
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
}

func TestCall_Session_SearchRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/web/dataset/call_kw") {
			t.Errorf("세션 모드에서 잘못된 경로: %s", r.URL.Path)
		}
		// 세션 모드 search_read 응답 (Odoo 19 형식)
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]interface{}{
				"records": []interface{}{
					map[string]interface{}{"id": 1, "name": "Lead 1"},
				},
				"length": 1,
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	client.authMode = AuthSession

	records, _, err := client.SearchRead("crm.lead", nil, []string{"name"}, 10, 0, "")
	if err != nil {
		t.Fatalf("SearchRead 실패: %v", err)
	}
	if len(records) != 1 {
		t.Errorf("records 수 = %d, want 1", len(records))
	}
}
