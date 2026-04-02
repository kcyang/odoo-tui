# Odoo TUI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** macOS 터미널에서 Odoo 백엔드를 직접 조작하는 TUI CLI 도구를 Go + Charmbracelet 스택으로 구현한다.

**Architecture:** Cobra CLI 프레임워크 위에 BubbleTea TUI를 올리고, Odoo JSON-RPC 클라이언트를 통해 데이터를 주고받는다. 설정은 Viper로 YAML 파일을 관리하며, 원샷 모드와 대화형 TUI 모드를 모두 지원한다.

**Tech Stack:** Go 1.22+, BubbleTea (v1), Bubbles, Lipgloss, Huh, Cobra, Viper

---

## File Structure

```
odoo-tui/
├── main.go                          # 엔트리포인트 - cmd.Execute() 호출
├── go.mod
├── cmd/
│   ├── root.go                      # Cobra root command, Viper 설정 초기화
│   ├── tui.go                       # 대화형 TUI 모드 실행 커맨드
│   └── query.go                     # 원샷 출력 모드 (--model, --fields, --output)
├── internal/
│   ├── odoo/
│   │   ├── rpc.go                   # JSON-RPC 요청/응답 구조체, callRPC 헬퍼
│   │   ├── client.go                # OdooClient 구조체, HTTP 통신
│   │   ├── auth.go                  # Authenticate, AuthenticateWithAPIKey
│   │   ├── methods.go               # SearchRead, FieldsGet, SearchCount, Read, Search 등
│   │   ├── models.go                # FieldDef, Record 타입 정의, defaultFields
│   │   └── urlmap.go                # URL path → model 매핑
│   ├── config/
│   │   ├── config.go                # Viper 기반 설정 로드/저장
│   │   └── profile.go               # Profile, AuthConfig 구조체
│   ├── tui/
│   │   ├── app.go                   # BubbleTea 루트 Model (화면 전환 관리)
│   │   ├── styles.go                # Lipgloss 스타일 정의
│   │   ├── keys.go                  # 전역 키맵 정의
│   │   ├── header.go                # 헤더 컴포넌트
│   │   ├── footer.go                # 푸터 컴포넌트
│   │   ├── messages.go              # 커스텀 tea.Msg 타입들
│   │   └── screens/
│   │       ├── model_picker.go      # Screen 1: 모델 선택
│   │       ├── record_list.go       # Screen 2: 레코드 리스트
│   │       ├── record_detail.go     # Screen 3: 레코드 상세
│   │       ├── filter.go            # Screen 4: 필터 입력
│   │       └── record_edit.go       # Screen 5: 레코드 편집/생성
│   └── output/
│       ├── table.go                 # 터미널 테이블 출력
│       ├── json.go                  # JSON 출력
│       └── csv.go                   # CSV 출력
├── internal/odoo/rpc_test.go        # RPC 단위 테스트
├── internal/odoo/urlmap_test.go     # URL 매핑 테스트
├── internal/odoo/methods_test.go    # 메서드 테스트 (mock HTTP)
├── internal/config/config_test.go   # 설정 로드 테스트
└── internal/output/table_test.go    # 출력 포맷 테스트
```

---

## Phase 1: 기반 구조 (MVP)

### Task 1: 프로젝트 초기화

**Files:**
- Create: `go.mod`
- Create: `main.go`
- Create: 디렉토리 구조 전체

- [ ] **Step 1: Go 모듈 및 디렉토리 생성**

```bash
cd /Users/kcyang/Documents/projects/cli-prjs/odoo-tui
go mod init odoo-tui
mkdir -p cmd internal/odoo internal/config internal/tui/screens internal/output
```

- [ ] **Step 2: main.go 작성**

```go
// main.go
package main

import (
	"fmt"
	"os"

	"odoo-tui/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

- [ ] **Step 3: 빈 root command 작성**

```go
// cmd/root.go
package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "odoo-tui",
	Short: "Odoo Terminal UI - 터미널에서 Odoo를 조작하는 TUI 도구",
}

func Execute() error {
	return rootCmd.Execute()
}
```

- [ ] **Step 4: 의존성 설치 및 빌드 확인**

```bash
go get github.com/spf13/cobra
go mod tidy
go build -o odoo-tui .
./odoo-tui --help
```

Expected: `odoo-tui` 바이너리가 생성되고 `--help` 출력이 표시됨

- [ ] **Step 5: 커밋**

```bash
git init
echo -e "odoo-tui\n*.exe\n.DS_Store" > .gitignore
git add .
git commit -m "feat: 프로젝트 초기화 - Go 모듈, cobra root command"
```

---

### Task 2: Odoo JSON-RPC 타입 정의 및 요청 빌더

**Files:**
- Create: `internal/odoo/rpc.go`
- Create: `internal/odoo/models.go`
- Test: `internal/odoo/rpc_test.go`

- [ ] **Step 1: 테스트 작성 - RPC 요청 직렬화**

```go
// internal/odoo/rpc_test.go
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

	// JSON 직렬화 확인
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
```

- [ ] **Step 2: 테스트 실행 - 실패 확인**

```bash
cd /Users/kcyang/Documents/projects/cli-prjs/odoo-tui
go test ./internal/odoo/ -v -run TestBuild
```

Expected: 컴파일 에러 (타입 미정의)

- [ ] **Step 3: RPC 타입 및 빌더 구현**

```go
// internal/odoo/rpc.go
package odoo

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
)

// JSON-RPC 요청 ID 자동 증가
var rpcID int64

func nextID() int {
	return int(atomic.AddInt64(&rpcID, 1))
}

// RPCRequest - Odoo JSON-RPC 요청 구조체
type RPCRequest struct {
	JSONRPC string    `json:"jsonrpc"`
	Method  string    `json:"method"`
	ID      int       `json:"id"`
	Params  RPCParams `json:"params"`
}

// RPCParams - JSON-RPC params
type RPCParams struct {
	Model  string                 `json:"model"`
	Method string                 `json:"method"`
	Args   []interface{}          `json:"args"`
	KWArgs map[string]interface{} `json:"kwargs"`
}

// RPCResponse - Odoo JSON-RPC 응답 구조체
type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError - Odoo 서버 에러
type RPCError struct {
	Code    int          `json:"code"`
	Message string       `json:"message"`
	Data    RPCErrorData `json:"data"`
}

// RPCErrorData - 에러 상세 데이터
type RPCErrorData struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Debug   string `json:"debug"`
}

func (e *RPCError) Error() string {
	if e.Data.Message != "" {
		return fmt.Sprintf("odoo: %s", e.Data.Message)
	}
	return fmt.Sprintf("odoo: %s (code %d)", e.Message, e.Code)
}

// buildRPCRequest - RPC 요청 빌드
func buildRPCRequest(method string, params RPCParams) RPCRequest {
	return RPCRequest{
		JSONRPC: "2.0",
		Method:  "call",
		ID:      nextID(),
		Params:  params,
	}
}
```

- [ ] **Step 4: 모델 타입 정의**

```go
// internal/odoo/models.go
package odoo

// FieldDef - Odoo 필드 메타데이터
type FieldDef struct {
	String    string          `json:"string"`
	Type      string          `json:"type"`
	Required  bool            `json:"required"`
	Readonly  bool            `json:"readonly"`
	Selection [][]interface{} `json:"selection,omitempty"`
	Relation  string          `json:"relation,omitempty"`
	Help      string          `json:"help,omitempty"`
}

// DefaultFields - 모델별 기본 표시 필드
var DefaultFields = map[string][]string{
	"crm.lead":         {"name", "partner_id", "stage_id", "user_id", "expected_revenue", "probability", "date_deadline"},
	"res.partner":      {"name", "email", "phone", "city", "country_id", "is_company"},
	"sale.order":       {"name", "partner_id", "state", "amount_total", "date_order", "user_id"},
	"purchase.order":   {"name", "partner_id", "state", "amount_total", "date_order", "user_id"},
	"account.move":     {"name", "partner_id", "state", "amount_total", "invoice_date", "journal_id"},
	"stock.picking":    {"name", "partner_id", "state", "scheduled_date", "picking_type_id"},
	"project.task":     {"name", "project_id", "user_ids", "stage_id", "date_deadline", "priority"},
	"hr.employee":      {"name", "job_id", "department_id", "work_email", "work_phone"},
	"product.template": {"name", "list_price", "standard_price", "categ_id", "active"},
}

