PRD: Odoo Terminal CLI (odoo-tui)
1. 개요 (Overview)
1.1 프로젝트 목적
Odoo 백엔드를 macOS 터미널에서 직접 조작할 수 있는 TUI(Terminal User Interface) CLI 도구를 Go + Charmbracelet 스택으로 구현한다. 브라우저에서 Odoo를 사용하는 개발자/관리자가 터미널을 이탈하지 않고 데이터 조회, 레코드 탐색, 빠른 CRUD 작업을 수행할 수 있게 한다.
1.2 타겟 환경

OS: macOS (Apple Silicon / Intel) 우선, Linux 지원
Odoo 버전: Odoo 16, 17, 18, saas~19.x (JSON-RPC v2 기반)
Go 버전: 1.22 이상
배포 형태: 단일 바이너리 (odoo-tui)

1.3 핵심 제약 사항

브라우저와 직접 통신하지 않는다 (별도 프로세스이므로)
현재 브라우저에서 보고 있는 화면의 모델은 URL path → model 매핑 테이블 또는 CLI 인자로 전달받는다
인증은 Odoo API Key 또는 username/password 방식을 지원한다
모든 통신은 Odoo 공개 JSON-RPC API(/web/dataset/call_kw, /web/session/authenticate 등)를 사용한다


2. 기술 스택 (Tech Stack)
역할라이브러리용도TUI 프레임워크github.com/charmbracelet/bubbletea전체 TUI 이벤트 루프스타일/레이아웃github.com/charmbracelet/lipgloss색상, 테두리, 패딩UI 컴포넌트github.com/charmbracelet/bubblestable, list, textinput, spinner, viewport폼 입력github.com/charmbracelet/huh설정 wizard, 검색 필터 폼HTTP 클라이언트net/http (표준 라이브러리)JSON-RPC 통신설정 파일github.com/spf13/viperYAML 설정 파일 관리CLI 인자 파싱github.com/spf13/cobra서브커맨드 및 플래그 처리JSONencoding/json (표준 라이브러리)요청/응답 직렬화설정 암호화golang.org/x/cryptoAPI Key 로컬 저장 시 암호화

3. 설정 파일 스펙
3.1 파일 위치
~/.config/odoo-tui/config.yaml
3.2 파일 구조
yaml# ~/.config/odoo-tui/config.yaml

profiles:
  - name: gnstudio-prod
    url: https://gnstudio001.odoo.com
    db: gnstudio001
    auth:
      method: apikey          # "apikey" | "password"
      login: kcyang@gnstudioo.com
      apikey: "enc:AES256:..."  # 암호화된 API Key (평문 직접 입력도 허용)
    default_model: crm.lead   # 시작 시 기본으로 로드할 모델 (optional)
    lang: ko_KR
    tz: Asia/Seoul

  - name: local-dev
    url: http://localhost:8069
    db: odoo_dev
    auth:
      method: password
      login: admin
      password: "enc:AES256:..."

active_profile: gnstudio-prod

ui:
  theme: dark                # "dark" | "light"
  page_size: 20              # 한 페이지당 레코드 수
  date_format: "2006-01-02"  # Go time format
3.3 초기 설정 (wizard)
처음 실행 시 ~/.config/odoo-tui/config.yaml이 없으면 Huh 라이브러리 기반 대화형 wizard를 실행하여 설정 파일을 자동 생성한다.

4. URL Path → Model 매핑 테이블
브라우저 URL path를 인자로 받아 모델을 자동 판별한다. 이 테이블은 Odoo ir.actions.act_window 의 path 필드 데이터를 기반으로 하며, config.yaml에 커스텀 매핑 추가를 허용한다.
go// 내장 매핑 (확인된 Odoo 19 기준)
var pathModelMap = map[string]string{
    "crm":                    "crm.lead",
    "contacts":               "res.partner",
    "customers":              "res.partner",
    "calendar":               "calendar.event",
    "employees":              "hr.employee",
    "bills":                  "account.move",
    "customer-invoices":      "account.move",
    "entries":                "account.move",
    "deliveries":             "stock.picking",
    "internal":               "stock.picking",
    "documents":              "documents.document",
    "all-tasks":              "project.task",
    "sales":                  "sale.order",
    "purchase":               "purchase.order",
    // ... 전체 매핑 포함
}
URL에서 path를 추출하는 함수:
go// "https://gnstudio001.odoo.com/odoo/crm?debug=1" → "crm.lead"
func ModelFromURL(rawURL string) (string, error)

