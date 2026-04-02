package odoo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthenticate_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "test-session-123"})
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

func TestAuthenticateWithAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "test-api-key" {
			t.Errorf("Basic Auth = (%q, %q, %v), want (admin, test-api-key, true)", user, pass, ok)
		}
		http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "apikey-session"})
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]interface{}{
				"uid":            2,
				"server_version": "saas~19.2",
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "testdb")
	err := client.AuthenticateWithAPIKey("admin", "test-api-key")
	if err != nil {
		t.Fatalf("API Key 인증 실패: %v", err)
	}
	if client.UID != 2 {
		t.Errorf("UID = %d, want 2", client.UID)
	}
}