// FieldsForModel - 모델의 기본 필드 반환 (없으면 fallback)
func FieldsForModel(model string) []string {
	if fields, ok := DefaultFields[model]; ok {
		return fields
	}
	return []string{"id", "display_name"}
}
```

- [ ] **Step 5: 테스트 통과 확인**

```bash
go test ./internal/odoo/ -v
```

Expected: 모든 테스트 PASS

- [ ] **Step 6: 커밋**

```bash
git add internal/odoo/rpc.go internal/odoo/models.go internal/odoo/rpc_test.go
git commit -m "feat: Odoo JSON-RPC 타입 정의 및 요청 빌더"
```

---

### Task 3: Odoo HTTP 클라이언트 + 인증

**Files:**
- Create: `internal/odoo/client.go`
- Create: `internal/odoo/auth.go`
- Test: `internal/odoo/auth_test.go`

- [ ] **Step 1: 테스트 작성 - 인증 mock**

```go
// internal/odoo/auth_test.go
package odoo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthenticate_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 세션 쿠키 설정
		http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "test-session-123"})
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]interface{}{
				"uid":          2,
				"username":     "admin",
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
	if client.SessionID == "" {
		t.Error("SessionID가 비어있으면 안됨")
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
		// API Key는 Basic Auth 헤더로 전송됨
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
```

- [ ] **Step 2: 테스트 실행 - 실패 확인**

```bash
go test ./internal/odoo/ -v -run TestAuthenticate
```

Expected: 컴파일 에러 (NewClient, Authenticate 미정의)

- [ ] **Step 3: OdooClient 구현**

```go
// internal/odoo/client.go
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

// OdooClient - Odoo JSON-RPC 클라이언트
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

// NewClient - 새 클라이언트 생성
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

// callRPC - JSON-RPC 호출 실행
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

	// API Key 인증 시 Basic Auth 헤더 추가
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

// CallKW - /web/dataset/call_kw 호출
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
```

- [ ] **Step 4: 인증 로직 구현**

```go
// internal/odoo/auth.go
package odoo

import (
	"encoding/json"
	"fmt"
)

// authResult - 인증 응답 파싱용
type authResult struct {
	UID           interface{} `json:"uid"`
	Username      string      `json:"username"`
	ServerVersion string      `json:"server_version"`
}

// Authenticate - password 방식 인증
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

// AuthenticateWithAPIKey - API Key 방식 인증
func (c *OdooClient) AuthenticateWithAPIKey(login, apiKey string) error {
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

// parseAuthResult - 인증 응답 파싱 및 세션 저장
func (c *OdooClient) parseAuthResult(result json.RawMessage, login string) error {
	var auth authResult
	if err := json.Unmarshal(result, &auth); err != nil {
		return fmt.Errorf("인증 응답 파싱 실패: %w", err)
	}

	// uid가 false(bool)이면 인증 실패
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

	// 쿠키에서 session_id 추출
	for _, cookie := range c.httpClient.Jar.Cookies(nil) {
		if cookie.Name == "session_id" {
			c.SessionID = cookie.Value
			break
		}
	}
	// cookiejar 에서는 URL 없이 Cookies를 가져올 수 없으므로 SessionID는 서버에서 온 쿠키로 자동 관리됨
	// SessionID 필드는 디버깅 용도

	return nil
}
```

- [ ] **Step 5: 테스트 통과 확인**

```bash
go test ./internal/odoo/ -v -run TestAuthenticate
```

Expected: 모든 인증 테스트 PASS

- [ ] **Step 6: 커밋**

```bash
git add internal/odoo/client.go internal/odoo/auth.go internal/odoo/auth_test.go
git commit -m "feat: Odoo HTTP 클라이언트 및 인증 구현 (password, API Key)"
```

---

### Task 4: Odoo 데이터 메서드 (SearchRead, FieldsGet, SearchCount)

**Files:**
- Create: `internal/odoo/methods.go`
- Test: `internal/odoo/methods_test.go`

- [ ] **Step 1: 테스트 작성**

```go
// internal/odoo/methods_test.go
package odoo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockOdooServer - 테스트용 Odoo 서버 mock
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
	client.UID = 1 // 인증 건너뛰기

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
				"string":   "Name",
				"type":     "char",
				"required": true,
				"readonly": false,
			},
			"stage_id": map[string]interface{}{
				"string":   "Stage",
				"type":     "many2one",
				"relation": "crm.stage",
				"required": false,
				"readonly": false,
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
```

- [ ] **Step 2: 테스트 실행 - 실패 확인**

```bash
go test ./internal/odoo/ -v -run "TestSearchRead|TestFieldsGet|TestSearchCount"
```

Expected: 컴파일 에러

- [ ] **Step 3: 데이터 메서드 구현**

```go
// internal/odoo/methods.go
package odoo

import (
	"encoding/json"
	"fmt"
)

// SearchRead - search_read 호출: 레코드 검색 + 데이터 읽기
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

	// Odoo 19에서는 {records: [...], length: N} 형태로 응답
	var searchResult struct {
		Records []map[string]interface{} `json:"records"`
		Length  int                      `json:"length"`
	}
	if err := json.Unmarshal(result, &searchResult); err != nil {
		// Odoo 16/17에서는 배열로 직접 응답하는 경우도 있음
		var records []map[string]interface{}
		if err2 := json.Unmarshal(result, &records); err2 != nil {
			return nil, 0, fmt.Errorf("search_read 응답 파싱 실패: %w", err)
		}
		return records, len(records), nil
	}

	return searchResult.Records, searchResult.Length, nil
}

// FieldsGet - fields_get 호출: 모델 필드 메타데이터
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

// SearchCount - search_count 호출: 레코드 수 조회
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

// Read - read 호출: ID로 레코드 읽기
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

// NameSearch - name_search 호출: 이름으로 검색 (자동완성용)
func (c *OdooClient) NameSearch(model string, name string, limit int) ([][2]interface{}, error) {
	kwargs := map[string]interface{}{
		"name":  name,
		"limit": limit,
	}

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

// Write - write 호출: 레코드 수정
func (c *OdooClient) Write(model string, ids []int, values map[string]interface{}) error {
	_, err := c.CallKW(model, "write", []interface{}{ids, values}, nil)
	if err != nil {
		return fmt.Errorf("write 실패: %w", err)
	}
	return nil
}

// Create - create 호출: 레코드 생성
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

// Unlink - unlink 호출: 레코드 삭제
func (c *OdooClient) Unlink(model string, ids []int) error {
	_, err := c.CallKW(model, "unlink", []interface{}{ids}, nil)
	if err != nil {
		return fmt.Errorf("unlink 실패: %w", err)
	}
	return nil
}
```

- [ ] **Step 4: 테스트 통과 확인**

```bash
go test ./internal/odoo/ -v
```

Expected: 모든 테스트 PASS

- [ ] **Step 5: 커밋**

```bash
git add internal/odoo/methods.go internal/odoo/methods_test.go
git commit -m "feat: Odoo 데이터 메서드 구현 (SearchRead, FieldsGet, SearchCount 등)"
```

---

### Task 5: URL Path → Model 매핑

**Files:**
- Create: `internal/odoo/urlmap.go`
- Test: `internal/odoo/urlmap_test.go`

- [ ] **Step 1: 테스트 작성**

```go
// internal/odoo/urlmap_test.go
package odoo

import "testing"

func TestModelFromURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		want    string
		wantErr bool
	}{
		{"CRM 기본", "https://gnstudio001.odoo.com/odoo/crm", "crm.lead", false},
		{"CRM 디버그", "https://gnstudio001.odoo.com/odoo/crm?debug=1", "crm.lead", false},
		{"연락처", "https://gnstudio001.odoo.com/odoo/contacts", "res.partner", false},
		{"판매", "https://gnstudio001.odoo.com/odoo/sales", "sale.order", false},
		{"직원", "https://gnstudio001.odoo.com/odoo/employees", "hr.employee", false},
		{"알 수 없는 경로", "https://gnstudio001.odoo.com/odoo/unknown-path", "", true},
		{"빈 경로", "https://gnstudio001.odoo.com/", "", true},
		{"잘못된 URL", "not-a-url", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ModelFromURL(tt.rawURL)
			if (err != nil) != tt.wantErr {
				t.Errorf("ModelFromURL(%q) error = %v, wantErr %v", tt.rawURL, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ModelFromURL(%q) = %q, want %q", tt.rawURL, got, tt.want)
			}
		})
	}
}

func TestModelFromPath(t *testing.T) {
	tests := []struct {
		path string
		want string
		ok   bool
	}{
		{"crm", "crm.lead", true},
		{"contacts", "res.partner", true},
		{"unknown", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, ok := ModelFromPath(tt.path)
			if ok != tt.ok {
				t.Errorf("ModelFromPath(%q) ok = %v, want %v", tt.path, ok, tt.ok)
			}
			if got != tt.want {
				t.Errorf("ModelFromPath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: 테스트 실행 - 실패 확인**

```bash
go test ./internal/odoo/ -v -run "TestModelFrom"
```

Expected: 컴파일 에러

- [ ] **Step 3: URL 매핑 구현**

```go
// internal/odoo/urlmap.go
package odoo

import (
	"fmt"
	"net/url"
	"strings"
)

// pathModelMap - Odoo URL path → 모델명 매핑 (Odoo 19 기준)
var pathModelMap = map[string]string{
	"crm":               "crm.lead",
	"contacts":          "res.partner",
	"customers":         "res.partner",
	"calendar":          "calendar.event",
	"employees":         "hr.employee",
	"bills":             "account.move",
	"customer-invoices": "account.move",
	"vendor-bills":      "account.move",
	"entries":           "account.move",
	"deliveries":        "stock.picking",
	"internal":          "stock.picking",
	"receipts":          "stock.picking",
	"documents":         "documents.document",
	"all-tasks":         "project.task",
	"sales":             "sale.order",
	"purchase":          "purchase.order",
	"inventory":         "product.product",
	"products":          "product.template",
	"manufacturing":     "mrp.production",
	"timesheets":        "account.analytic.line",
	"expenses":          "hr.expense",
	"time-off":          "hr.leave",
	"recruitment":       "hr.applicant",
	"referrals":         "hr.referral",
	"fleet":             "fleet.vehicle",
	"maintenance":       "maintenance.request",
	"helpdesk":          "helpdesk.ticket",
	"appointments":      "appointment.type",
	"surveys":           "survey.survey",
	"email-marketing":   "mailing.mailing",
	"sms-marketing":     "mailing.mailing",
	"events":            "event.event",
	"lunch":             "lunch.order",
	"discuss":           "mail.channel",
	"approvals":         "approval.request",
	"sign":              "sign.request",
	"subscriptions":     "sale.order",
	"rental":            "sale.order",
}

// ModelFromPath - path 문자열로 모델명 조회
func ModelFromPath(path string) (string, bool) {
	model, ok := pathModelMap[path]
	return model, ok
}

// ModelFromURL - Odoo 전체 URL에서 모델명 추출
// 예: "https://gnstudio001.odoo.com/odoo/crm?debug=1" → "crm.lead"
func ModelFromURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("URL 파싱 실패: %w", err)
	}

	// /odoo/{path} 형태에서 path 추출
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")

	// "odoo" 이후의 첫 번째 세그먼트를 path로 사용
	var pathKey string
	for i, seg := range segments {
		if seg == "odoo" && i+1 < len(segments) {
			pathKey = segments[i+1]
			break
		}
	}

	if pathKey == "" {
		return "", fmt.Errorf("URL에서 모델 경로를 찾을 수 없음: %s", rawURL)
	}

	model, ok := ModelFromPath(pathKey)
	if !ok {
		return "", fmt.Errorf("알 수 없는 경로: %q (URL: %s)", pathKey, rawURL)
	}

	return model, nil
}
```

- [ ] **Step 4: 테스트 통과 확인**

```bash
go test ./internal/odoo/ -v -run "TestModelFrom"
```

Expected: 모든 테스트 PASS

- [ ] **Step 5: 커밋**

```bash
git add internal/odoo/urlmap.go internal/odoo/urlmap_test.go
git commit -m "feat: URL path → Odoo 모델 매핑 구현"
```

---

### Task 6: Config 패키지 (YAML 설정, Profile 구조체)

**Files:**
- Create: `internal/config/profile.go`
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

- [ ] **Step 1: 테스트 작성**

```go
// internal/config/config_test.go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_FromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `
profiles:
  - name: test-prod
    url: https://test.odoo.com
    db: testdb
    auth:
      method: apikey
      login: admin@test.com
      apikey: my-secret-key
    default_model: crm.lead
    lang: ko_KR
    tz: Asia/Seoul

active_profile: test-prod

ui:
  theme: dark
  page_size: 20
  date_format: "2006-01-02"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFromFile(configPath)
	if err != nil {
		t.Fatalf("설정 로드 실패: %v", err)
	}
	if cfg.ActiveProfile != "test-prod" {
		t.Errorf("ActiveProfile = %q, want %q", cfg.ActiveProfile, "test-prod")
	}
	if len(cfg.Profiles) != 1 {
		t.Fatalf("프로필 수 = %d, want 1", len(cfg.Profiles))
	}
	p := cfg.Profiles[0]
	if p.Name != "test-prod" {
		t.Errorf("Profile.Name = %q, want %q", p.Name, "test-prod")
	}
	if p.URL != "https://test.odoo.com" {
		t.Errorf("Profile.URL = %q", p.URL)
	}
	if p.Auth.Method != "apikey" {
		t.Errorf("Auth.Method = %q, want %q", p.Auth.Method, "apikey")
	}
	if cfg.UI.PageSize != 20 {
		t.Errorf("UI.PageSize = %d, want 20", cfg.UI.PageSize)
	}
}

func TestGetActiveProfile(t *testing.T) {
	cfg := &Config{
		Profiles: []Profile{
			{Name: "prod", URL: "https://prod.odoo.com", DB: "prod"},
			{Name: "dev", URL: "http://localhost:8069", DB: "dev"},
		},
		ActiveProfile: "dev",
	}

	p, err := cfg.GetActiveProfile()
	if err != nil {
		t.Fatalf("프로필 조회 실패: %v", err)
	}
	if p.Name != "dev" {
		t.Errorf("Name = %q, want %q", p.Name, "dev")
	}
}

func TestGetActiveProfile_NotFound(t *testing.T) {
	cfg := &Config{
		ActiveProfile: "nonexistent",
	}
	_, err := cfg.GetActiveProfile()
	if err == nil {
		t.Error("존재하지 않는 프로필에 대해 에러가 발생해야 함")
	}
}

func TestLoadConfig_DefaultValues(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `
profiles:
  - name: minimal
    url: https://test.odoo.com
    db: testdb
    auth:
      method: password
      login: admin
      password: admin

active_profile: minimal
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFromFile(configPath)
	if err != nil {
		t.Fatalf("설정 로드 실패: %v", err)
	}
	// 기본값 확인
	if cfg.UI.PageSize != 20 {
		t.Errorf("기본 PageSize = %d, want 20", cfg.UI.PageSize)
	}
	if cfg.UI.Theme != "dark" {
		t.Errorf("기본 Theme = %q, want %q", cfg.UI.Theme, "dark")
	}
}
```

- [ ] **Step 2: 테스트 실행 - 실패 확인**

```bash
go test ./internal/config/ -v
```

Expected: 컴파일 에러

- [ ] **Step 3: Profile 구조체 정의**

```go
// internal/config/profile.go
package config

// Profile - Odoo 연결 프로필
type Profile struct {
	Name         string     `yaml:"name"`
	URL          string     `yaml:"url"`
	DB           string     `yaml:"db"`
	Auth         AuthConfig `yaml:"auth"`
	DefaultModel string     `yaml:"default_model,omitempty"`
	Lang         string     `yaml:"lang,omitempty"`
	TZ           string     `yaml:"tz,omitempty"`
}

// AuthConfig - 인증 설정
type AuthConfig struct {
	Method   string `yaml:"method"`   // "apikey" | "password"
	Login    string `yaml:"login"`
	APIKey   string `yaml:"apikey,omitempty"`
	Password string `yaml:"password,omitempty"`
}

// UIConfig - UI 설정
type UIConfig struct {
	Theme      string `yaml:"theme"`
	PageSize   int    `yaml:"page_size"`
	DateFormat string `yaml:"date_format"`
}
```

- [ ] **Step 4: Config 로드 구현**

```go
// internal/config/config.go
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config - 전체 설정
type Config struct {
	Profiles      []Profile `yaml:"profiles"`
	ActiveProfile string    `yaml:"active_profile"`
	UI            UIConfig  `yaml:"ui"`
}

// DefaultConfigPath - 기본 설정 파일 경로
func DefaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "odoo-tui", "config.yaml")
}

// LoadFromFile - YAML 파일에서 설정 로드
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("설정 파일 읽기 실패: %w", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("YAML 파싱 실패: %w", err)
	}

	cfg.applyDefaults()
	return cfg, nil
}

// applyDefaults - 기본값 적용
func (c *Config) applyDefaults() {
	if c.UI.Theme == "" {
		c.UI.Theme = "dark"
	}
	if c.UI.PageSize == 0 {
		c.UI.PageSize = 20
	}
	if c.UI.DateFormat == "" {
		c.UI.DateFormat = "2006-01-02"
	}
}

// GetActiveProfile - 활성 프로필 반환
func (c *Config) GetActiveProfile() (*Profile, error) {
	for i := range c.Profiles {
		if c.Profiles[i].Name == c.ActiveProfile {
			return &c.Profiles[i], nil
		}
	}
	return nil, fmt.Errorf("프로필을 찾을 수 없음: %q", c.ActiveProfile)
}

// GetProfile - 이름으로 프로필 조회
func (c *Config) GetProfile(name string) (*Profile, error) {
	for i := range c.Profiles {
		if c.Profiles[i].Name == name {
			return &c.Profiles[i], nil
		}
	}
	return nil, fmt.Errorf("프로필을 찾을 수 없음: %q", name)
}

// Exists - 설정 파일 존재 여부
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
```

- [ ] **Step 5: 테스트 통과 확인**

```bash
go get gopkg.in/yaml.v3
go test ./internal/config/ -v
```

Expected: 모든 테스트 PASS

- [ ] **Step 6: 커밋**

```bash
git add internal/config/
git commit -m "feat: Config 패키지 구현 (YAML 설정 로드, Profile 구조체)"
```

---

### Task 7: Cobra Root Command + 플래그 통합

**Files:**
- Modify: `cmd/root.go`

- [ ] **Step 1: root command에 플래그 및 설정 초기화 추가**

```go
// cmd/root.go
package cmd

import (
	"fmt"
	"os"

	"odoo-tui/internal/config"

	"github.com/spf13/cobra"
)

var (
	cfgFile    string
	profileName string
	appConfig  *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "odoo-tui",
	Short: "Odoo Terminal UI - 터미널에서 Odoo를 조작하는 TUI 도구",
	Long: `odoo-tui는 Odoo 백엔드를 macOS 터미널에서 직접 조작할 수 있는
TUI(Terminal User Interface) CLI 도구입니다.

브라우저를 떠나지 않고 데이터 조회, 레코드 탐색, CRUD 작업을 수행할 수 있습니다.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// query --help 등에서는 설정 로드 불필요
		if cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}
		return loadConfig()
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "설정 파일 경로 (기본: ~/.config/odoo-tui/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&profileName, "profile", "", "사용할 프로필 이름")
}

func loadConfig() error {
	path := cfgFile
	if path == "" {
		path = config.DefaultConfigPath()
	}

	if !config.Exists(path) {
		return fmt.Errorf("설정 파일이 없습니다: %s\n먼저 설정 파일을 생성해주세요.", path)
	}

	cfg, err := config.LoadFromFile(path)
	if err != nil {
		return err
	}

	if profileName != "" {
		cfg.ActiveProfile = profileName
	}

	appConfig = cfg
	return nil
}

// GetConfig - 다른 커맨드에서 설정 접근
func GetConfig() *config.Config {
	return appConfig
}

// MustGetProfile - 활성 프로필 가져오기 (없으면 에러 출력 후 종료)
func MustGetProfile() *config.Profile {
	if appConfig == nil {
		fmt.Fprintln(os.Stderr, "설정이 로드되지 않았습니다")
		os.Exit(1)
	}
	profile, err := appConfig.GetActiveProfile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return profile
}
```

- [ ] **Step 2: 빌드 확인**

```bash
go mod tidy
go build -o odoo-tui .
./odoo-tui --help
```

Expected: 사용법과 플래그(--config, --profile)가 표시됨

- [ ] **Step 3: 커밋**

```bash
git add cmd/root.go
git commit -m "feat: Root command에 설정 파일/프로필 플래그 연동"
```

---

### Task 8: Query 서브커맨드 (원샷 출력 모드)

**Files:**
- Create: `cmd/query.go`
- Create: `internal/output/table.go`
- Create: `internal/output/json.go`

- [ ] **Step 1: 출력 포맷터 구현 - JSON**

```go
// internal/output/json.go
package output

import (
	"encoding/json"
	"fmt"
	"io"
)

// WriteJSON - 레코드를 JSON 형태로 출력
func WriteJSON(w io.Writer, records []map[string]interface{}) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON 직렬화 실패: %w", err)
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}
```

- [ ] **Step 2: 출력 포맷터 구현 - Table**

```go
// internal/output/table.go
package output

import (
	"fmt"
	"io"
	"strings"
)

// WriteTable - 레코드를 터미널 테이블 형태로 출력
func WriteTable(w io.Writer, records []map[string]interface{}, fields []string) {
	if len(records) == 0 {
		fmt.Fprintln(w, "레코드 없음")
		return
	}

	// 필드가 지정되지 않으면 첫 레코드의 키 사용
	if len(fields) == 0 {
		for k := range records[0] {
			fields = append(fields, k)
		}
	}

	// 컬럼 너비 계산
	widths := make([]int, len(fields))
	for i, f := range fields {
		widths[i] = len(f)
	}
	for _, rec := range records {
		for i, f := range fields {
			val := formatValue(rec[f])
			if len(val) > widths[i] {
				widths[i] = len(val)
			}
		}
	}

	// 최대 너비 제한
	for i := range widths {
		if widths[i] > 40 {
			widths[i] = 40
		}
	}

	// 헤더 출력
	printRow(w, fields, widths)
	printSeparator(w, widths)

	// 데이터 행 출력
	for _, rec := range records {
		vals := make([]string, len(fields))
		for i, f := range fields {
			vals[i] = formatValue(rec[f])
		}
		printRow(w, vals, widths)
	}
}

func formatValue(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case bool:
		if val {
			return "✓"
		}
		return "✗"
	case []interface{}:
		// many2one: [id, "display_name"]
		if len(val) == 2 {
			return fmt.Sprintf("%v", val[1])
		}
		return fmt.Sprintf("%v", val)
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 40 {
			return s[:37] + "..."
		}
		return s
	}
}

func printRow(w io.Writer, vals []string, widths []int) {
	parts := make([]string, len(vals))
	for i, v := range vals {
		if len(v) > widths[i] {
			v = v[:widths[i]-3] + "..."
		}
		parts[i] = fmt.Sprintf("%-*s", widths[i], v)
	}
	fmt.Fprintf(w, "  %s\n", strings.Join(parts, "  "))
}

func printSeparator(w io.Writer, widths []int) {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = strings.Repeat("─", w)
	}
	fmt.Fprintf(io.Writer(w), "  %s\n", strings.Join(parts, "──"))
}
```

- [ ] **Step 3: Query 커맨드 구현**

```go
// cmd/query.go
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"odoo-tui/internal/odoo"
	"odoo-tui/internal/output"

	"github.com/spf13/cobra"
)

