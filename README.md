# odoo-tui

A terminal UI tool for browsing Odoo data directly from the command line.

**[한국어](#한국어)** | **[English](#english)**

---

## 한국어

### 소개

`odoo-tui`는 Odoo 백엔드를 터미널에서 직접 조회할 수 있는 TUI(Terminal User Interface) 도구입니다. 브라우저를 떠나지 않고 데이터 조회, 레코드 탐색, 모델 간 드릴다운을 수행할 수 있습니다.

### 주요 기능

- **대화형 TUI 모드** - 모델 선택, 레코드 리스트, 상세 보기
- **모델 검색** - `:`로 서버의 모든 모델을 ilike 검색하여 선택
- **원샷 쿼리 모드** - `table` / `json` / `csv` 형식으로 stdout 출력
- **필드 선택기** - 보고 싶은 필드를 직접 선택하고 순서를 조정 (모델별 저장)
- **가로 컬럼 스크롤** - 필드가 많아도 Tab 키로 좌우 스크롤
- **many2one 드릴다운** - 관련 레코드로 Enter 키 한 번에 이동
- **프로필 전환** - Ctrl+P로 여러 Odoo 인스턴스 간 전환
- **초기 설정 위자드** - 처음 실행 시 대화형 폼으로 설정 자동 생성
- **API Key 암호화** - AES-256-GCM으로 로컬 저장

### 지원 환경

| 항목 | 요구사항 |
|------|----------|
| OS | macOS (Apple Silicon / Intel), Linux |
| Odoo | 18.0+, saas~19.x (JSON-2 API) |
| 인증 | API Key (Bearer 토큰, 권장), Password |
| Go | 1.22+ |

### 설치

```bash
git clone https://github.com/yourname/odoo-tui.git
cd odoo-tui
go build -o odoo-tui .
```

### 설정

설정 파일: `~/.config/odoo-tui/config.yaml`

처음 실행하면 대화형 위자드가 자동으로 설정 파일을 생성합니다.

```yaml
profiles:
  - name: my-production
    url: https://mycompany.odoo.com
    db: mycompany
    auth:
      method: apikey
      login: admin@mycompany.com
      apikey: "your-api-key-here"
    default_model: crm.lead
    lang: ko_KR
    tz: Asia/Seoul

active_profile: my-production

ui:
  theme: dark
  page_size: 20
  date_format: "2006-01-02"
```

### 사용법

```bash
# 대화형 TUI 모드 (기본)
odoo-tui

# 특정 프로필로 실행
odoo-tui --profile my-production

# Odoo URL에서 모델 자동 판별
odoo-tui --url "https://mycompany.odoo.com/odoo/crm"

# 원샷 쿼리 모드
odoo-tui query --model crm.lead --output table
odoo-tui query --model res.partner --fields name,email,phone --limit 50 --output json
odoo-tui query --model sale.order --domain "[['state','=','sale']]" --output csv
```

### 키보드 단축키

#### 레코드 리스트

| 키 | 동작 |
|---|---|
| `m` | 모델 선택 |
| `:` | 모델 검색 (서버에서 ilike 검색) |
| `/` | 인라인 검색 |
| `f` | 필드 선택기 |
| `r` | 새로고침 |
| `Enter` | 레코드 상세 보기 |
| `←` `→` | 이전/다음 페이지 |
| `Tab` `Shift+Tab` | 컬럼 좌우 스크롤 |
| `Ctrl+P` | 프로필 전환 |
| `q` | 종료 |

#### 레코드 상세

| 키 | 동작 |
|---|---|
| `↑` `↓` / `j` `k` | 필드 이동 |
| `Enter` | many2one 드릴다운 |
| `PgUp` `PgDn` | 페이지 단위 이동 |
| `Home` `End` | 처음/끝으로 |
| `b` / `Esc` | 리스트로 돌아가기 |

#### 필드 선택기 (`f` 키)

| 키 | 동작 |
|---|---|
| `Space` | 필드 선택/해제 토글 |
| `Ctrl+↑` `Ctrl+↓` | 필드 순서 이동 |
| `PgUp` `PgDn` | 페이지 단위 이동 |
| `a` / `n` | 전체 선택 / 전체 해제 |
| `Enter` | 적용 |
| `Esc` | 취소 |

### 프로젝트 구조

```
odoo-tui/
├── main.go                      # 엔트리포인트
├── cmd/
│   ├── root.go                  # CLI 루트 커맨드, 설정 로드
│   ├── tui.go                   # TUI 모드 실행
│   └── query.go                 # 원샷 쿼리 모드
├── internal/
│   ├── odoo/
│   │   ├── client.go            # HTTP 클라이언트, JSON-2 / JSON-RPC
│   │   ├── auth.go              # Bearer / Password 인증
│   │   ├── methods.go           # SearchRead, FieldsGet, Read 등
│   │   ├── rpc.go               # JSON-RPC 타입 정의
│   │   ├── models.go            # FieldDef, 모델별 기본 필드
│   │   └── urlmap.go            # URL path -> 모델 매핑
│   ├── config/
│   │   ├── config.go            # YAML 설정 로드
│   │   ├── profile.go           # Profile 구조체
│   │   ├── crypto.go            # AES-256-GCM 암호화
│   │   └── wizard.go            # 초기 설정 위자드
│   ├── tui/
│   │   ├── app.go               # BubbleTea 루트 모델
│   │   ├── record_list.go       # 레코드 리스트 (가로 스크롤)
│   │   ├── record_detail.go     # 레코드 상세 (드릴다운)
│   │   ├── model_picker.go      # 모델 선택 (주요 모델 목록)
│   │   ├── model_search.go      # 모델 검색 오버레이 (서버 조회)
│   │   ├── field_picker.go      # 필드 선택 팝업
│   │   ├── field_prefs.go       # 필드 선택 저장
│   │   ├── styles.go            # 색상/스타일 정의
│   │   ├── header.go            # 그라디언트 헤더
│   │   ├── footer.go            # 키 힌트 푸터
│   │   ├── keys.go              # 키맵 정의
│   │   └── messages.go          # tea.Msg 타입
│   └── output/
│       ├── table.go             # 테이블 출력
│       ├── json.go              # JSON 출력
│       └── csv.go               # CSV 출력
```

### 기술 스택

- [BubbleTea](https://github.com/charmbracelet/bubbletea) - TUI 프레임워크
- [Bubbles](https://github.com/charmbracelet/bubbles) - UI 컴포넌트 (table, list, spinner)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - 스타일/레이아웃
- [Huh](https://github.com/charmbracelet/huh) - 대화형 폼
- [Cobra](https://github.com/spf13/cobra) - CLI 프레임워크
- [YAML v3](https://gopkg.in/yaml.v3) - 설정 파일

### 라이선스

MIT

---

## English

### Introduction

`odoo-tui` is a TUI (Terminal User Interface) tool for browsing Odoo backend data directly from the command line. Query records, explore models, and drill into related data without leaving your terminal.

### Features

- **Interactive TUI mode** - Model picker, record list, detail view
- **Model search** - Search all server models by name with `:` (ilike query)
- **One-shot query mode** - Output as `table` / `json` / `csv` to stdout
- **Field selector** - Pick and reorder visible fields per model (persisted)
- **Horizontal column scroll** - Tab through columns when fields overflow
- **many2one drilldown** - Navigate to related records with Enter
- **Profile switching** - Ctrl+P to switch between Odoo instances
- **Setup wizard** - Interactive form on first run
- **API Key encryption** - AES-256-GCM local storage

### Requirements

| Item | Requirement |
|------|-------------|
| OS | macOS (Apple Silicon / Intel), Linux |
| Odoo | 18.0+, saas~19.x (JSON-2 API) |
| Auth | API Key (Bearer token, recommended), Password |
| Go | 1.22+ |

### Installation

```bash
git clone https://github.com/yourname/odoo-tui.git
cd odoo-tui
go build -o odoo-tui .
```

### Configuration

Config file: `~/.config/odoo-tui/config.yaml`

An interactive wizard creates it on first run.

```yaml
profiles:
  - name: my-production
    url: https://mycompany.odoo.com
    db: mycompany
    auth:
      method: apikey
      login: admin@mycompany.com
      apikey: "your-api-key-here"
    default_model: crm.lead
    lang: ko_KR
    tz: Asia/Seoul

active_profile: my-production

ui:
  theme: dark
  page_size: 20
  date_format: "2006-01-02"
```

### Usage

```bash
# Interactive TUI mode (default)
odoo-tui

# Use a specific profile
odoo-tui --profile my-production

# Auto-detect model from Odoo URL
odoo-tui --url "https://mycompany.odoo.com/odoo/crm"

# One-shot query mode
odoo-tui query --model crm.lead --output table
odoo-tui query --model res.partner --fields name,email,phone --limit 50 --output json
odoo-tui query --model sale.order --domain "[['state','=','sale']]" --output csv
```

### Keyboard Shortcuts

#### Record List

| Key | Action |
|-----|--------|
| `m` | Model picker |
| `:` | Model search (ilike query on server) |
| `/` | Inline search |
| `f` | Field selector |
| `r` | Refresh |
| `Enter` | View record detail |
| `Left` `Right` | Previous/next page |
| `Tab` `Shift+Tab` | Scroll columns left/right |
| `Ctrl+P` | Switch profile |
| `q` | Quit |

#### Record Detail

| Key | Action |
|-----|--------|
| `Up` `Down` / `j` `k` | Navigate fields |
| `Enter` | Drilldown into many2one |
| `PgUp` `PgDn` | Page up/down |
| `Home` `End` | Jump to top/bottom |
| `b` / `Esc` | Back to list |

#### Field Selector (`f` key)

| Key | Action |
|-----|--------|
| `Space` | Toggle field selection |
| `Ctrl+Up` `Ctrl+Down` | Reorder field |
| `PgUp` `PgDn` | Page up/down |
| `a` / `n` | Select all / deselect all |
| `Enter` | Apply |
| `Esc` | Cancel |

### Tech Stack

- [BubbleTea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - UI components (table, list, spinner)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling/layout
- [Huh](https://github.com/charmbracelet/huh) - Interactive forms
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [YAML v3](https://gopkg.in/yaml.v3) - Configuration

### License

MIT