5. 실행 모드
5.1 모드 A: 대화형 TUI 모드 (기본)
bashodoo-tui
odoo-tui --profile gnstudio-prod
전체 TUI 화면이 실행된다.
5.2 모드 B: URL 지정 모드
bashodoo-tui --url "https://gnstudio001.odoo.com/odoo/crm?debug=1"
odoo-tui --url "https://gnstudio001.odoo.com/odoo/contacts"
URL에서 모델을 자동 추출하여 해당 모델의 레코드 리스트를 TUI에서 바로 연다.
5.3 모드 C: 원샷 출력 모드 (파이프/스크립트용)
bashodoo-tui query --model crm.lead --fields name,stage_id,expected_revenue --limit 10
odoo-tui query --model crm.lead --domain "[['stage_id.name','=','New']]" --output json
odoo-tui query --model crm.lead --output table
```

TUI 없이 결과를 stdout으로 출력한다 (`--output`: `table` | `json` | `csv`).

---

## 6. TUI 화면 구조

### 6.1 전체 레이아웃
```
┌─────────────────────────────────────────────────────────────┐
│  odoo-tui  │  gnstudio001 (saas~19.2)  │  Mitchell Admin   │  ← Header (lipgloss)
├──────────────┬──────────────────────────────────────────────┤
│              │                                              │
│  [Model Nav] │  [Main Content Area]                        │
│              │                                              │
│  crm.lead    │  ┌─ crm.lead - Pipeline ────────────────┐   │
│  res.partner │  │  25 records  │  Search: [          ]  │   │
│  sale.order  │  ├──────────────────────────────────────┤   │
│  ...         │  │  ID   Name              Stage   Rev  │   │
│              │  │  44   Quote for 35 wi…  New     41K  │   │
│              │  │  43   Modernize old o…  New     99K  │   │
│              │  │  ...                                  │   │
│              │  └──────────────────────────────────────┘   │
├──────────────┴──────────────────────────────────────────────┤
│  [m]odel  [s]earch  [f]ilter  [c]reate  [?]help  [q]uit   │  ← Footer (키 힌트)
└─────────────────────────────────────────────────────────────┘
6.2 화면별 상세 스펙
Screen 1: 모델 선택 화면 (Model Picker)

bubbles/list 컴포넌트 사용
최근 사용 모델 상단 고정 (로컬 히스토리, ~/.config/odoo-tui/history.json)
/ 키로 필터링 (fuzzy search)
선택 시 → 레코드 리스트 화면 전환
표시 데이터: 모델명(기술명), 한글/영문 display name, 레코드 수

Screen 2: 레코드 리스트 화면 (Record List)

bubbles/table 컴포넌트 사용
기본 표시 필드: id, name (또는 display_name), 모델별 주요 필드 3~5개
페이지네이션: page_size 설정값 기준, ← → 키로 이동
인라인 검색: / 키 → 검색어 입력 → name 필드 ilike 검색
정렬: 컬럼 헤더 선택 시 asc/desc 토글
상세 보기: Enter → 레코드 상세 화면 전환
필터: f 키 → 필터 입력 화면 전환
r 키: 새로고침

Screen 3: 레코드 상세 화면 (Record Detail)

bubbles/viewport 컴포넌트 사용 (스크롤 가능)
해당 레코드의 모든 필드를 fields_get 기반으로 자동 렌더링
필드 타입별 포맷:

many2one: [id] display_name 형태로 표시, Enter로 해당 레코드로 이동 가능
date / datetime: 설정된 포맷으로 변환
selection: 레이블 값으로 표시
boolean: ✓ / ✗
text / html: 최대 200자 truncate (전체 보기: v)


e 키: 레코드 편집 화면 전환
ESC / b: 리스트로 복귀

Screen 4: 필터 입력 화면 (Filter / Domain Builder)

huh 라이브러리 기반 폼
입력 항목:

Domain: Odoo domain 문자열 직접 입력 (예: [['stage_id','=',1]])
Fields: 표시할 필드 선택 (체크박스 리스트)
Order By: 정렬 필드 및 방향 선택
Limit: 결과 수 제한


적용 시 → 레코드 리스트 화면으로 복귀하여 결과 갱신

Screen 5: 레코드 편집/생성 화면 (Record Edit / Create)

huh 라이브러리 기반 동적 폼
쓰기 가능한(readonly=False) 필드만 표시
필드 타입별 입력 위젯:

char / text: huh.Input
integer / float: 숫자 검증 포함 huh.Input
boolean: huh.Confirm
selection: huh.Select
many2one: 검색어 입력 → name_search API 호출 → huh.Select 동적 옵션
date: YYYY-MM-DD 형식 입력


저장: write 또는 create 메서드 호출
취소: ESC


7. Odoo JSON-RPC 클라이언트 스펙
7.1 클라이언트 구조체
gotype OdooClient struct {
    BaseURL    string
    DB         string
    UID        int
    SessionID  string
    HTTPClient *http.Client
}
7.2 구현할 메서드
go// 인증
func (c *OdooClient) Authenticate(login, password string) error
func (c *OdooClient) AuthenticateWithAPIKey(apiKey string) error