var (
	queryModel  string
	queryFields string
	queryDomain string
	queryLimit  int
	queryOffset int
	queryOrder  string
	queryOutput string
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Odoo 데이터를 조회하여 stdout으로 출력 (파이프/스크립트용)",
	Example: `  odoo-tui query --model crm.lead --fields name,stage_id --limit 10
  odoo-tui query --model crm.lead --domain "[['stage_id.name','=','New']]" --output json
  odoo-tui query --model res.partner --output table`,
	RunE: runQuery,
}

func init() {
	queryCmd.Flags().StringVarP(&queryModel, "model", "m", "", "조회할 Odoo 모델 (필수)")
	queryCmd.Flags().StringVarP(&queryFields, "fields", "f", "", "표시할 필드 (쉼표 구분)")
	queryCmd.Flags().StringVarP(&queryDomain, "domain", "d", "[]", "검색 도메인 (JSON 배열)")
	queryCmd.Flags().IntVarP(&queryLimit, "limit", "l", 20, "결과 수 제한")
	queryCmd.Flags().IntVar(&queryOffset, "offset", 0, "결과 오프셋")
	queryCmd.Flags().StringVar(&queryOrder, "order", "", "정렬 (예: 'name asc')")
	queryCmd.Flags().StringVarP(&queryOutput, "output", "o", "table", "출력 형식: table | json | csv")
	queryCmd.MarkFlagRequired("model")

	rootCmd.AddCommand(queryCmd)
}

