# odoo-tui Context

## 프로젝트 개요
Odoo Terminal UI - 터미널에서 Odoo를 조작하는 TUI 도구

## 완료된 작업

### Task 1: 프로젝트 초기화 ✓
- Go 모듈 `odoo-tui` 초기화
- 디렉토리 구조 생성:
  - `cmd/` - Cobra 커맨드
  - `internal/odoo/` - Odoo API 클라이언트
  - `internal/config/` - 설정 관리
  - `internal/tui/screens/` - TUI 화면
  - `internal/output/` - 출력 포맷팅
- `main.go` - 엔트리포인트
- `cmd/root.go` - 루트 커맨드 (Cobra)
- `.gitignore` 설정
- 의존성: github.com/spf13/cobra v1.10.2

### Task 2: Odoo JSON-RPC 타입 및 요청 빌더 ✓
- `internal/odoo/rpc.go` - JSON-RPC 타입 정의:
  - RPCRequest: JSONRPC 2.0 요청 포맷
  - RPCParams: 모델/메서드/파라미터
  - RPCResponse, RPCError: 응답 핸들링
  - buildRPCRequest: ID 자동 생성 (atomic counter)
- `internal/odoo/models.go` - 모델 정의:
  - DefaultFields: 9개 주요 Odoo 모델의 기본 필드
  - FieldsForModel: 모델별 필드 조회
- `internal/odoo/rpc_test.go` - 3개 테스트:
  - RPC 요청 생성 및 JSON 직렬화
  - 성공 응답 파싱
  - 에러 응답 파싱 및 메시지 확인

### Task 5: URL Path → Model 매핑 ✓
- `internal/odoo/urlmap.go` - URL 파싱 및 모델 매핑:
  - pathModelMap: 42개 Odoo 모듈 경로 → 모델명 매핑
  - ModelFromPath(): 경로 세그먼트 → 모델명 변환
  - ModelFromURL(): 전체 URL → 모델명 변환
- `internal/odoo/urlmap_test.go` - 16개 테스트 케이스:
  - 기본 CRM, 디버그 플래그, 다양한 모듈 경로 테스트
  - 오류 처리: 알 수 없는 경로, 빈 경로, 잘못된 URL
  - 모든 테스트 통과

### Task 6: Config 패키지 ✓
- `internal/config/profile.go` - 타입 정의:
  - Profile: Odoo 서버 연결 정보 (이름, URL, DB, 인증)
  - AuthConfig: apikey/password 인증 방식 지원
  - UIConfig: 테마, 페이지 크기, 날짜 형식
- `internal/config/config.go` - 설정 관리:
  - Config 구조: 프로필 목록, 활성 프로필, UI 설정 통합
  - LoadFromFile(): YAML 읽기 + 기본값 자동 적용
  - GetActiveProfile()/GetProfile(): 프로필 조회
  - DefaultConfigPath(): ~/.config/odoo-tui/config.yaml
- `internal/config/config_test.go` - 4개 테스트 통과:
  - YAML 파일 로드, 프로필 조회, 에러 처리, 기본값 적용

### Task 7: Cobra Root Command + 플래그 통합 ✓
- `cmd/root.go` 전체 교체:
  - PersistentPreRunE: 설정 자동 로드 (help/completion 제외)
  - --config, --profile 전역 플래그 추가
  - loadConfig(): 설정 파일 검증 및 로드
  - GetConfig(), MustGetProfile(): 설정 접근 함수
  - 빌드 및 --help 검증 완료

### Task 8: Query 서브커맨드 및 출력 포맷터 ✓
- `cmd/query.go` - Query 서브커맨드:
  - 플래그: --model(필수), --fields, --domain, --limit, --offset, --order, --output
  - 세 가지 출력 형식: table(기본), json, csv(미구현)
  - 기본 필드 자동 적용, 커스텀 필드 쉼표 구분 지원
  - JSON 도메인 파싱 지원
  - authenticateClient(): 인증 방식별 처리 (apikey, password)
- `internal/output/json.go` - JSON 포맷팅:
  - WriteJSON(): 레코드 배열 → JSON 출력 (들여쓰기)
- `internal/output/table.go` - 테이블 포맷팅:
  - WriteTable(): 레코드 배열 → 터미널 테이블
  - formatValue(): 값 서식 (bool→✓/✗, float→정수/소수, 길이제한 40)
  - 자동 컬럼 너비 계산, 헤더 및 구분선
- 빌드 및 query --help 검증 완료

### Task 9 + Task 10: TUI 앱 셸 + 레코드 리스트 화면 ✓
- `internal/tui/styles.go` - Lipgloss 색상/스타일 팔레트
- `internal/tui/keys.go` - 전역 키 바인딩 (KeyMap)
- `internal/tui/messages.go` - tea.Msg 타입 (SwitchScreenMsg, RecordsLoadedMsg, ErrorMsg)
- `internal/tui/header.go` - RenderHeader: 프로필/버전/유저/모델 표시
- `internal/tui/footer.go` - RenderFooter: 키 힌트, ListFooterItems/DetailFooterItems
- `internal/tui/record_list.go` - RecordListScreen: 스피너+테이블+인라인검색+페이지네이션
- `internal/tui/app.go` - App (tea.Model): 화면 라우팅, 에러 배너, 크기 조절
- `cmd/tui.go` - tui 서브커맨드 + rootCmd 기본 실행 연결
- 빌드 및 전체 테스트 통과

## 다음 작업
- Phase 2: 모델 선택, 필터, 레코드 상세, CRUD 등

## 주요 의존성
- github.com/spf13/cobra v1.10.2 - CLI 프레임워크
- gopkg.in/yaml.v3 v3.0.1 - YAML 파싱
- github.com/charmbracelet/bubbletea v1.3.10 - TUI 프레임워크
- github.com/charmbracelet/bubbles v1.0.0 - TUI 컴포넌트 (table, spinner, textinput)
- github.com/charmbracelet/lipgloss v1.1.0 - 스타일링

## 주의사항
- 모든 주석은 한글로 작성
- 코드의 효율성 관점에서 영문 사용 가능
- 설정 파일 경로: ~/.config/odoo-tui/config.yaml
