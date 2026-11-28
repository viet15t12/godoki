// Package storage lưu dữ liệu cục bộ dưới dạng JSON trong thư mục cấu hình người dùng
// (Linux: ~/.config/sudoku/, dùng os.UserConfigDir()).
//
// storage.go — giai đoạn 6 cài đặt:
//   - SaveGame / LoadGame: ván dở (JSON).
//   - Stats: số ván đã chơi/thắng, thời gian tốt nhất theo độ khó, điểm cao.
//   - Settings: giao diện sáng/tối, bật/tắt highlight, hoạt ảnh, giới hạn lỗi...
package storage

import (
	"os"
	"path/filepath"
)

// Dir trả về thư mục dữ liệu của app, tạo nếu chưa có.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "sudoku")
	return dir, os.MkdirAll(dir, 0o755)
}

// TODO (giai đoạn 6): WriteJSON(name string, v any) error, ReadJSON(name string, v any) error.
// Ghi file tạm rồi os.Rename để tránh hỏng dữ liệu khi tắt giữa chừng.
