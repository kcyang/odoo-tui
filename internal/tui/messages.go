package tui

// Screen은 현재 표시되는 화면 유형을 나타낸다
type Screen int

const (
	ScreenModelPicker Screen = iota
	ScreenRecordList
	ScreenRecordDetail
	ScreenFilter
	// ScreenRecordEdit  // TODO: 편집/생성 기능 추가 시 활성화
)

// SwitchScreenMsg는 화면 전환 메시지다
type SwitchScreenMsg struct {
	Screen Screen
	Model  string
	ID     int
}

// RecordsLoadedMsg는 레코드 로딩 완료 메시지다
type RecordsLoadedMsg struct {
	Records []map[string]interface{}
	Total   int
	Model   string
	Fields  []string
}

// ErrorMsg는 에러 발생 메시지다
type ErrorMsg struct {
	Err error
}

// Error는 에러 메시지 문자열을 반환한다
func (e ErrorMsg) Error() string { return e.Err.Error() }

// StatusMsg는 상태 표시 메시지다
type StatusMsg string

// ClearErrorMsg - 에러 자동 소거 메시지
type ClearErrorMsg struct{}

// TODO: 편집/생성 기능 추가 시 활성화
// type RecordSavedMsg struct {
// 	ID    int
// 	Model string
// }
