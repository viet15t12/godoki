// Package storage lưu dữ liệu cục bộ dưới dạng JSON trong thư mục cấu hình người dùng
// (Linux: ~/.config/sudoku/, dùng os.UserConfigDir()).
package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const CurrentVersion = 1

// Settings lưu cấu hình người dùng.
type Settings struct {
	Theme          string `json:"theme"`
	HighlightAreas bool   `json:"highlightAreas"`
	HighlightSame  bool   `json:"highlightSame"`
	ShowRemaining  bool   `json:"showRemaining"`
	Animations     bool   `json:"animations"`
	SoundEnabled   bool   `json:"soundEnabled"`
	MaxMistakes    int    `json:"maxMistakes"`
	LightningMode  bool   `json:"lightningMode"`
	AutoClearNotes bool   `json:"autoClearNotes"`
}

// DefaultSettings trả về cấu hình mặc định theo FEATURES.md.
func DefaultSettings() Settings {
	return Settings{
		Theme:          "dark",
		HighlightAreas: true,
		HighlightSame:  true,
		ShowRemaining:  true,
		Animations:     true,
		SoundEnabled:   true,
		MaxMistakes:    3,
		LightningMode:  false,
		AutoClearNotes: true,
	}
}

// NormalizeTheme chuẩn hoá tên theme hợp lệ.
func NormalizeTheme(theme string) string {
	switch theme {
	case "dark", "mono", "mono-v2", "mono-dark", "cream", "sky", "navy", "mint", "purple-dark", "lavender", "red", "pink", "winter", "winter-v2":
		return theme
	case "light":
		return "sky"
	default:
		return "dark"
	}
}

// DiffStats là thống kê cho một độ khó.
type DiffStats struct {
	Played     int `json:"played"`
	Won        int `json:"won"`
	BestTime   int `json:"bestTime"`   // giây, 0 = chưa có
	BestScore  int `json:"bestScore"`  // 0 = chưa có
	TotalTime  int `json:"totalTime"`  // tổng giây các ván thắng
	WinStreak  int `json:"winStreak"`  // chuỗi thắng hiện tại
	BestStreak int `json:"bestStreak"` // chuỗi thắng dài nhất
}

// Stats lưu thống kê theo từng độ khó.
type Stats struct {
	Version int                  `json:"version"`
	ByDiff  map[string]DiffStats `json:"byDiff"`
}

// NewStats khởi tạo thống kê rỗng.
func NewStats() Stats {
	return Stats{
		Version: CurrentVersion,
		ByDiff:  make(map[string]DiffStats),
	}
}

// Dir trả về thư mục dữ liệu của app, tạo nếu chưa có.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "sudoku")
	return dir, os.MkdirAll(dir, 0o755)
}

// WriteJSONInDir ghi v ra file JSON trong dir bằng cách ghi file tạm rồi os.Rename.
func WriteJSONInDir(dir, name string, v any) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, name+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, filepath.Join(dir, name)); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// ReadJSONInDir đọc file JSON trong dir vào v.
func ReadJSONInDir(dir, name string, v any) error {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// RemoveInDir xoá file name trong dir (bỏ qua nếu không tồn tại).
func RemoveInDir(dir, name string) error {
	err := os.Remove(filepath.Join(dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ExistsInDir kiểm tra file name có tồn tại trong dir hay không.
func ExistsInDir(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// WriteJSON ghi file JSON vào thư mục cấu hình mặc định của app.
func WriteJSON(name string, v any) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return WriteJSONInDir(dir, name, v)
}

// ReadJSON đọc file JSON từ thư mục cấu hình mặc định của app.
func ReadJSON(name string, v any) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return ReadJSONInDir(dir, name, v)
}

// Remove xoá file trong thư mục cấu hình mặc định.
func Remove(name string) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return RemoveInDir(dir, name)
}

// Exists kiểm tra file có tồn tại trong thư mục cấu hình mặc định không.
func Exists(name string) bool {
	dir, err := Dir()
	if err != nil {
		return false
	}
	return ExistsInDir(dir, name)
}

// LoadSettings đọc cài đặt hoặc trả về mặc định nếu chưa có/hỏng.
func LoadSettings() Settings {
	s := DefaultSettings()
	_ = ReadJSON("settings.json", &s)
	s.Theme = NormalizeTheme(s.Theme)
	return s
}

// SaveSettings lưu cài đặt xuống đĩa.
func SaveSettings(s Settings) error {
	s.Theme = NormalizeTheme(s.Theme)
	return WriteJSON("settings.json", s)
}

// LoadStats đọc thống kê hoặc trả về thống kê rỗng nếu chưa có/hỏng.
func LoadStats() Stats {
	st := NewStats()
	if err := ReadJSON("stats.json", &st); err != nil || st.Version != CurrentVersion || st.ByDiff == nil {
		return NewStats()
	}
	return st
}

// SaveStats lưu thống kê xuống đĩa.
func SaveStats(st Stats) error {
	st.Version = CurrentVersion
	return WriteJSON("stats.json", st)
}

// ResetStats xoá toàn bộ dữ liệu thống kê, lịch sử và thành tựu đã lưu.
func ResetStats() error {
	if err := Remove("stats.json"); err != nil {
		return err
	}
	_ = Remove(achievementsFileName)
	return ResetHistory()
}