func runQuery(cmd *cobra.Command, args []string) error {
	profile := MustGetProfile()

	// Odoo 클라이언트 생성 및 인증
	client := odoo.NewClient(profile.URL, profile.DB)
	if err := authenticateClient(client, profile); err != nil {
		return err
	}

	// 필드 파싱
	fields := odoo.FieldsForModel(queryModel)
	if queryFields != "" {
		fields = strings.Split(queryFields, ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
	}

	// 도메인 파싱
	var domain []interface{}
	if err := json.Unmarshal([]byte(queryDomain), &domain); err != nil {
		return fmt.Errorf("도메인 파싱 실패: %w", err)
	}

	// 데이터 조회
	records, total, err := client.SearchRead(queryModel, domain, fields, queryLimit, queryOffset, queryOrder)
	if err != nil {
		return err
	}

	// 출력
	switch queryOutput {
	case "json":
		return output.WriteJSON(os.Stdout, records)
	case "table":
		fmt.Fprintf(os.Stderr, "%s: %d건 (전체 %d건)\n\n", queryModel, len(records), total)
		output.WriteTable(os.Stdout, records, fields)
	case "csv":
		// Phase 4에서 구현
		return fmt.Errorf("CSV 출력은 아직 구현되지 않았습니다")
	default:
		return fmt.Errorf("알 수 없는 출력 형식: %q", queryOutput)
	}

	return nil
}

func authenticateClient(client *odoo.OdooClient, profile *config.Profile) error {
	switch profile.Auth.Method {
	case "apikey":
		return client.AuthenticateWithAPIKey(profile.Auth.Login, profile.Auth.APIKey)
	case "password":
		return client.Authenticate(profile.Auth.Login, profile.Auth.Password)
	default:
		return fmt.Errorf("알 수 없는 인증 방식: %q", profile.Auth.Method)
	}
}
```

Note: `cmd/query.go`에서 `config` 패키지 import가 필요함 - `authenticateClient` 함수에서 `*config.Profile` 사용. import에 `"odoo-tui/internal/config"` 추가 필요.

- [ ] **Step 4: 빌드 및 help 확인**

```bash
go mod tidy
go build -o odoo-tui .
./odoo-tui query --help
```

Expected: query 서브커맨드의 플래그와 예제가 표시됨

- [ ] **Step 5: 커밋**

```bash
git add cmd/query.go internal/output/table.go internal/output/json.go
git commit -m "feat: Query 서브커맨드 및 출력 포맷터 구현 (table, json)"
```

---

### Task 9: 기본 TUI 앱 셸 (헤더 + 푸터 + 화면 전환)

**Files:**
- Create: `internal/tui/styles.go`
- Create: `internal/tui/keys.go`
- Create: `internal/tui/messages.go`
- Create: `internal/tui/header.go`
- Create: `internal/tui/footer.go`
- Create: `internal/tui/app.go`
- Create: `cmd/tui.go`

- [ ] **Step 1: 스타일 정의**

```go
// internal/tui/styles.go
package tui

import "github.com/charmbracelet/lipgloss"

// 색상 정의
var (
	ColorPrimary   = lipgloss.Color("#7C3AED") // 보라색
	ColorSecondary = lipgloss.Color("#06B6D4") // 청록색
	ColorSuccess   = lipgloss.Color("#10B981") // 초록색
	ColorWarning   = lipgloss.Color("#F59E0B") // 노란색
	ColorError     = lipgloss.Color("#EF4444") // 빨간색
	ColorMuted     = lipgloss.Color("#6B7280") // 회색
	ColorBg        = lipgloss.Color("#1F2937") // 어두운 배경
	ColorFg        = lipgloss.Color("#F9FAFB") // 밝은 글자
)

// 스타일 정의
var (
	HeaderStyle = lipgloss.NewStyle().
			Background(ColorPrimary).
			Foreground(ColorFg).
			Bold(true).
			Padding(0, 1)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Padding(0, 1)

	FooterKeyStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true)

	FooterDescStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorError).
			Bold(true).
			Padding(0, 1)

	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)
)
```

- [ ] **Step 2: 키맵 정의**

```go
// internal/tui/keys.go
package tui

import "github.com/charmbracelet/bubbles/key"

// KeyMap - 전역 키 바인딩
type KeyMap struct {
	Quit       key.Binding
	Help       key.Binding
	ModelPick  key.Binding
	Search     key.Binding
	Filter     key.Binding
	Create     key.Binding
	Refresh    key.Binding
	Back       key.Binding
	Enter      key.Binding
	NextPage   key.Binding
	PrevPage   key.Binding
}

// DefaultKeyMap - 기본 키 바인딩
var DefaultKeyMap = KeyMap{
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "종료"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "도움말"),
	),
	ModelPick: key.NewBinding(
		key.WithKeys("m"),
		key.WithHelp("m", "모델 선택"),
	),
	Search: key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "검색"),
	),
	Filter: key.NewBinding(
		key.WithKeys("f"),
		key.WithHelp("f", "필터"),
	),
	Create: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "생성"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "새로고침"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc", "backspace"),
		key.WithHelp("esc", "뒤로"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "선택"),
	),
	NextPage: key.NewBinding(
		key.WithKeys("right", "l"),
		key.WithHelp("→", "다음 페이지"),
	),
	PrevPage: key.NewBinding(
		key.WithKeys("left", "h"),
		key.WithHelp("←", "이전 페이지"),
	),
}
```

- [ ] **Step 3: 커스텀 메시지 타입 정의**

```go
// internal/tui/messages.go
package tui

// Screen - 화면 식별자
type Screen int

const (
	ScreenModelPicker Screen = iota
	ScreenRecordList
	ScreenRecordDetail
	ScreenFilter
	ScreenRecordEdit
)

// SwitchScreenMsg - 화면 전환 메시지
type SwitchScreenMsg struct {
	Screen Screen
	Model  string // 전환 시 대상 모델
	ID     int    // 전환 시 대상 레코드 ID (상세보기 등)
}

// RecordsLoadedMsg - 레코드 로드 완료 메시지
type RecordsLoadedMsg struct {
	Records []map[string]interface{}
	Total   int
	Model   string
	Fields  []string
}

// ErrorMsg - 에러 메시지
type ErrorMsg struct {
	Err error
}

func (e ErrorMsg) Error() string { return e.Err.Error() }

// StatusMsg - 상태 표시 메시지
type StatusMsg string
```

- [ ] **Step 4: 헤더 컴포넌트**

```go
// internal/tui/header.go
package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// RenderHeader - 헤더 렌더링
func RenderHeader(width int, profileName, serverVersion, userName, currentModel string) string {
	left := HeaderStyle.Render(" odoo-tui ")
	middle := HeaderStyle.Copy().Background(ColorSecondary).
		Render(fmt.Sprintf(" %s (%s) ", profileName, serverVersion))
	right := HeaderStyle.Copy().Background(ColorMuted).
		Render(fmt.Sprintf(" %s ", userName))

	var modelInfo string
	if currentModel != "" {
		modelInfo = HeaderStyle.Copy().Background(lipgloss.Color("#374151")).
			Render(fmt.Sprintf(" %s ", currentModel))
	}

	bar := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", middle, " ", right)
	if modelInfo != "" {
		bar = lipgloss.JoinHorizontal(lipgloss.Top, bar, " ", modelInfo)
	}

	// 남은 너비를 배경색으로 채우기
	barWidth := lipgloss.Width(bar)
	if barWidth < width {
		padding := HeaderStyle.Copy().Background(ColorBg).
			Width(width - barWidth).Render("")
		bar = lipgloss.JoinHorizontal(lipgloss.Top, bar, padding)
	}

	return bar
}
```

- [ ] **Step 5: 푸터 컴포넌트**

```go
// internal/tui/footer.go
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// FooterItem - 푸터 키 힌트 항목
type FooterItem struct {
	Key  string
	Desc string
}

// RenderFooter - 푸터 렌더링
func RenderFooter(width int, items []FooterItem) string {
	var parts []string
	for _, item := range items {
		k := FooterKeyStyle.Render("[" + item.Key + "]")
		d := FooterDescStyle.Render(item.Desc)
		parts = append(parts, k+d)
	}

	content := strings.Join(parts, "  ")
	return lipgloss.NewStyle().Width(width).Padding(0, 1).Render(content)
}

// ListFooterItems - 레코드 리스트 화면 푸터 항목
func ListFooterItems() []FooterItem {
	return []FooterItem{
		{"m", "모델"},
		{"/", "검색"},
		{"f", "필터"},
		{"c", "생성"},
		{"r", "새로고침"},
		{"?", "도움말"},
		{"q", "종료"},
	}
}

// DetailFooterItems - 레코드 상세 화면 푸터 항목
func DetailFooterItems() []FooterItem {
	return []FooterItem{
		{"e", "편집"},
		{"d", "삭제"},
		{"b", "뒤로"},
		{"?", "도움말"},
		{"q", "종료"},
	}
}
```

- [ ] **Step 6: 앱 루트 모델 구현**

```go
// internal/tui/app.go
package tui

