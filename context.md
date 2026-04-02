# odoo-tui 프로젝트 컨텍스트

## 프로젝트 상태: Phase 1~4 전체 구현 완료 (2026-04-02)

## 기술 스택
- Go 1.22+, 모듈명: `odoo-tui`, 총 ~3,500줄
- BubbleTea v1 (github.com/charmbracelet/bubbletea) - TUI 프레임워크
- Bubbles v1 (table, list, spinner, textinput, viewport) - UI 컴포넌트
- Lipgloss v1 - 스타일링
- Huh v1 - 설정 wizard 폼
- Cobra v1 - CLI 프레임워크
- gopkg.in/yaml.v3 - 설정 파일

## 아키텍처 결정사항
- Odoo JSON-RPC v2 통신 (net/http 표준 라이브러리)
- Odoo 19 search_read 응답 {records, length} + Odoo 16/17 배열 응답 둘 다 지원
- API Key 인증: Basic Auth 헤더 + /web/session/authenticate
- 설정 파일: ~/.config/odoo-tui/config.yaml (YAML)
- 암호화 키: ~/.config/odoo-tui/.key (AES-256-GCM)
- TUI 화면 전환: SwitchScreenMsg 패턴으로 App이 화면 생명주기 관리

## 구현된 기능
- 대화형 TUI 모드 (기본 실행)
- 원샷 쿼리 모드 (table/json/csv 출력)
- 모델 선택 (fuzzy search)
- 레코드 리스트 (페이지네이션, 인라인 검색)
- 레코드 상세 (커서 탐색, many2one 드릴다운)
- 레코드 편집/생성 (동적 폼)
- 초기 설정 wizard
- API Key 암호화 저장
- 프로필 전환 (Ctrl+P)
- 에러 배너 5초 자동 소거
- URL → 모델 자동 판별 (--url 플래그)

## 주의사항
- record_detail.go: viewport 대신 수동 커서+오프셋 방식 사용 (many2one 드릴다운 위해)
- record_edit.go: FieldsGet 없이 guessFieldType 휴리스틱으로 타입 추론
- auth.go: Odoo가 인증 실패 시 result: false 반환 → bool 먼저 체크 필요
