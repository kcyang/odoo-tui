package odoo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// AuthMode - 인증 모드
type AuthMode int

const (
	AuthNone    AuthMode = iota
	AuthSession          // 세션 쿠키 기반 (password 인증)
	AuthBearer           // Bearer 토큰 (Odoo 18+ API Key)
)

// OdooClient는 Odoo 서버와의 HTTP 통신을 담당한다.
type OdooClient struct {
	BaseURL       string
	DB            string
	UID           int
	SessionID     string
	ServerVersion string
	httpClient    *http.Client
	authMode      AuthMode
	login         string
	apiKey        string
	ctx           context.Context
	cancel        context.CancelFunc
}

// NewClient는 새로운 OdooClient를 생성한다.
func NewClient(baseURL, db string) *OdooClient {
	jar, _ := cookiejar.New(nil)
	ctx, cancel := context.WithCancel(context.Background())

	transport := &http.Transport{
		// 연결 풀 설정
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 5,
		IdleConnTimeout:     90 * time.Second,
		// TCP 연결 타임아웃
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		// TLS 핸드셰이크 타임아웃
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		// 압축 지원
		DisableCompression: false,
	}

	return &OdooClient{
		BaseURL: baseURL,
		DB:      db,
		httpClient: &http.Client{
			Timeout:   30 * time.Second,
			Jar:       jar,
			Transport: transport,
		},
		ctx:    ctx,
		cancel: cancel,
	}
}

// Close는 클라이언트의 모든 리소스를 정리한다.
// TUI 종료 시 반드시 호출해야 한다.
func (c *OdooClient) Close() {
	// 진행 중인 모든 HTTP 요청 취소
	c.cancel()
	// idle 연결 정리
	if t, ok := c.httpClient.Transport.(*http.Transport); ok {
		t.CloseIdleConnections()
	}
}

// doRequest는 HTTP 요청을 실행하고 응답 body를 반환한다.
// context 취소, 타임아웃, 일시적 네트워크 오류 재시도를 처리한다.
func (c *OdooClient) doRequest(req *http.Request) ([]byte, int, error) {
	// context 취소 확인
	req = req.WithContext(c.ctx)

	var lastErr error
	const maxRetries = 2

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// 재시도 전 대기 (exponential backoff)
			select {
			case <-c.ctx.Done():
				return nil, 0, c.ctx.Err()
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			// context 취소면 즉시 반환 (재시도 불필요)
			if c.ctx.Err() != nil {
				return nil, 0, c.ctx.Err()
			}
			// 네트워크/타임아웃 오류는 재시도
			lastErr = fmt.Errorf("HTTP 요청 실패: %w", err)
			// 재시도를 위해 request body 리셋
			if req.GetBody != nil {
				req.Body, _ = req.GetBody()
			}
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("응답 읽기 실패: %w", err)
			continue
		}

		// 서버 과부하(503) 시 재시도
		if resp.StatusCode == 503 && attempt < maxRetries {
			lastErr = fmt.Errorf("서버 일시 과부하 (HTTP 503)")
			continue
		}

		return body, resp.StatusCode, nil
	}

	return nil, 0, lastErr
}

// Call은 Odoo API 메서드를 호출하는 통합 인터페이스다.
func (c *OdooClient) Call(model, method string, params map[string]interface{}) (json.RawMessage, error) {
	if c.authMode == AuthBearer {
		return c.callJSON2(model, method, params)
	}
	return c.callKWCompat(model, method, params)
}

// callJSON2는 Odoo 18+ JSON-2 API를 호출한다.
func (c *OdooClient) callJSON2(model, method string, params map[string]interface{}) (json.RawMessage, error) {
	if params == nil {
		params = map[string]interface{}{}
	}

	data, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("요청 직렬화 실패: %w", err)
	}

	endpoint := fmt.Sprintf("/json/2/%s/%s", model, method)
	req, err := http.NewRequest("POST", c.BaseURL+endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("요청 생성 실패: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Authorization", "bearer "+c.apiKey)
	if c.DB != "" {
		req.Header.Set("X-Odoo-Database", c.DB)
	}
	// 재시도 시 body 리셋을 위해 GetBody 설정
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}

	body, statusCode, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	if statusCode >= 400 {
		// JSON-RPC 에러 형태 시도
		var rpcResp RPCResponse
		if err := json.Unmarshal(body, &rpcResp); err == nil && rpcResp.Error != nil {
			return nil, rpcResp.Error
		}
		// 단순 JSON 에러 메시지 시도
		var errObj map[string]interface{}
		if err := json.Unmarshal(body, &errObj); err == nil {
			if msg, ok := errObj["message"].(string); ok {
				return nil, fmt.Errorf("odoo: %s", msg)
			}
		}
		return nil, fmt.Errorf("API 오류 (HTTP %d): %s", statusCode, string(body))
	}

	return body, nil
}

// callRPC는 레거시 JSON-RPC 호출을 실행한다. (세션 인증 전용)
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
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}

	body, _, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var rpcResp RPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return nil, fmt.Errorf("응답 파싱 실패: %s", string(body))
	}

	if rpcResp.Error != nil {
		return nil, rpcResp.Error
	}

	return rpcResp.Result, nil
}

// callKWCompat은 JSON-2 스타일 params를 레거시 call_kw 형식으로 변환하여 호출한다.
func (c *OdooClient) callKWCompat(model, method string, params map[string]interface{}) (json.RawMessage, error) {
	p := make(map[string]interface{})
	for k, v := range params {
		p[k] = v
	}

	args := []interface{}{}

	switch method {
	case "search_read", "search_count", "search":
		if domain, ok := p["domain"]; ok {
			args = append(args, domain)
			delete(p, "domain")
		} else {
			args = append(args, []interface{}{})
		}
	case "read":
		if ids, ok := p["ids"]; ok {
			args = append(args, ids)
			delete(p, "ids")
		}
	}

	kwargs := p

	rpcParams := map[string]interface{}{
		"model":  model,
		"method": method,
		"args":   args,
		"kwargs": kwargs,
	}
	result, err := c.callRPC("/web/dataset/call_kw/"+model+"/"+method, rpcParams)
	if err != nil {
		return nil, err
	}

	if method == "search_read" {
		var wrapped struct {
			Records json.RawMessage `json:"records"`
			Length  int             `json:"length"`
		}
		if err := json.Unmarshal(result, &wrapped); err == nil && wrapped.Records != nil {
			return wrapped.Records, nil
		}
	}

	return result, nil
}
