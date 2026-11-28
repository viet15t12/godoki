package game

import (
	"testing"

	"sudoku/internal/sudoku"
)

const (
	testPuzzleStr   = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"
	testSolutionStr = "534678912672195348198342567859761423426853791713924856961537284287419635345286179"
)

func newTestGame(t *testing.T) *Game {
	t.Helper()
	p, err := sudoku.Parse(testPuzzleStr)
	if err != nil {
		t.Fatal(err)
	}
	s, err := sudoku.Parse(testSolutionStr)
	if err != nil {
		t.Fatal(err)
	}
	return newFromGrids(p, s, sudoku.Easy)
}

func TestNewAndView(t *testing.T) {
	g, err := New("easy")
	if err != nil {
		t.Fatalf("New(easy) lỗi: %v", err)
	}
	v := g.View()
	if len(v.Cells) != 81 {
		t.Fatalf("Cells len = %d, muốn 81", len(v.Cells))
	}
	if len(v.Remaining) != 10 {
		t.Fatalf("Remaining len = %d, muốn 10", len(v.Remaining))
	}
	if v.Status != "playing" {
		t.Fatalf("Status = %q, muốn playing", v.Status)
	}
	if v.Difficulty != "easy" {
		t.Fatalf("Difficulty = %q, muốn easy", v.Difficulty)
	}
	if _, err := New("invalid"); err == nil {
		t.Fatalf("New với độ khó không hợp lệ phải trả lỗi")
	}
}

func TestPlaceValidationAndRules(t *testing.T) {
	g := newTestGame(t)

	// Đầu vào không hợp lệ.
	if err := g.Place(-1, 1); err == nil {
		t.Fatalf("Place idx=-1 phải trả lỗi")
	}
	if err := g.Place(81, 1); err == nil {
		t.Fatalf("Place idx=81 phải trả lỗi")
	}
	if err := g.Place(2, 0); err == nil {
		t.Fatalf("Place n=0 phải trả lỗi")
	}
	if err := g.Place(2, 10); err == nil {
		t.Fatalf("Place n=10 phải trả lỗi")
	}

	// Ô đề cho sẵn (idx 0 = 5) không sửa được.
	if err := g.Place(0, 4); err == nil {
		t.Fatalf("Place vào ô given phải trả lỗi")
	}

	// Ô idx 2 trống, đáp án là 4. Điền sai (1) -> Wrong=true, Mistakes=1.
	if err := g.Place(2, 1); err != nil {
		t.Fatalf("Place sai lỗi bất ngờ: %v", err)
	}
	v := g.View()
	if !v.Cells[2].Wrong || v.Cells[2].Value != 1 {
		t.Fatalf("ô 2 phải mang giá trị 1 và Wrong=true")
	}
	if v.Mistakes != 1 {
		t.Fatalf("Mistakes = %d, muốn 1", v.Mistakes)
	}

	// Điền lại đúng số đang có -> không tăng lỗi.
	if err := g.Place(2, 1); err != nil {
		t.Fatalf("Place lại số cũ lỗi: %v", err)
	}
	if g.View().Mistakes != 1 {
		t.Fatalf("điền lại cùng số không được tăng Mistakes")
	}

	// Sửa bằng số đúng (4) -> Wrong=false, Remaining[4] giảm 1.
	beforeRem4 := g.View().Remaining[4]
	if err := g.Place(2, 4); err != nil {
		t.Fatalf("Place đúng lỗi: %v", err)
	}
	v = g.View()
	if v.Cells[2].Wrong || v.Cells[2].Value != 4 {
		t.Fatalf("ô 2 phải là 4 và Wrong=false")
	}
	if v.Remaining[4] != beforeRem4-1 {
		t.Fatalf("Remaining[4] = %d, muốn %d", v.Remaining[4], beforeRem4-1)
	}
}

func TestErase(t *testing.T) {
	g := newTestGame(t)

	if err := g.Erase(-1); err == nil {
		t.Fatalf("Erase idx=-1 phải trả lỗi")
	}
	if err := g.Erase(0); err == nil {
		t.Fatalf("Erase ô given phải trả lỗi")
	}

	_ = g.Place(2, 1) // điền sai
	if err := g.Erase(2); err != nil {
		t.Fatalf("Erase lỗi: %v", err)
	}
	v := g.View()
	if v.Cells[2].Value != 0 || v.Cells[2].Wrong {
		t.Fatalf("sau Erase ô 2 phải trống và Wrong=false")
	}
	if v.Mistakes != 1 {
		t.Fatalf("Erase không được hoàn lại Mistakes")
	}
}

func TestWinGame(t *testing.T) {
	g := newTestGame(t)
	sol, _ := sudoku.Parse(testSolutionStr)

	for i := 0; i < 81; i++ {
		if g.View().Cells[i].Given {
			continue
		}
		if err := g.Place(i, int(sol[i])); err != nil {
			t.Fatalf("Place(%d, %d) lỗi: %v", i, sol[i], err)
		}
	}

	v := g.View()
	if v.Status != "won" {
		t.Fatalf("Status = %q, muốn won", v.Status)
	}
	for n := 1; n <= 9; n++ {
		if v.Remaining[n] != 0 {
			t.Fatalf("Remaining[%d] = %d, muốn 0", n, v.Remaining[n])
		}
	}

	// Sau khi thắng, từ chối thao tác tiếp.
	if err := g.Place(2, 4); err == nil {
		t.Fatalf("Place sau khi thắng phải trả lỗi")
	}
	if err := g.Erase(2); err == nil {
		t.Fatalf("Erase sau khi thắng phải trả lỗi")
	}
}