import (
	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// App - TUI 루트 모델
type App struct {
	config   *config.Config
	profile  *config.Profile
	client   *odoo.OdooClient
	width    int
	height   int
	ready    bool
	err      error
	screen   Screen
	model    string // 현재 활성 Odoo 모델
	loading  bool

	// 화면 컴포넌트 (Phase 1에서는 recordList만)
	recordList *RecordListScreen
}

// NewApp - 새 TUI 앱 생성
func NewApp(cfg *config.Config, profile *config.Profile, client *odoo.OdooClient, initialModel string) *App {
	app := &App{
		config:  cfg,
		profile: profile,
		client:  client,
		screen:  ScreenRecordList,
		model:   initialModel,
	}

	if initialModel == "" {
		initialModel = profile.DefaultModel
	}
	if initialModel == "" {
		initialModel = "res.partner"
	}
	app.model = initialModel

	app.recordList = NewRecordListScreen(client, cfg, initialModel)

	return app
}

func (a *App) Init() tea.Cmd {
	return a.recordList.Init()
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.ready = true
		// 콘텐츠 영역 높이 = 전체 - 헤더(1) - 푸터(1) - 여백(2)
		contentHeight := a.height - 4
		if a.recordList != nil {
			a.recordList.SetSize(a.width, contentHeight)
		}
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "q":
			if a.screen == ScreenRecordList {
				return a, tea.Quit
			}
		}

	case ErrorMsg:
		a.err = msg.Err
		a.loading = false
		return a, nil

	case SwitchScreenMsg:
		a.screen = msg.Screen
		a.model = msg.Model
		return a, nil
	}

	// 현재 화면에 메시지 전달
	var cmd tea.Cmd
	switch a.screen {
	case ScreenRecordList:
		if a.recordList != nil {
			cmd = a.recordList.Update(msg)
		}
	}

	return a, cmd
}

func (a *App) View() string {
	if !a.ready {
		return "로딩 중..."
	}

	header := RenderHeader(a.width, a.profile.Name, a.client.ServerVersion, a.profile.Auth.Login, a.model)

	// 콘텐츠
	var content string
	switch a.screen {
	case ScreenRecordList:
		if a.recordList != nil {
			content = a.recordList.View()
		}
	default:
		content = "화면 준비 중..."
	}

	// 에러 배너
	if a.err != nil {
		errBanner := ErrorStyle.Width(a.width).Render("⚠ " + a.err.Error())
		content = lipgloss.JoinVertical(lipgloss.Left, errBanner, content)
	}

	// 푸터
	footer := RenderFooter(a.width, ListFooterItems())

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}
```

- [ ] **Step 7: tui 커맨드 작성**

```go
// cmd/tui.go
package cmd

import (
	"fmt"

	"odoo-tui/internal/odoo"
	"odoo-tui/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var urlFlag string

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "대화형 TUI 모드 실행",
	RunE:  runTUI,
}

func init() {
	tuiCmd.Flags().StringVar(&urlFlag, "url", "", "Odoo URL (자동으로 모델 판별)")
	rootCmd.AddCommand(tuiCmd)

	// TUI를 기본 실행 모드로 설정
	rootCmd.RunE = runTUI
}

func runTUI(cmd *cobra.Command, args []string) error {
	profile := MustGetProfile()

	// Odoo 클라이언트 생성 및 인증
	client := odoo.NewClient(profile.URL, profile.DB)
	if err := authenticateClient(client, profile); err != nil {
		return fmt.Errorf("인증 실패: %w", err)
	}

	// URL에서 모델 추출 (--url 플래그)
	var initialModel string
	if urlFlag != "" {
		model, err := odoo.ModelFromURL(urlFlag)
		if err != nil {
			return fmt.Errorf("URL에서 모델 판별 실패: %w", err)
		}
		initialModel = model
	}

	app := tui.NewApp(appConfig, profile, client, initialModel)
	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
```

- [ ] **Step 8: 빌드 확인 (RecordListScreen은 다음 Task에서 구현)**

이 시점에서는 `RecordListScreen` 타입이 없어서 컴파일이 안됨. 다음 Task에서 함께 구현.

- [ ] **Step 9: 커밋 (다음 Task와 함께)**

---

### Task 10: 레코드 리스트 화면 (페이지네이션, 인라인 검색)

**Files:**
- Create: `internal/tui/screens/record_list.go`
- Modify: `internal/tui/app.go` (import 수정)

Note: `RecordListScreen`은 `internal/tui` 패키지에 직접 배치하여 `App`과 같은 패키지에서 접근 가능하게 함. `screens` 디렉토리는 Phase 2에서 화면이 늘어나면 리팩터링.

- [ ] **Step 1: RecordListScreen 구현**

```go
// internal/tui/record_list.go
package tui

import (
	"fmt"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RecordListScreen - 레코드 리스트 화면
type RecordListScreen struct {
	client  *odoo.OdooClient
	config  *config.Config
	model   string
	fields  []string
	records []map[string]interface{}
	total   int
	page    int
	loading bool
	err     error

	// UI 컴포넌트
	table     table.Model
	spinner   spinner.Model
	search    textinput.Model
	searching bool

	width  int
	height int
}

// NewRecordListScreen - 새 레코드 리스트 화면
func NewRecordListScreen(client *odoo.OdooClient, cfg *config.Config, model string) *RecordListScreen {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	ti := textinput.New()
	ti.Placeholder = "검색어 입력..."
	ti.CharLimit = 100

	fields := odoo.FieldsForModel(model)

	return &RecordListScreen{
		client:  client,
		config:  cfg,
		model:   model,
		fields:  fields,
		spinner: s,
		search:  ti,
		loading: true,
	}
}

// Init - 초기 데이터 로드 커맨드
func (r *RecordListScreen) Init() tea.Cmd {
	return tea.Batch(r.spinner.Tick, r.loadRecords(nil, 0))
}

// SetSize - 화면 크기 설정
func (r *RecordListScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.rebuildTable()
}

// loadRecords - 레코드 로드 커맨드
func (r *RecordListScreen) loadRecords(domain []interface{}, offset int) tea.Cmd {
	return func() tea.Msg {
		if domain == nil {
			domain = []interface{}{}
		}
		pageSize := r.config.UI.PageSize
		if pageSize == 0 {
			pageSize = 20
		}

		records, total, err := r.client.SearchRead(
			r.model, domain, r.fields, pageSize, offset, "",
		)
		if err != nil {
			return ErrorMsg{Err: err}
		}

		return RecordsLoadedMsg{
			Records: records,
			Total:   total,
			Model:   r.model,
			Fields:  r.fields,
		}
	}
}

// Update - 메시지 처리
func (r *RecordListScreen) Update(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case RecordsLoadedMsg:
		r.records = msg.Records
		r.total = msg.Total
		r.loading = false
		r.rebuildTable()
		return nil

	case ErrorMsg:
		r.err = msg.Err
		r.loading = false
		return nil

	case spinner.TickMsg:
		if r.loading {
			var cmd tea.Cmd
			r.spinner, cmd = r.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case tea.KeyMsg:
		if r.searching {
			return r.handleSearchInput(msg)
		}

		switch msg.String() {
		case "/":
			r.searching = true
			r.search.Focus()
			return textinput.Blink
		case "r":
			r.loading = true
			r.page = 0
			return tea.Batch(r.spinner.Tick, r.loadRecords(nil, 0))
		case "right", "l":
			return r.nextPage()
		case "left", "h":
			return r.prevPage()
		default:
			var cmd tea.Cmd
			r.table, cmd = r.table.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...)
}

func (r *RecordListScreen) handleSearchInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		query := r.search.Value()
		r.searching = false
		r.search.Blur()
		r.loading = true
		r.page = 0
		var domain []interface{}
		if query != "" {
			domain = []interface{}{[]interface{}{"name", "ilike", query}}
		}
		return tea.Batch(r.spinner.Tick, r.loadRecords(domain, 0))
	case "esc":
		r.searching = false
		r.search.Blur()
		r.search.SetValue("")
		return nil
	default:
		var cmd tea.Cmd
		r.search, cmd = r.search.Update(msg)
		return cmd
	}
}

func (r *RecordListScreen) nextPage() tea.Cmd {
	pageSize := r.config.UI.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	maxPage := (r.total - 1) / pageSize
	if r.page < maxPage {
		r.page++
		r.loading = true
		return tea.Batch(r.spinner.Tick, r.loadRecords(nil, r.page*pageSize))
	}
	return nil
}

func (r *RecordListScreen) prevPage() tea.Cmd {
	if r.page > 0 {
		r.page--
		pageSize := r.config.UI.PageSize
		if pageSize == 0 {
			pageSize = 20
		}
		r.loading = true
		return tea.Batch(r.spinner.Tick, r.loadRecords(nil, r.page*pageSize))
	}
	return nil
}

// rebuildTable - 테이블 컴포넌트 재구성
func (r *RecordListScreen) rebuildTable() {
	if r.width == 0 {
		return
	}

	// 컬럼 너비 계산 (ID 컬럼 + 필드 컬럼)
	allFields := append([]string{"id"}, r.fields...)
	colWidth := (r.width - 4) / len(allFields)
	if colWidth < 8 {
		colWidth = 8
	}
	if colWidth > 30 {
		colWidth = 30
	}

	// ID 컬럼은 좁게
	columns := []table.Column{
		{Title: "ID", Width: 6},
	}
	for _, f := range r.fields {
		columns = append(columns, table.Column{Title: f, Width: colWidth})
	}

	// 행 데이터
	rows := make([]table.Row, len(r.records))
	for i, rec := range r.records {
		row := make(table.Row, len(allFields))
		for j, f := range allFields {
			row[j] = formatFieldValue(rec[f])
		}
		rows[i] = row
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(r.height-3),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Bold(true).
		Foreground(ColorPrimary)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(true)
	t.SetStyles(s)

	r.table = t
}

// View - 화면 렌더링
func (r *RecordListScreen) View() string {
	if r.loading {
		return lipgloss.NewStyle().Padding(1, 2).Render(
			fmt.Sprintf("%s %s 로딩 중...", r.spinner.View(), r.model),
		)
	}

	var b strings.Builder

	// 상태 바
	pageSize := r.config.UI.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	maxPage := 0
	if r.total > 0 {
		maxPage = (r.total - 1) / pageSize
	}
	statusLine := SubtitleStyle.Render(
		fmt.Sprintf("  %s  │  %d건  │  페이지 %d/%d", r.model, r.total, r.page+1, maxPage+1),
	)

	// 검색바
	if r.searching {
		statusLine += "  │  검색: " + r.search.View()
	}

	b.WriteString(statusLine + "\n")

	// 테이블
	b.WriteString(r.table.View())

	return b.String()
}

// formatFieldValue - 필드 값을 문자열로 변환
func formatFieldValue(v interface{}) string {
	if v == nil || v == false {
		return ""
	}
	switch val := v.(type) {
	case bool:
		if val {
			return "✓"
		}
		return "✗"
	case []interface{}:
		if len(val) == 2 {
			return fmt.Sprintf("%v", val[1])
		}
		return fmt.Sprintf("%v", val)
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 30 {
			return s[:27] + "..."
		}
		return s
	}
}
```

- [ ] **Step 2: 모든 의존성 설치 및 빌드**

```bash
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/bubbles
go get github.com/charmbracelet/lipgloss
go mod tidy
go build -o odoo-tui .
```

Expected: 바이너리 생성 성공

- [ ] **Step 3: 전체 테스트 실행**

```bash
go test ./... -v
```

Expected: 모든 테스트 PASS

- [ ] **Step 4: 커밋**

```bash
git add .
git commit -m "feat: Phase 1 완료 - TUI 앱 셸, 레코드 리스트 화면, 인라인 검색, 페이지네이션"
```

---

## Phase 2: TUI 완성

### Task 11: 모델 선택 화면 (Model Picker)

**Files:**
- Create: `internal/tui/model_picker.go`
- Modify: `internal/tui/app.go`

- [ ] **Step 1: ModelPickerScreen 구현**

```go
// internal/tui/model_picker.go
package tui

import (
	"fmt"
	"strings"

	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// modelItem - 모델 리스트 항목
type modelItem struct {
	name        string
	displayName string
}

func (m modelItem) Title() string       { return m.name }
func (m modelItem) Description() string { return m.displayName }
func (m modelItem) FilterValue() string { return m.name + " " + m.displayName }

// 자주 사용하는 모델 목록
var commonModels = []modelItem{
	{"crm.lead", "CRM - 파이프라인"},
	{"res.partner", "연락처"},
	{"sale.order", "판매 주문"},
	{"purchase.order", "구매 주문"},
	{"account.move", "회계 전표/청구서"},
	{"stock.picking", "재고 이동"},
	{"project.task", "프로젝트 작업"},
	{"hr.employee", "직원"},
	{"product.template", "제품"},
	{"calendar.event", "캘린더 이벤트"},
	{"helpdesk.ticket", "헬프데스크 티켓"},
	{"mail.channel", "채팅 채널"},
}

// ModelPickerScreen - 모델 선택 화면
type ModelPickerScreen struct {
	list       list.Model
	search     textinput.Model
	selected   string
	width      int
	height     int
}

// NewModelPickerScreen - 새 모델 선택 화면
func NewModelPickerScreen() *ModelPickerScreen {
	items := make([]list.Item, len(commonModels))
	for i, m := range commonModels {
		items[i] = m
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "모델 선택"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = TitleStyle

	return &ModelPickerScreen{
		list: l,
	}
}

func (m *ModelPickerScreen) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width-2, height)
}

func (m *ModelPickerScreen) Init() tea.Cmd {
	return nil
}

func (m *ModelPickerScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if item, ok := m.list.SelectedItem().(modelItem); ok {
				m.selected = item.name
				return func() tea.Msg {
					return SwitchScreenMsg{
						Screen: ScreenRecordList,
						Model:  item.name,
					}
				}
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m *ModelPickerScreen) View() string {
	return lipgloss.NewStyle().Padding(0, 1).Render(m.list.View())
}
```

- [ ] **Step 2: App에 모델 선택 화면 연동**

`internal/tui/app.go`를 수정하여 `m` 키로 모델 선택 화면 전환, 모델 선택 시 레코드 리스트 화면으로 전환하도록 함.

```go
// app.go의 App 구조체에 필드 추가:
modelPicker *ModelPickerScreen

// NewApp에서 초기화:
app.modelPicker = NewModelPickerScreen()

// Update에서 'm' 키 처리:
case "m":
    a.screen = ScreenModelPicker
    return a, nil

// Update에서 SwitchScreenMsg 처리:
case SwitchScreenMsg:
    a.screen = msg.Screen
    if msg.Model != "" {
        a.model = msg.Model
        a.recordList = NewRecordListScreen(a.client, a.config, msg.Model)
        if a.ready {
            a.recordList.SetSize(a.width, a.height-4)
        }
        return a, a.recordList.Init()
    }

// View에서 ScreenModelPicker 분기:
case ScreenModelPicker:
    content = a.modelPicker.View()
    footer = RenderFooter(a.width, []FooterItem{{"enter", "선택"}, {"/", "필터"}, {"esc", "뒤로"}, {"q", "종료"}})
```

- [ ] **Step 3: WindowSizeMsg에서 modelPicker에도 크기 전달**

```go
if a.modelPicker != nil {
    a.modelPicker.SetSize(a.width, contentHeight)
}
```

- [ ] **Step 4: 빌드 및 확인**

```bash
go build -o odoo-tui . && echo "빌드 성공"
```

- [ ] **Step 5: 커밋**

```bash
git add internal/tui/model_picker.go internal/tui/app.go
git commit -m "feat: 모델 선택 화면 구현 (fuzzy search, 자주 사용 모델 목록)"
```

---

### Task 12: 레코드 상세 화면 (Record Detail)

**Files:**
- Create: `internal/tui/record_detail.go`
- Modify: `internal/tui/app.go`

- [ ] **Step 1: RecordDetailScreen 구현**

```go
// internal/tui/record_detail.go
package tui

import (
	"fmt"
	"sort"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FieldsLoadedMsg - 필드 메타데이터 로드 완료
type FieldsLoadedMsg struct {
	Fields map[string]odoo.FieldDef
}

// RecordDetailLoadedMsg - 레코드 상세 데이터 로드 완료
type RecordDetailLoadedMsg struct {
	Record map[string]interface{}
}

// RecordDetailScreen - 레코드 상세 화면
type RecordDetailScreen struct {
	client   *odoo.OdooClient
	config   *config.Config
	model    string
	recordID int
	record   map[string]interface{}
	fields   map[string]odoo.FieldDef
	loading  bool

	viewport viewport.Model
	spinner  spinner.Model
	width    int
	height   int
}

func NewRecordDetailScreen(client *odoo.OdooClient, cfg *config.Config, model string, recordID int) *RecordDetailScreen {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	return &RecordDetailScreen{
		client:   client,
		config:   cfg,
		model:    model,
		recordID: recordID,
		loading:  true,
		spinner:  s,
	}
}

func (r *RecordDetailScreen) Init() tea.Cmd {
	return tea.Batch(r.spinner.Tick, r.loadData())
}

func (r *RecordDetailScreen) loadData() tea.Cmd {
	return func() tea.Msg {
		// 필드 메타데이터 로드
		fields, err := r.client.FieldsGet(r.model)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("fields_get 실패: %w", err)}
		}

		// 레코드 데이터 로드
		records, err := r.client.Read(r.model, []int{r.recordID}, nil)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("read 실패: %w", err)}
		}
		if len(records) == 0 {
			return ErrorMsg{Err: fmt.Errorf("레코드를 찾을 수 없음: %s/%d", r.model, r.recordID)}
		}

		return RecordDetailLoadedMsg{Record: records[0]}
	}
}

