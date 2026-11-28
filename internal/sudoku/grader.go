package sudoku

import "fmt"

// grader.go — chấm độ khó của một đề.
//
// Giai đoạn 5: chạy bộ giải "kiểu người" (hints.go) lặp lại cho tới khi hết
// nước đi; kỹ thuật khó nhất phải dùng quyết định độ khó:
//
//	Easy   : chỉ Naked Single, Hidden Single
//	Medium : thêm Naked Pair, Pointing Pair
//	Hard   : thêm X-Wing và các kỹ thuật tương đương
//	Expert : cần Swordfish trở lên hoặc phải đoán (backtracking)

type Difficulty int

const (
	Easy Difficulty = iota
	Medium
	Hard
	Expert
)

func (d Difficulty) String() string {
	return [...]string{"easy", "medium", "hard", "expert"}[d]
}

// ParseDifficulty chuyển "easy" | "medium" | "hard" | "expert" thành Difficulty.
func ParseDifficulty(s string) (Difficulty, error) {
	for d := Easy; d <= Expert; d++ {
		if d.String() == s {
			return d, nil
		}
	}
	return Easy, fmt.Errorf("độ khó không hợp lệ: %q", s)
}

// Grade trả về độ khó của đề.
func Grade(puzzle Grid) (Difficulty, error) {
	// TODO (giai đoạn 5)
	return Easy, ErrNotImplemented
}
