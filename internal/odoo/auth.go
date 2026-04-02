package odoo

import (
	"encoding/json"
	"fmt"
)

// authResult는 Odoo 인증 응답의 결과 필드를 나타낸다.
type authResult struct {
	UID           interface{} `json:"uid"`
	Username      string      `json:"username"`
	ServerVersion string      `json:"server_version"`
}

// Authenticate는 로그인/패스워드로 Odoo 세션 인증을 수행한다.
func (c *OdooClient) Authenticate(login, password string) error {
	params := map[string]interface{}{
		"db":       c.DB,
		"login":    login,
		"password": password,
	}
	result, err := c.callRPC("/web/session/authenticate", params)
	if err != nil {
		return fmt.Errorf("인증 요청 실패: %w", err)
	}
	if err := c.parseAuthResult(result, login); err != nil {
		return err
	}
	c.authMode = AuthSession
	return nil
}

// AuthenticateWithAPIKey는 API Key(Bearer 토큰)로 인증한다. (Odoo 18+)
func (c *OdooClient) AuthenticateWithAPIKey(login, apiKey string) error {
	c.login = login
	c.apiKey = apiKey
	c.authMode = AuthBearer

	// Bearer 토큰 검증: 현재 사용자 정보 조회
	result, err := c.callJSON2("res.users", "search_read", map[string]interface{}{
		"domain": []interface{}{},
		"fields": []string{"name", "login"},
		"limit":  1,
	})
	if err != nil {
		c.authMode = AuthNone
		c.apiKey = ""
		return fmt.Errorf("API Key 인증 실패: %w", err)
	}

	var users []map[string]interface{}
	if err := json.Unmarshal(result, &users); err != nil {
		c.authMode = AuthNone
		c.apiKey = ""
		return fmt.Errorf("인증 응답 파싱 실패: %w", err)
	}

	if len(users) > 0 {
		if uid, ok := users[0]["id"].(float64); ok {
			c.UID = int(uid)
		}
	}

	// 서버 버전 조회
	c.fetchServerVersion()

	return nil
}

// fetchServerVersion은 서버 버전 정보를 가져온다.
func (c *OdooClient) fetchServerVersion() {
	result, err := c.callJSON2("ir.module.module", "search_read", map[string]interface{}{
		"domain": []interface{}{[]interface{}{"name", "=", "base"}},
		"fields": []string{"latest_version"},
		"limit":  1,
	})
	if err != nil {
		c.ServerVersion = "18.0+"
		return
	}

	var modules []map[string]interface{}
	if err := json.Unmarshal(result, &modules); err == nil && len(modules) > 0 {
		if v, ok := modules[0]["latest_version"].(string); ok {
			c.ServerVersion = v
		}
	}
	if c.ServerVersion == "" {
		c.ServerVersion = "18.0+"
	}
}

// parseAuthResult는 세션 인증 응답을 파싱한다.
func (c *OdooClient) parseAuthResult(result json.RawMessage, login string) error {
	// result가 false(bool)이면 인증 실패
	var boolResult bool
	if err := json.Unmarshal(result, &boolResult); err == nil && !boolResult {
		return fmt.Errorf("인증 실패: 잘못된 자격증명 (login: %s)", login)
	}

	var auth authResult
	if err := json.Unmarshal(result, &auth); err != nil {
		return fmt.Errorf("인증 응답 파싱 실패: %w", err)
	}

	switch v := auth.UID.(type) {
	case float64:
		c.UID = int(v)
	case bool:
		if !v {
			return fmt.Errorf("인증 실패: 잘못된 자격증명 (login: %s)", login)
		}
	default:
		return fmt.Errorf("인증 실패: 예상치 못한 uid 타입 %T", auth.UID)
	}

	c.ServerVersion = auth.ServerVersion
	c.login = login
	return nil
}
