package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// FieldPrefs는 모델별 필드 선택 상태를 관리한다.
// ~/.config/odoo-tui/field_prefs.json 에 저장된다.
type FieldPrefs struct {
	// 모델명 → 선택된 필드 목록
	Models map[string][]string `json:"models"`
}

// fieldPrefsPath는 필드 설정 파일 경로를 반환한다
func fieldPrefsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "odoo-tui", "field_prefs.json")
}

// LoadFieldPrefs는 저장된 필드 선택 상태를 로드한다
func LoadFieldPrefs() *FieldPrefs {
	fp := &FieldPrefs{Models: make(map[string][]string)}
	data, err := os.ReadFile(fieldPrefsPath())
	if err != nil {
		return fp
	}
	json.Unmarshal(data, fp)
	if fp.Models == nil {
		fp.Models = make(map[string][]string)
	}
	return fp
}

// Save는 필드 선택 상태를 파일에 저장한다
func (fp *FieldPrefs) Save() error {
	path := fieldPrefsPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(fp, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// GetFields는 모델의 저장된 필드 목록을 반환한다. 없으면 nil.
func (fp *FieldPrefs) GetFields(model string) []string {
	if fields, ok := fp.Models[model]; ok && len(fields) > 0 {
		return fields
	}
	return nil
}

// SetFields는 모델의 필드 목록을 저장한다
func (fp *FieldPrefs) SetFields(model string, fields []string) {
	fp.Models[model] = fields
}
