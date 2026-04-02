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

## 다음 작업
- Task 2: Odoo JSON-RPC 타입 및 요청 빌더 (마무리)
- Task 3: Odoo HTTP 클라이언트 + 인증
- Task 4-10: 각 기능별 구현

## 주의사항
- 모든 주석은 한글로 작성
- 코드의 효율성 관점에서 영문 사용 가능