// 데이터 조회
func (c *OdooClient) SearchRead(model string, domain []interface{}, fields []string, limit, offset int, order string) ([]map[string]interface{}, error)
func (c *OdooClient) Search(model string, domain []interface{}) ([]int, error)
func (c *OdooClient) Read(model string, ids []int, fields []string) ([]map[string]interface{}, error)
func (c *OdooClient) SearchCount(model string, domain []interface{}) (int, error)
func (c *OdooClient) FieldsGet(model string) (map[string]FieldDef, error)
func (c *OdooClient) WebReadGroup(model string, domain []interface{}, groupby []string, aggregates []string) ([]map[string]interface{}, error)
func (c *OdooClient) NameSearch(model string, name string, limit int) ([][]interface{}, error)

// 데이터 변경
func (c *OdooClient) Write(model string, ids []int, values map[string]interface{}) error
func (c *OdooClient) Create(model string, values map[string]interface{}) (int, error)
func (c *OdooClient) Unlink(model string, ids []int) error

// 메타데이터
func (c *OdooClient) GetServerVersion() (string, error)
func (c *OdooClient) ModelFromPath(path string) (string, error)  // URL path → model명
7.3 JSON-RPC 요청 구조 (Odoo 19 기준)
go// /web/dataset/call_kw
type RPCRequest struct {
    JSONRPC string      `json:"jsonrpc"`
    Method  string      `json:"method"`
    ID      int         `json:"id"`
    Params  RPCParams   `json:"params"`
}

type RPCParams struct {
    Model  string        `json:"model"`
    Method string        `json:"method"`
    Args   []interface{} `json:"args"`
    Kwargs interface{}   `json:"kwargs"`
}
```

### 7.4 API Key 인증 방식

Odoo 16+ 에서는 HTTP Basic Auth 헤더로 API Key를 전달한다:
```
Authorization: Basic base64(login:apikey)
또는 /web/session/authenticate endpoint에 password 자리에 API key를 넣어 세션 쿠키를 발급받는다.
7.5 에러 처리

네트워크 오류: 3회 재시도 (exponential backoff)
Odoo 서버 에러: error.data.message 추출하여 TUI 상단 에러 배너로 표시
세션 만료: 자동 재인증 후 재시도


8. 모델별 기본 필드 정의
자주 사용하는 모델의 기본 표시 필드를 하드코딩하여 UX를 개선한다 (없으면 display_name + id로 fallback):
govar defaultFields = map[string][]string{
    "crm.lead":       {"name", "partner_id", "stage_id", "user_id", "expected_revenue", "probability", "date_deadline"},
    "res.partner":    {"name", "email", "phone", "city", "country_id", "is_company"},
    "sale.order":     {"name", "partner_id", "state", "amount_total", "date_order", "user_id"},
    "purchase.order": {"name", "partner_id", "state", "amount_total", "date_order", "user_id"},
    "account.move":   {"name", "partner_id", "state", "amount_total", "invoice_date", "journal_id"},
    "stock.picking":  {"name", "partner_id", "state", "scheduled_date", "picking_type_id"},
    "project.task":   {"name", "project_id", "user_ids", "stage_id", "date_deadline", "priority"},
    "hr.employee":    {"name", "job_id", "department_id", "work_email", "work_phone"},
    "product.template": {"name", "list_price", "standard_price", "categ_id", "active"},
}
```

---

## 9. 키보드 단축키 정의

### 글로벌 단축키

| 키 | 동작 |
|---|---|
| `q` / `Ctrl+C` | 종료 |
| `?` | 도움말 오버레이 |
| `Ctrl+P` | 프로필 전환 |
| `m` | 모델 선택 화면으로 이동 |
| `ESC` | 이전 화면으로 복귀 |

### 레코드 리스트 화면

| 키 | 동작 |
|---|---|
| `↑` / `↓` | 행 이동 |
| `Enter` | 레코드 상세 보기 |
| `/` | 인라인 검색 |
| `f` | 필터 화면 열기 |
| `c` | 새 레코드 생성 |
| `r` | 새로고침 |
| `←` / `→` | 이전/다음 페이지 |
| `g` `g` | 첫 페이지 이동 |

### 레코드 상세 화면

| 키 | 동작 |
|---|---|
| `↑` / `↓` | 스크롤 |
| `e` | 편집 모드 |
| `d` | 삭제 (확인 다이얼로그 포함) |
| `v` | 긴 텍스트 전체 보기 |
| `b` | 리스트로 돌아가기 |

---

## 10. 프로젝트 디렉토리 구조
```
odoo-tui/
├── main.go
├── go.mod
├── go.sum
├── cmd/
│   ├── root.go          # cobra root command, 설정 초기화
│   ├── tui.go           # 대화형 TUI 모드 실행
│   └── query.go         # 원샷 출력 모드 (--output table|json|csv)
├── internal/
│   ├── odoo/
│   │   ├── client.go    # OdooClient 구조체 및 HTTP 통신
│   │   ├── auth.go      # 인증 로직 (password / apikey)
│   │   ├── rpc.go       # JSON-RPC 요청/응답 처리
│   │   ├── models.go    # FieldDef, Record 타입 정의
│   │   └── urlmap.go    # URL path → model 매핑
│   ├── config/
│   │   ├── config.go    # viper 기반 설정 로드/저장
│   │   ├── profile.go   # Profile 구조체
│   │   ├── crypto.go    # API Key 암호화/복호화
│   │   └── wizard.go    # 초기 설정 wizard (huh 기반)
│   ├── tui/
│   │   ├── app.go       # bubbletea 루트 Model, Update, View
│   │   ├── styles.go    # lipgloss 스타일 정의 (테마)
│   │   ├── keys.go      # 전역 키맵 정의
│   │   ├── header.go    # 헤더 컴포넌트
│   │   ├── footer.go    # 푸터 (키 힌트) 컴포넌트
│   │   └── screens/
│   │       ├── model_picker.go   # Screen 1: 모델 선택
│   │       ├── record_list.go    # Screen 2: 레코드 리스트
│   │       ├── record_detail.go  # Screen 3: 레코드 상세
│   │       ├── filter.go         # Screen 4: 필터 입력
│   │       └── record_edit.go    # Screen 5: 레코드 편집/생성
│   └── output/
│       ├── table.go     # 터미널 테이블 출력 (원샷 모드)
│       ├── json.go      # JSON 출력
│       └── csv.go       # CSV 출력
└── README.md