func (r *RecordDetailScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.viewport = viewport.New(width-2, height-2)
	if r.record != nil {
		r.viewport.SetContent(r.renderRecord())
	}
}

func (r *RecordDetailScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case RecordDetailLoadedMsg:
		r.record = msg.Record
		r.loading = false
		if r.width > 0 {
			r.viewport.SetContent(r.renderRecord())
		}
		return nil

	case FieldsLoadedMsg:
		r.fields = msg.Fields
		return nil

	case ErrorMsg:
		r.loading = false
		return nil

	case spinner.TickMsg:
		if r.loading {
			var cmd tea.Cmd
			r.spinner, cmd = r.spinner.Update(msg)
			return cmd
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "b", "esc":
			return func() tea.Msg {
				return SwitchScreenMsg{Screen: ScreenRecordList, Model: r.model}
			}
		}
		var cmd tea.Cmd
		r.viewport, cmd = r.viewport.Update(msg)
		return cmd
	}

	return nil
}

func (r *RecordDetailScreen) View() string {
	if r.loading {
		return lipgloss.NewStyle().Padding(1, 2).Render(
			fmt.Sprintf("%s 레코드 #%d 로딩 중...", r.spinner.View(), r.recordID),
		)
	}

	title := TitleStyle.Render(fmt.Sprintf("  %s #%d", r.model, r.recordID))
	return lipgloss.JoinVertical(lipgloss.Left, title, r.viewport.View())
}

func (r *RecordDetailScreen) renderRecord() string {
	if r.record == nil {
		return "데이터 없음"
	}

	var b strings.Builder

	// 필드 이름 정렬
	var keys []string
	for k := range r.record {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	labelStyle := lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Bold(true).
		Width(25).
		Align(lipgloss.Right)

	valueStyle := lipgloss.NewStyle().
		Foreground(ColorFg).
		PaddingLeft(2)

	for _, k := range keys {
		v := r.record[k]
		label := labelStyle.Render(k)
		value := valueStyle.Render(formatDetailValue(v))
		b.WriteString(label + value + "\n")
	}

	return b.String()
}

func formatDetailValue(v interface{}) string {
	if v == nil || v == false {
		return "-"
	}
	switch val := v.(type) {
	case bool:
		if val {
			return "✓"
		}
		return "✗"
	case []interface{}:
		if len(val) == 2 {
			return fmt.Sprintf("[%v] %v", val[0], val[1])
		}
		items := make([]string, len(val))
		for i, item := range val {
			items[i] = fmt.Sprintf("%v", item)
		}
		return strings.Join(items, ", ")
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 200 {
			return s[:197] + "..."
		}
		return s
	}
}
```

- [ ] **Step 2: App에서 상세 화면 연동**

레코드 리스트에서 Enter 키를 누르면 상세 화면으로 전환. `record_list.go`에서 Enter 키 처리 추가:

```go
// record_list.go의 Update에서 Enter 키 처리 추가:
case "enter":
    if row := r.table.SelectedRow(); row != nil {
        // ID는 첫 번째 컬럼
        var id int
        fmt.Sscanf(row[0], "%d", &id)
        if id > 0 {
            return func() tea.Msg {
                return SwitchScreenMsg{
                    Screen: ScreenRecordDetail,
                    Model:  r.model,
                    ID:     id,
                }
            }
        }
    }
```

`app.go`에서 상세 화면 전환 처리:

```go
// App 구조체에 추가:
recordDetail *RecordDetailScreen

// SwitchScreenMsg 처리에 추가:
case SwitchScreenMsg:
    a.screen = msg.Screen
    switch msg.Screen {
    case ScreenRecordDetail:
        a.recordDetail = NewRecordDetailScreen(a.client, a.config, msg.Model, msg.ID)
        if a.ready {
            a.recordDetail.SetSize(a.width, a.height-4)
        }
        return a, a.recordDetail.Init()
    case ScreenRecordList:
        if msg.Model != "" && msg.Model != a.model {
            a.model = msg.Model
            a.recordList = NewRecordListScreen(a.client, a.config, msg.Model)
            if a.ready {
                a.recordList.SetSize(a.width, a.height-4)
            }
            return a, a.recordList.Init()
        }
    }

// Update에서 ScreenRecordDetail 분기:
case ScreenRecordDetail:
    if a.recordDetail != nil {
        cmd = a.recordDetail.Update(msg)
    }

// View에서 ScreenRecordDetail 분기:
case ScreenRecordDetail:
    content = a.recordDetail.View()
    footer = RenderFooter(a.width, DetailFooterItems())
```

- [ ] **Step 3: 빌드 및 확인**

```bash
go build -o odoo-tui . && echo "빌드 성공"
```

- [ ] **Step 4: 커밋**

```bash
git add internal/tui/record_detail.go internal/tui/record_list.go internal/tui/app.go
git commit -m "feat: 레코드 상세 화면 구현 (viewport 스크롤, 필드값 포맷팅)"
```

---

### Task 13: 에러 배너 개선 및 자동 소거

**Files:**
- Modify: `internal/tui/app.go`

- [ ] **Step 1: 에러 자동 소거 구현**

```go
// messages.go에 추가:
type ClearErrorMsg struct{}

// app.go Update에서 ErrorMsg 처리 수정:
case ErrorMsg:
    a.err = msg.Err
    return a, tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
        return ClearErrorMsg{}
    })

