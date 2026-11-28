// Package game quản lý MỘT VÁN CHƠI: ô nào đã điền, ghi chú, lỗi, điểm, undo/redo.
// Luật Sudoku nằm ở package sudoku; package này chỉ giữ trạng thái và quy tắc ván.
//
// game.go — kiểu dữ liệu gửi sang giao diện (View) và các thao tác của ván chơi.
// Hợp đồng JSON với frontend: xem docs/ARCHITECTURE.md.
package game

import (
	"errors"
	"fmt"
	"sync"

	"sudoku/internal/sudoku"
)

var (
	ErrNotImplemented = errors.New("chưa cài đặt")
	ErrGameFinished   = errors.New("ván chơi đã kết thúc")
	ErrGivenCell      = errors.New("không thể sửa ô đề cho sẵn")
)

const defaultMaxMistakes = 3

// CellView là trạng thái một ô gửi sang giao diện.
type CellView struct {
	Value int  `json:"value"` // 0 = trống
	Given bool `json:"given"` // ô đề cho sẵn, không sửa được
	Notes int  `json:"notes"` // bitmask ghi chú: bit n = số n
	Wrong bool `json:"wrong"` // số điền sai so với đáp án
}

// View là toàn bộ trạng thái ván chơi để vẽ lên màn hình.
type View struct {
	Cells      []CellView `json:"cells"`     // 81 phần tử
	Remaining  []int      `json:"remaining"` // [0..9]: số lần còn thiếu của mỗi chữ số (index 0 bỏ qua)
	Mistakes   int        `json:"mistakes"`
	MaxMistake int        `json:"maxMistakes"`
	Score      int        `json:"score"`
	Combo      int        `json:"combo"`
	ElapsedSec int        `json:"elapsedSec"`
	Difficulty string     `json:"difficulty"`
	Status     string     `json:"status"` // "playing" | "won" | "lost"
	CanUndo    bool       `json:"canUndo"`
	CanRedo    bool       `json:"canRedo"`
}

// HintView là gợi ý từng bước gửi sang giao diện.
type HintView struct {
	Technique string `json:"technique"`
	Cell      int    `json:"cell"`      // -1 nếu không có ô cụ thể
	Value     int    `json:"value"`     // 0 nếu chỉ loại ứng viên
	Highlight []int  `json:"highlight"` // các ô cần tô sáng
	Reason    string `json:"reason"`
}

// Game là một ván đang chơi.
type Game struct {
	mu          sync.Mutex
	puzzle      sudoku.Grid // đề gốc
	solution    sudoku.Grid // đáp án
	cells       [81]CellView
	difficulty  sudoku.Difficulty
	mistakes    int
	maxMistakes int
	score       int
	combo       int
	status      string
	// TODO (giai đoạn 3): ngăn xếp undo/redo.
}

// New tạo ván mới theo độ khó ("easy" | "medium" | "hard" | "expert").
func New(difficulty string) (*Game, error) {
	d, err := sudoku.ParseDifficulty(difficulty)
	if err != nil {
		return nil, err
	}
	puzzle, solution, err := sudoku.Generate(d)
	if err != nil {
		return nil, err
	}
	return newFromGrids(puzzle, solution, d), nil
}

func newFromGrids(puzzle, solution sudoku.Grid, d sudoku.Difficulty) *Game {
	g := &Game{
		puzzle:      puzzle,
		solution:    solution,
		difficulty:  d,
		maxMistakes: defaultMaxMistakes,
		status:      "playing",
	}
	for i, v := range puzzle {
		if v != 0 {
			g.cells[i] = CellView{
				Value: int(v),
				Given: true,
			}
		}
	}
	return g
}

// View dựng trạng thái để vẽ.
func (g *Game) View() View {
	g.mu.Lock()
	defer g.mu.Unlock()

	cells := make([]CellView, 81)
	copy(cells, g.cells[:])

	remaining := make([]int, 10)
	for n := 1; n <= 9; n++ {
		remaining[n] = 9
	}
	for _, c := range g.cells {
		if c.Value >= 1 && c.Value <= 9 && !c.Wrong && remaining[c.Value] > 0 {
			remaining[c.Value]--
		}
	}

	return View{
		Cells:      cells,
		Remaining:  remaining,
		Mistakes:   g.mistakes,
		MaxMistake: g.maxMistakes,
		Score:      g.score,
		Combo:      g.combo,
		Difficulty: g.difficulty.String(),
		Status:     g.status,
	}
}

func validateCellIndex(idx int) error {
	if idx < 0 || idx >= 81 {
		return fmt.Errorf("chỉ số ô không hợp lệ: %d (phải từ 0 đến 80)", idx)
	}
	return nil
}

func validateDigit(n int) error {
	if n < 1 || n > 9 {
		return fmt.Errorf("giá trị số không hợp lệ: %d (phải từ 1 đến 9)", n)
	}
	return nil
}

// Place điền số n (1-9) vào ô idx. Sai so với đáp án -> tăng lỗi, mất combo.
// Đúng -> xoá đánh dấu sai, kiểm tra thắng ván.
func (g *Game) Place(idx, n int) error {
	if err := validateCellIndex(idx); err != nil {
		return err
	}
	if err := validateDigit(n); err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return ErrGameFinished
	}
	cell := &g.cells[idx]
	if cell.Given {
		return ErrGivenCell
	}
	if cell.Value == n {
		return nil
	}

	cell.Value = n
	cell.Notes = 0
	if n == int(g.solution[idx]) {
		cell.Wrong = false
		if g.isBoardSolved() {
			g.status = "won"
		}
	} else {
		cell.Wrong = true
		g.mistakes++
		g.combo = 0
	}
	return nil
}

func (g *Game) isBoardSolved() bool {
	for i, c := range g.cells {
		if c.Value != int(g.solution[i]) || c.Wrong {
			return false
		}
	}
	return true
}

// ToggleNote bật/tắt ghi chú n trong ô idx.
func (g *Game) ToggleNote(idx, n int) error { return ErrNotImplemented }

// Erase xoá số/ghi chú của ô idx (không xoá ô đề cho sẵn).
func (g *Game) Erase(idx int) error {
	if err := validateCellIndex(idx); err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return ErrGameFinished
	}
	cell := &g.cells[idx]
	if cell.Given {
		return ErrGivenCell
	}
	cell.Value = 0
	cell.Notes = 0
	cell.Wrong = false
	return nil
}

func (g *Game) Undo() {}
func (g *Game) Redo() {}

// Hint trả về gợi ý từng bước dựa trên sudoku.NextStep.
func (g *Game) Hint() (HintView, error) { return HintView{}, ErrNotImplemented }

// Save lưu ván dở xuống đĩa (giai đoạn 6, dùng package storage).
func (g *Game) Save(elapsedSec int) error { return ErrNotImplemented }

// Load đọc ván dở đã lưu.
func Load() (*Game, error) { return nil, ErrNotImplemented }