11. 구현 우선순위 (Phase)
Phase 1: 기반 구조 (MVP)

config 패키지: YAML 설정 파일 로드, Profile 구조체
odoo/client.go: Authenticate, SearchRead, FieldsGet, SearchCount
odoo/urlmap.go: URL path → model 매핑
cmd/query.go: 원샷 출력 모드 (--model, --fields, --output table|json)
기본 TUI: 레코드 리스트 화면 (페이지네이션, 인라인 검색)

Phase 2: TUI 완성

모델 선택 화면 (fuzzy search)
레코드 상세 화면
필터 입력 화면
헤더/푸터 레이아웃 완성
에러 배너 컴포넌트

Phase 3: 편집 및 설정

레코드 편집/생성 화면 (huh 기반 동적 폼)
초기 설정 wizard
API Key 암호화 저장
테마 (dark/light)
이력 저장 (history.json)

Phase 4: 편의 기능

--url 인자로 브라우저 URL 받아 모델 자동 판별
프로필 전환 (Ctrl+P)
CSV 출력 모드
many2one 필드 드릴다운 (상세 화면에서 Enter로 연관 레코드 이동)


12. 비기능 요구사항

응답 시간: 단일 search_read 호출은 3초 이내 완료를 기준으로 함. 로딩 중에는 bubbles/spinner 표시
터미널 크기 대응: tea.WindowSizeMsg 이벤트로 동적 리사이즈 처리. 최소 터미널 크기: 80x24
색상 지원: 256색 이상 터미널 기준. 색상 미지원 시 스타일 graceful fallback
동시성: HTTP 요청은 고루틴으로 비동기 처리, 결과는 tea.Cmd로 TUI에 전달
보안: API Key 및 Password는 메모리 내에서만 평문 사용, 설정 파일에는 AES-256-GCM 암호화 저장. 암호화 키는 macOS Keychain 또는 ~/.config/odoo-tui/.key 파일에 저장


13. 주요 참고 사항 (Claude Code를 위한 컨텍스트)

Odoo 버전: 현재 타겟 인스턴스는 saas~19.2+e 이며, read_group 메서드가 제거되고 web_read_group으로 대체됨. web_read_group의 kwargs는 domain, groupby, aggregates 를 사용함
API 엔드포인트: /web/dataset/call_kw (메서드 호출), /web/session/authenticate (인증), /web/session/get_session_info (세션 확인)
인증 후 세션: authenticate 응답의 uid를 저장하고, 이후 모든 요청의 쿠키(session_id)를 유지해야 함
필드 타입 목록: many2one, many2many, one2many, char, text, integer, float, boolean, date, datetime, selection, html, binary
many2one 응답 형식: [id, "display_name"] 형태의 배열로 반환됨
도메인 문법: [['field', 'operator', value], ...] 형태의 리스트. 논리 연산자는 '&', '|', '!'를 리스트 앞에 prefix로 사용