case ClearErrorMsg:
    a.err = nil
    return a, nil
```

- [ ] **Step 2: 빌드 및 확인**

```bash
go build -o odoo-tui . && echo "빌드 성공"
```

- [ ] **Step 3: 커밋**

```bash
git add internal/tui/app.go internal/tui/messages.go
git commit -m "feat: 에러 배너 5초 후 자동 소거"
```

---

## Phase 3: 편집 및 설정

### Task 14: 초기 설정 Wizard (huh 기반)

**Files:**
- Create: `internal/config/wizard.go`
- Modify: `cmd/root.go`

- [ ] **Step 1: Wizard 구현**

```go
// internal/config/wizard.go
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"gopkg.in/yaml.v3"
)

// RunWizard - 초기 설정 대화형 wizard 실행
func RunWizard(outputPath string) (*Config, error) {
	var (
		profileName string
		url         string
		db          string
		authMethod  string
		login       string
		password    string
		apiKey      string
		theme       string
	)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("프로필 이름").
				Description("이 연결 설정의 이름을 지정하세요").
				Placeholder("예: my-production").
				Value(&profileName),
			huh.NewInput().
				Title("Odoo URL").
				Description("Odoo 서버 주소").
				Placeholder("https://mycompany.odoo.com").
				Value(&url),
			huh.NewInput().
				Title("데이터베이스 이름").
				Placeholder("mycompany").
				Value(&db),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("인증 방식").
				Options(
					huh.NewOption("API Key (권장)", "apikey"),
					huh.NewOption("비밀번호", "password"),
				).
				Value(&authMethod),
			huh.NewInput().
				Title("로그인 (이메일)").
				Placeholder("admin@mycompany.com").
				Value(&login),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("API Key").
				Description("Odoo > 설정 > API Keys에서 생성").
				EchoMode(huh.EchoModePassword).
				Value(&apiKey),
		).WithHideFunc(func() bool { return authMethod != "apikey" }),
		huh.NewGroup(
			huh.NewInput().
				Title("비밀번호").
				EchoMode(huh.EchoModePassword).
				Value(&password),
		).WithHideFunc(func() bool { return authMethod != "password" }),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("테마").
				Options(
					huh.NewOption("다크", "dark"),
					huh.NewOption("라이트", "light"),
				).
				Value(&theme),
		),
	)

	if err := form.Run(); err != nil {
		return nil, fmt.Errorf("설정 wizard 취소: %w", err)
	}

	cfg := &Config{
		Profiles: []Profile{
			{
				Name: profileName,
				URL:  url,
				DB:   db,
				Auth: AuthConfig{
					Method:   authMethod,
					Login:    login,
					APIKey:   apiKey,
					Password: password,
				},
				Lang: "ko_KR",
				TZ:   "Asia/Seoul",
			},
		},
		ActiveProfile: profileName,
		UI: UIConfig{
			Theme:      theme,
			PageSize:   20,
			DateFormat:  "2006-01-02",
		},
	}

	// 파일 저장
	if err := SaveConfig(cfg, outputPath); err != nil {
		return nil, err
	}

	return cfg, nil
}

// SaveConfig - 설정을 YAML 파일로 저장
func SaveConfig(cfg *Config, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("디렉토리 생성 실패: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("YAML 직렬화 실패: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("파일 저장 실패: %w", err)
	}

	return nil
}
```

- [ ] **Step 2: root command에서 wizard 호출**

```go
// cmd/root.go의 loadConfig 수정:
func loadConfig() error {
	path := cfgFile
	if path == "" {
		path = config.DefaultConfigPath()
	}

	if !config.Exists(path) {
		fmt.Println("설정 파일이 없습니다. 초기 설정을 시작합니다...")
		cfg, err := config.RunWizard(path)
		if err != nil {
			return err
		}
		appConfig = cfg
		fmt.Printf("설정이 저장되었습니다: %s\n", path)
		return nil
	}

	cfg, err := config.LoadFromFile(path)
	if err != nil {
		return err
	}

	if profileName != "" {
		cfg.ActiveProfile = profileName
	}

	appConfig = cfg
	return nil
}
```

- [ ] **Step 3: 의존성 설치 및 빌드**

```bash
go get github.com/charmbracelet/huh
go mod tidy
go build -o odoo-tui .
```

- [ ] **Step 4: 커밋**

```bash
git add internal/config/wizard.go cmd/root.go
git commit -m "feat: 초기 설정 wizard 구현 (huh 기반 대화형 폼)"
```

---

### Task 15: 레코드 편집/생성 화면

**Files:**
- Create: `internal/tui/record_edit.go`
- Modify: `internal/tui/app.go`

- [ ] **Step 1: RecordEditScreen 구현**

```go
// internal/tui/record_edit.go
package tui

import (
	"fmt"
	"strconv"
	"strings"

	"odoo-tui/internal/config"
	"odoo-tui/internal/odoo"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RecordSavedMsg - 레코드 저장 완료
type RecordSavedMsg struct {
	ID    int
	Model string
}

// editField - 편집 가능한 필드
type editField struct {
	name      string
	label     string
	fieldType string
	input     textinput.Model
	value     string
}

// RecordEditScreen - 레코드 편집/생성 화면
type RecordEditScreen struct {
	client   *odoo.OdooClient
	config   *config.Config
	model    string
	recordID int // 0이면 생성 모드
	fields   []editField
	cursor   int
	loading  bool
	saving   bool
	err      error

	spinner spinner.Model
	width   int
	height  int
}

func NewRecordEditScreen(client *odoo.OdooClient, cfg *config.Config, model string, recordID int, fieldDefs map[string]odoo.FieldDef, record map[string]interface{}) *RecordEditScreen {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	// 편집 가능한 필드만 추출
	var fields []editField
	editableFields := odoo.FieldsForModel(model)

	for _, fname := range editableFields {
		fd, ok := fieldDefs[fname]
		if !ok || fd.Readonly {
			continue
		}

		ti := textinput.New()
		ti.Placeholder = fd.String
		ti.CharLimit = 256

		var currentVal string
		if record != nil {
			currentVal = formatDetailValue(record[fname])
			if currentVal == "-" {
				currentVal = ""
			}
		}
		ti.SetValue(currentVal)

		fields = append(fields, editField{
			name:      fname,
			label:     fd.String,
			fieldType: fd.Type,
			input:     ti,
			value:     currentVal,
		})
	}

	if len(fields) > 0 {
		fields[0].input.Focus()
	}

	return &RecordEditScreen{
		client:   client,
		config:   cfg,
		model:    model,
		recordID: recordID,
		fields:   fields,
		spinner:  s,
	}
}

func (r *RecordEditScreen) SetSize(width, height int) {
	r.width = width
	r.height = height
}

func (r *RecordEditScreen) Init() tea.Cmd {
	if len(r.fields) > 0 {
		return textinput.Blink
	}
	return nil
}

func (r *RecordEditScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return func() tea.Msg {
				return SwitchScreenMsg{Screen: ScreenRecordList, Model: r.model}
			}
		case "tab", "down":
			r.fields[r.cursor].input.Blur()
			r.cursor = (r.cursor + 1) % len(r.fields)
			r.fields[r.cursor].input.Focus()
			return textinput.Blink
		case "shift+tab", "up":
			r.fields[r.cursor].input.Blur()
			r.cursor = (r.cursor - 1 + len(r.fields)) % len(r.fields)
			r.fields[r.cursor].input.Focus()
			return textinput.Blink
		case "ctrl+s":
			return r.save()
		}

	case RecordSavedMsg:
		r.saving = false
		return func() tea.Msg {
			return SwitchScreenMsg{Screen: ScreenRecordList, Model: r.model}
		}

	case ErrorMsg:
		r.err = msg.Err
		r.saving = false
		return nil

	case spinner.TickMsg:
		if r.saving {
			var cmd tea.Cmd
			r.spinner, cmd = r.spinner.Update(msg)
			return cmd
		}
	}

	// 현재 필드 입력 업데이트
	if r.cursor < len(r.fields) {
		var cmd tea.Cmd
		r.fields[r.cursor].input, cmd = r.fields[r.cursor].input.Update(msg)
		return cmd
	}

	return nil
}

func (r *RecordEditScreen) save() tea.Cmd {
	r.saving = true
	return tea.Batch(r.spinner.Tick, func() tea.Msg {
		values := make(map[string]interface{})
		for _, f := range r.fields {
			val := f.input.Value()
			if val == "" {
				continue
			}
			switch f.fieldType {
			case "integer":
				if n, err := strconv.Atoi(val); err == nil {
					values[f.name] = n
				}
			case "float", "monetary":
				if n, err := strconv.ParseFloat(val, 64); err == nil {
					values[f.name] = n
				}
			case "boolean":
				values[f.name] = strings.ToLower(val) == "true" || val == "1"
			default:
				values[f.name] = val
			}
		}

		if r.recordID > 0 {
			if err := r.client.Write(r.model, []int{r.recordID}, values); err != nil {
				return ErrorMsg{Err: err}
			}
			return RecordSavedMsg{ID: r.recordID, Model: r.model}
		}

		id, err := r.client.Create(r.model, values)
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return RecordSavedMsg{ID: id, Model: r.model}
	})
}

