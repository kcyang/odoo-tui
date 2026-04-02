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
	return c.parseAuthResult(result, login)
}

// AuthenticateWithAPIKey는 API Key를 사용해 Odoo 인증을 수행한다.
func (c *OdooClient) AuthenticateWithAPIKey(login, apiKey string) error {
	// Basic Auth 헤더를 위해 미리 설정한다.
	c.login = login
	c.apiKey = apiKey
	params := map[string]interface{}{
		"db":       c.DB,
		"login":    login,
		"password": apiKey,
	}
	result, err := c.callRPC("/web/session/authenticate", params)
	if err != nil {
		return fmt.Errorf("API Key 인증 요청 실패: %w", err)
	}
	return c.parseAuthResult(result, login)
}

// parseAuthResult는 인증 응답 결과를 파싱하여 클라이언트 상태를 설정한다.
// Odoo는 인증 실패 시 result를 false(bool)로 반환하므로 이를 먼저 처리한다.
func (c *OdooClient) parseAuthResult(result json.RawMessage, login string) error {
	// result가 false(bool)인 경우를 먼저 확인한다.
	var boolResult bool
	if err := json.Unmarshal(result, &boolResult); err == nil {
		if !boolResult {
			return fmt.Errorf("인증 실패: 잘못된 자격증명 (login: %s)", login)
		}
	}

	// 정상 응답은 객체로 파싱한다.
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
