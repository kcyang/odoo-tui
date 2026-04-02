package odoo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// OdooClient는 Odoo 서버와의 HTTP 통신을 담당한다.
type OdooClient struct {
	BaseURL       string
	DB            string
	UID           int
	SessionID     string
	ServerVersion string
	httpClient    *http.Client
	login         string
	apiKey        string
}

// NewClient는 새로운 OdooClient를 생성한다.
func NewClient(baseURL, db string) *OdooClient {
	jar, _ := cookiejar.New(nil)
	return &OdooClient{
		BaseURL: baseURL,
		DB:      db,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Jar:     jar,
		},
	}
}

// callRPC는 JSON-RPC 호출을 실행한다.
func (c *OdooClient) callRPC(endpoint string, params interface{}) (json.RawMessage, error) {
	reqBody := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "call",
		"id":      nextID(),
		"params":  params,
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("요청 직렬화 실패: %w", err)
	}

	req, err := http.NewRequest("POST", c.BaseURL+endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("요청 생성 실패: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// API Key가 설정된 경우 Basic Auth 헤더를 추가한다.
	if c.apiKey != "" {
		req.SetBasicAuth(c.login, c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP 요청 실패: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("응답 읽기 실패: %w", err)
	}

	var rpcResp RPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return nil, fmt.Errorf("응답 파싱 실패: %w", err)
	}

	if rpcResp.Error != nil {
		return nil, rpcResp.Error
	}

	return rpcResp.Result, nil
}

// CallKW는 /web/dataset/call_kw 엔드포인트를 호출한다.
func (c *OdooClient) CallKW(model, method string, args []interface{}, kwargs map[string]interface{}) (json.RawMessage, error) {
	if kwargs == nil {
		kwargs = map[string]interface{}{}
	}
	params := map[string]interface{}{
		"model":  model,
		"method": method,
		"args":   args,
		"kwargs": kwargs,
	}
	return c.callRPC("/web/dataset/call_kw/"+model+"/"+method, params)
}