func (r *RecordEditScreen) View() string {
	var b strings.Builder

	mode := "편집"
	if r.recordID == 0 {
		mode = "생성"
	}
	title := TitleStyle.Render(fmt.Sprintf("  %s %s #%d", r.model, mode, r.recordID))
	b.WriteString(title + "\n\n")

	if r.saving {
		b.WriteString(fmt.Sprintf("  %s 저장 중...\n", r.spinner.View()))
		return b.String()
	}

	if r.err != nil {
		b.WriteString(ErrorStyle.Render("  ⚠ "+r.err.Error()) + "\n\n")
	}

	labelStyle := lipgloss.NewStyle().Width(20).Foreground(ColorSecondary)
	activeLabel := labelStyle.Copy().Bold(true).Foreground(ColorPrimary)

	for i, f := range r.fields {
		ls := labelStyle
		if i == r.cursor {
			ls = activeLabel
			b.WriteString("▸ ")
		} else {
			b.WriteString("  ")
		}
		b.WriteString(ls.Render(f.label) + " " + f.input.View() + "\n")
	}

	b.WriteString("\n  " + FooterDescStyle.Render("Tab: 다음 필드  Ctrl+S: 저장  Esc: 취소"))

	return b.String()
}
```

- [ ] **Step 2: App에 편집 화면 연동**

`app.go`에서 `e` 키(상세 화면), `c` 키(리스트 화면)로 편집/생성 화면 전환. `RecordEditScreen` 생성 시 `FieldsGet` 호출이 필요하므로, 상세 화면에서 이미 로드한 필드 메타데이터를 전달하거나, 편집 화면 Init에서 별도 로드.

```go
// App 구조체에 추가:
recordEdit *RecordEditScreen
fieldDefs  map[string]odoo.FieldDef // 현재 모델의 필드 메타데이터 캐시
```

- [ ] **Step 3: 빌드 및 확인**

```bash
go mod tidy
go build -o odoo-tui .
```

- [ ] **Step 4: 커밋**

```bash
git add internal/tui/record_edit.go internal/tui/app.go
git commit -m "feat: 레코드 편집/생성 화면 구현 (동적 폼, 타입별 입력)"
```

---

### Task 16: API Key 암호화 저장

**Files:**
- Create: `internal/config/crypto.go`
- Test: `internal/config/crypto_test.go`

- [ ] **Step 1: 테스트 작성**

```go
// internal/config/crypto_test.go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	tmpDir := t.TempDir()
	keyPath := filepath.Join(tmpDir, ".key")

	key, err := getOrCreateKey(keyPath)
	if err != nil {
		t.Fatalf("키 생성 실패: %v", err)
	}
	if len(key) != 32 {
		t.Errorf("키 길이 = %d, want 32", len(key))
	}

	plaintext := "my-super-secret-api-key-12345"
	encrypted, err := encrypt(key, plaintext)
	if err != nil {
		t.Fatalf("암호화 실패: %v", err)
	}
	if encrypted == plaintext {
		t.Error("암호화된 값이 원문과 같으면 안됨")
	}

	decrypted, err := decrypt(key, encrypted)
	if err != nil {
		t.Fatalf("복호화 실패: %v", err)
	}
	if decrypted != plaintext {
		t.Errorf("복호화 결과 = %q, want %q", decrypted, plaintext)
	}

	// 키 파일에서 다시 로드해도 동일한지 확인
	key2, err := getOrCreateKey(keyPath)
	if err != nil {
		t.Fatalf("키 재로드 실패: %v", err)
	}
	decrypted2, err := decrypt(key2, encrypted)
	if err != nil {
		t.Fatalf("재로드된 키로 복호화 실패: %v", err)
	}
	if decrypted2 != plaintext {
		t.Errorf("재로드 복호화 결과 = %q, want %q", decrypted2, plaintext)
	}
}

func TestIsEncrypted(t *testing.T) {
	tests := []struct {
		val  string
		want bool
	}{
		{"enc:AES256:abc123", true},
		{"plain-text-key", false},
		{"enc:", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsEncrypted(tt.val); got != tt.want {
			t.Errorf("IsEncrypted(%q) = %v, want %v", tt.val, got, tt.want)
		}
	}
}
```

- [ ] **Step 2: 암호화 구현**

```go
// internal/config/crypto.go
package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const encryptedPrefix = "enc:AES256:"

// IsEncrypted - 값이 암호화되어 있는지 확인
func IsEncrypted(val string) bool {
	return strings.HasPrefix(val, encryptedPrefix) && len(val) > len(encryptedPrefix)
}

// getOrCreateKey - 암호화 키 파일에서 읽거나 새로 생성
func getOrCreateKey(keyPath string) ([]byte, error) {
	if data, err := os.ReadFile(keyPath); err == nil && len(data) == 32 {
		return data, nil
	}

	key := make([]byte, 32) // AES-256
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("랜덤 키 생성 실패: %w", err)
	}

	dir := filepath.Dir(keyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(keyPath, key, 0600); err != nil {
		return nil, fmt.Errorf("키 파일 저장 실패: %w", err)
	}

	return key, nil
}

// encrypt - AES-256-GCM 암호화
func encrypt(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt - AES-256-GCM 복호화
func decrypt(key []byte, encoded string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("암호문이 너무 짧음")
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// DefaultKeyPath - 기본 키 파일 경로
func DefaultKeyPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "odoo-tui", ".key")
}

// EncryptValue - 값을 암호화하여 "enc:AES256:..." 형태로 반환
func EncryptValue(value string) (string, error) {
	key, err := getOrCreateKey(DefaultKeyPath())
	if err != nil {
		return "", err
	}
	encrypted, err := encrypt(key, value)
	if err != nil {
		return "", err
	}
	return encryptedPrefix + encrypted, nil
}

// DecryptValue - "enc:AES256:..." 형태의 값을 복호화
func DecryptValue(value string) (string, error) {
	if !IsEncrypted(value) {
		return value, nil // 암호화되지 않은 값은 그대로 반환
	}
	encoded := strings.TrimPrefix(value, encryptedPrefix)
	key, err := getOrCreateKey(DefaultKeyPath())
	if err != nil {
		return "", err
	}
	return decrypt(key, encoded)
}
```

- [ ] **Step 3: 테스트 실행**

```bash
go test ./internal/config/ -v -run "TestEncrypt|TestIsEncrypted"
```

Expected: 모든 테스트 PASS

- [ ] **Step 4: 커밋**

```bash
git add internal/config/crypto.go internal/config/crypto_test.go
git commit -m "feat: API Key AES-256-GCM 암호화/복호화 구현"
```

---

## Phase 4: 편의 기능

### Task 17: CSV 출력 모드

**Files:**
- Create: `internal/output/csv.go`
- Modify: `cmd/query.go`

- [ ] **Step 1: CSV 출력 구현**

```go
// internal/output/csv.go
package output

import (
	"encoding/csv"
	"fmt"
	"io"
)

// WriteCSV - 레코드를 CSV 형태로 출력
func WriteCSV(w io.Writer, records []map[string]interface{}, fields []string) error {
	if len(records) == 0 {
		return nil
	}

	if len(fields) == 0 {
		for k := range records[0] {
			fields = append(fields, k)
		}
	}

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// 헤더
	if err := writer.Write(fields); err != nil {
		return fmt.Errorf("CSV 헤더 쓰기 실패: %w", err)
	}

	// 데이터
	for _, rec := range records {
		row := make([]string, len(fields))
		for i, f := range fields {
			row[i] = formatCSVValue(rec[f])
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("CSV 행 쓰기 실패: %w", err)
		}
	}

	return nil
}

func formatCSVValue(v interface{}) string {
	if v == nil || v == false {
		return ""
	}
	switch val := v.(type) {
	case []interface{}:
		if len(val) == 2 {
			return fmt.Sprintf("%v", val[1])
		}
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	}
	return fmt.Sprintf("%v", v)
}
```

- [ ] **Step 2: query.go에서 CSV 분기 구현**

```go
// cmd/query.go의 switch queryOutput에서:
case "csv":
    return output.WriteCSV(os.Stdout, records, fields)
```

- [ ] **Step 3: 빌드 확인**

```bash
go build -o odoo-tui .
```

- [ ] **Step 4: 커밋**

```bash
git add internal/output/csv.go cmd/query.go
git commit -m "feat: CSV 출력 모드 구현"
```

---

### Task 18: 프로필 전환 (Ctrl+P)

**Files:**
- Modify: `internal/tui/app.go`

- [ ] **Step 1: 프로필 전환 오버레이 구현**

`App.Update`에서 `ctrl+p` 키를 받으면, 설정 파일의 프로필 목록을 표시하는 간단한 오버레이를 띄움. 프로필 선택 시 클라이언트 재인증 후 화면 갱신.

```go
// app.go에 추가:
type profileSwitchState struct {
	active  bool
	items   []string
	cursor  int
}

// App 구조체에 추가:
profileSwitch profileSwitchState

// Update에서 ctrl+p 처리:
case "ctrl+p":
    var items []string
    for _, p := range a.config.Profiles {
        items = append(items, p.Name)
    }
    a.profileSwitch = profileSwitchState{active: true, items: items}
    return a, nil
```

프로필 전환 시 `authenticateClient`를 다시 호출하고 현재 화면을 새로고침.

- [ ] **Step 2: 빌드 확인**

```bash
go build -o odoo-tui .
```

- [ ] **Step 3: 커밋**

```bash
git add internal/tui/app.go
git commit -m "feat: Ctrl+P 프로필 전환 구현"
```

---

### Task 19: many2one 필드 드릴다운

**Files:**
- Modify: `internal/tui/record_detail.go`

- [ ] **Step 1: 상세 화면에서 many2one 필드 선택 시 해당 레코드로 이동**

`RecordDetailScreen`에서 필드 목록을 탐색 가능하게 만들고, many2one 필드에서 Enter를 누르면 해당 관련 모델의 레코드 상세 화면으로 전환.

```go
// record_detail.go에 추가:
// 필드별 커서 이동과 Enter 키 처리
// many2one 필드인 경우: [id, "name"] 형태 → 해당 모델의 id로 상세 화면 전환
case "enter":
    if currentField is many2one && has relation model:
        return SwitchScreenMsg{Screen: ScreenRecordDetail, Model: relation, ID: relatedID}
```

- [ ] **Step 2: 빌드 확인**

```bash
go build -o odoo-tui .
```

- [ ] **Step 3: 커밋**

```bash
git add internal/tui/record_detail.go
git commit -m "feat: many2one 필드 드릴다운 (Enter로 연관 레코드 이동)"
```

---

### Task 20: 최종 통합 테스트 및 정리

**Files:**
- 전체 프로젝트

- [ ] **Step 1: 전체 테스트 실행**

```bash
go test ./... -v
```

Expected: 모든 테스트 PASS

- [ ] **Step 2: 빌드 확인**

```bash
go build -o odoo-tui .
./odoo-tui --help
./odoo-tui query --help
```

- [ ] **Step 3: go vet 및 린트**

```bash
go vet ./...
```

- [ ] **Step 4: 최종 커밋**

```bash
git add .
git commit -m "chore: 최종 정리 및 Phase 4 완료"
```
