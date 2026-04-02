package tui

import "github.com/charmbracelet/bubbles/key"

// KeyMap은 앱 전역 키 바인딩을 정의한다
type KeyMap struct {
	Quit      key.Binding
	Help      key.Binding
	ModelPick key.Binding
	Search    key.Binding
	Filter    key.Binding
	Create    key.Binding
	Refresh   key.Binding
	Back      key.Binding
	Enter     key.Binding
	NextPage  key.Binding
	PrevPage  key.Binding
}

// DefaultKeyMap은 기본 키 바인딩을 정의한다
var DefaultKeyMap = KeyMap{
	Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "종료")),
	Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "도움말")),
	ModelPick: key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "모델 선택")),
	Search:    key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "검색")),
	Filter:    key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "필터")),
	Create:    key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "생성")),
	Refresh:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "새로고침")),
	Back:      key.NewBinding(key.WithKeys("esc", "backspace"), key.WithHelp("esc", "뒤로")),
	Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "선택")),
	NextPage:  key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→", "다음 페이지")),
	PrevPage:  key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←", "이전 페이지")),
}
