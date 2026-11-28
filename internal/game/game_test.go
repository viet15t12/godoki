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

	// Ô đã điền đúng (4) thì không được điền đè số khác và không tăng Mistakes.
	if err := g.Place(2, 9); err != ErrLockedCell {
		t.Fatalf("Place đè lên ô đã điền đúng phải trả ErrLockedCell, nhận %v", err)
	}
	v = g.View()
	if v.Cells[2].Value != 4 || v.Cells[2].Wrong || v.Mistakes != 1 {
		t.Fatalf("ô đã điền đúng bị thay đổi: cell=%+v mistakes=%d", v.Cells[2], v.Mistakes)
	}

	// Ô đã điền đúng cũng không thể bị Erase.
	if err := g.Erase(2); err != ErrLockedCell {
		t.Fatalf("Erase ô đã điền đúng phải trả ErrLockedCell, nhận %v", err)
	}
	if g.View().Cells[2].Value != 4 {
		t.Fatalf("ô đã điền đúng không được bị xoá")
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

func TestToggleNoteAndAutoClear(t *testing.T) {
	g := newTestGame(t)

	// Bật ghi chú số 4 và 2 ở ô idx 3 (cùng hàng với ô idx 2).
	if err := g.ToggleNote(3, 4); err != nil {
		t.Fatalf("ToggleNote(3, 4) lỗi: %v", err)
	}
	if err := g.ToggleNote(3, 2); err != nil {
		t.Fatalf("ToggleNote(3, 2) lỗi: %v", err)
	}
	wantNotes := (1 << 4) | (1 << 2)
	if got := g.View().Cells[3].Notes; got != wantNotes {
		t.Fatalf("Notes = %b, muốn %b", got, wantNotes)
	}

	// Tắt ghi chú số 2 ở ô 3.
	if err := g.ToggleNote(3, 2); err != nil {
		t.Fatalf("ToggleNote tắt lỗi: %v", err)
	}
	if got := g.View().Cells[3].Notes; got != (1 << 4) {
		t.Fatalf("Notes sau khi tắt = %b, muốn %b", got, 1<<4)
	}

	// Điền sai (1) vào ô 2 -> không tự xoá ghi chú ở ô 3.
	_ = g.ToggleNote(3, 1)
	_ = g.Place(2, 1)
	if g.View().Cells[3].Notes&(1<<1) == 0 {
		t.Fatalf("điền sai không được xoá ghi chú ở ô peer")
	}

	// Điền đúng (4) vào ô 2 -> tự xoá ghi chú số 4 ở ô 3, giữ ghi chú số 1.
	_ = g.Place(2, 4)
	notesAfter := g.View().Cells[3].Notes
	if notesAfter&(1<<4) != 0 {
		t.Fatalf("điền đúng phải tự xoá ghi chú số 4 ở ô peer")
	}
	if notesAfter&(1<<1) == 0 {
		t.Fatalf("không được xoá nhầm ghi chú khác ở ô peer")
	}

	// Ô đã có số thì ToggleNote bỏ qua.
	if err := g.ToggleNote(2, 5); err != nil {
		t.Fatalf("ToggleNote ô đã có số không được trả lỗi: %v", err)
	}
	if g.View().Cells[2].Notes != 0 {
		t.Fatalf("ô đã có số không được có ghi chú")
	}
}

func TestUndoRedoRestoresNotesAndKeepsMistakes(t *testing.T) {
	g := newTestGame(t)

	// Ghi chú 4 ở ô 3 (peer của ô 2) và ô 10 (peer cùng khối với ô 2).
	_ = g.ToggleNote(3, 4)
	_ = g.ToggleNote(10, 4)

	// Điền sai ở ô 2 -> mistakes = 1, sau đó điền đúng 4 ở ô 2 -> tự xoá ghi chú 4 ở ô 3 và 10.
	_ = g.Place(2, 1)
	_ = g.Place(2, 4)

	v := g.View()
	if !v.CanUndo || v.CanRedo {
		t.Fatalf("trạng thái CanUndo=%v CanRedo=%v không đúng", v.CanUndo, v.CanRedo)
	}
	if v.Cells[3].Notes != 0 || v.Cells[10].Notes != 0 {
		t.Fatalf("ghi chú 4 ở peers phải đã bị xoá")
	}

	// Undo lần 1: khôi phục ô 2 về (1, Wrong=true) VÀ khôi phục ghi chú 4 ở ô 3 và 10.
	g.Undo()
	v = g.View()
	if v.Cells[2].Value != 1 || !v.Cells[2].Wrong {
		t.Fatalf("Undo phải khôi phục ô 2 về trạng thái trước")
	}
	if v.Cells[3].Notes != (1<<4) || v.Cells[10].Notes != (1<<4) {
		t.Fatalf("Undo phải khôi phục ghi chú đã bị tự xoá ở peers: got %d, %d", v.Cells[3].Notes, v.Cells[10].Notes)
	}
	if v.Mistakes != 1 {
		t.Fatalf("Undo không được hoàn lại Mistakes")
	}
	if !v.CanRedo {
		t.Fatalf("sau Undo thì CanRedo phải true")
	}

	// Redo: áp dụng lại nước đi đúng 4 ở ô 2 và tự xoá ghi chú ở peers.
	g.Redo()
	v = g.View()
	if v.Cells[2].Value != 4 || v.Cells[2].Wrong {
		t.Fatalf("Redo phải khôi phục ô 2 = 4")
	}
	if v.Cells[3].Notes != 0 || v.Cells[10].Notes != 0 {
		t.Fatalf("Redo phải tự xoá lại ghi chú ở peers")
	}

	// Undo rồi làm thao tác mới -> xoá ngăn xếp Redo.
	g.Undo()
	_ = g.Erase(2)
	if g.View().CanRedo {
		t.Fatalf("thao tác mới sau Undo phải xoá Redo")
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

func TestScoringComboAndLost(t *testing.T) {
	g := newTestGame(t)

	// Điền đúng 2 lần liên tiếp -> combo = 2, điểm = 10 + (10+2) = 22.
	_ = g.Place(2, 4)
	_ = g.Place(3, 6)
	v := g.View()
	if v.Combo != 2 || v.Score != 22 {
		t.Fatalf("Combo=%d Score=%d, muốn Combo=2 Score=22", v.Combo, v.Score)
	}

	// Điền sai 3 lần -> mất combo, Status = "lost".
	_ = g.Place(5, 1) // sai (đáp án 8)
	if g.View().Combo != 0 {
		t.Fatalf("sai phải reset combo về 0")
	}
	_ = g.Place(5, 2) // sai
	_ = g.Place(5, 3) // sai lần 3 -> thua
	v = g.View()
	if v.Status != "lost" || v.Mistakes != 3 {
		t.Fatalf("Status=%q Mistakes=%d, muốn lost và 3", v.Status, v.Mistakes)
	}
}

func TestUnlimitedMistakes(t *testing.T) {
	puz, _ := sudoku.Parse(testPuzzleStr)
	sol, _ := sudoku.Parse(testSolutionStr)
	g := newFromGrids(puz, sol, sudoku.Easy)
	g.maxMistakes = 0

	for i := 0; i < 5; i++ {
		_ = g.Place(2, (i%3)+1) // 1,2,3 đều sai (đáp án 4)
	}
	if g.View().Status != "playing" {
		t.Fatalf("maxMistakes=0 không được thua")
	}
}

func TestHintAndAutoComplete(t *testing.T) {
	g := newTestGame(t)

	// Khi có ô điền sai, Hint báo wrong_cells.
	_ = g.Place(2, 1) // sai
	h, err := g.Hint()
	if err != nil {
		t.Fatalf("Hint lỗi: %v", err)
	}
	if h.Technique != "wrong_cells" {
		t.Fatalf("Technique = %q, muốn wrong_cells", h.Technique)
	}
	_ = g.Erase(2)

	// Gợi ý hợp lệ trên bảng bình thường.
	h, err = g.Hint()
	if err != nil {
		t.Fatalf("Hint lỗi: %v", err)
	}
	if h.Technique == "" || h.Reason == "" {
		t.Fatalf("Hint thiếu thông tin: %+v", h)
	}

	// Điền gần hết để kích hoạt AutoComplete.
	sol, _ := sudoku.Parse(testSolutionStr)
	emptyLeft := 0
	for i := 0; i < 81; i++ {
		if g.View().Cells[i].Given {
			continue
		}
		if emptyLeft < 3 {
			emptyLeft++
			continue
		}
		_ = g.Place(i, int(sol[i]))
	}
	if !g.View().CanAutoComplete {
		t.Fatalf("chỉ còn 3 ô phải bật CanAutoComplete")
	}
	if err := g.AutoComplete(); err != nil {
		t.Fatalf("AutoComplete lỗi: %v", err)
	}
	if g.View().Status != "won" {
		t.Fatalf("sau AutoComplete Status = %q, muốn won", g.View().Status)
	}
}

func TestAutoNotesAndUndo(t *testing.T) {
	g := newTestGame(t)

	// Ghi chú thủ công ở ô 2 (chỉ ghi chú số 1).
	if err := g.ToggleNote(2, 1); err != nil {
		t.Fatalf("ToggleNote lỗi: %v", err)
	}

	// AutoNotes với overwrite=false: giữ nguyên ô 2, điền nháp cho các ô trống khác.
	if err := g.AutoNotes(false); err != nil {
		t.Fatalf("AutoNotes(false) lỗi: %v", err)
	}
	v := g.View()
	if v.Cells[2].Notes != (1 << 1) {
		t.Fatalf("AutoNotes(false) không được ghi đè ô 2 đã có nháp: got %b", v.Cells[2].Notes)
	}
	// Ô 0 là given (5) không được có notes.
	if v.Cells[0].Notes != 0 || v.Cells[0].Value != 5 {
		t.Fatalf("AutoNotes không được đụng ô đã có số")
	}
	// Ô 3 trống (hàng 0 có 5,3,7; cột 3 có 1,8,4; khối 1 có 7,1,9,5) -> ứng viên hợp lệ là {2,6}.
	wantCell3 := (1 << 2) | (1 << 6)
	if v.Cells[3].Notes != wantCell3 {
		t.Fatalf("ô 3 notes = %b, muốn %b", v.Cells[3].Notes, wantCell3)
	}

	// Undo 1 lần: khôi phục toàn bộ bảng về trạng thái chỉ có ghi chú ở ô 2.
	g.Undo()
	v = g.View()
	if v.Cells[2].Notes != (1 << 1) {
		t.Fatalf("sau Undo ô 2 phải còn ghi chú cũ: got %b", v.Cells[2].Notes)
	}
	if v.Cells[3].Notes != 0 {
		t.Fatalf("sau Undo ô 3 phải về 0: got %b", v.Cells[3].Notes)
	}

	// AutoNotes với overwrite=true: ghi đè cả ô 2 (hàng 0 có 5,3,7; cột 2 có 8; khối 0 có 5,3,6,9,8 -> {1,2,4}).
	if err := g.AutoNotes(true); err != nil {
		t.Fatalf("AutoNotes(true) lỗi: %v", err)
	}
	wantCell2 := (1 << 1) | (1 << 2) | (1 << 4)
	if got := g.View().Cells[2].Notes; got != wantCell2 {
		t.Fatalf("AutoNotes(true) ô 2 = %b, muốn %b", got, wantCell2)
	}

	// Undo 1 lần: khôi phục ô 2 về (1<<1) và ô 3 về 0.
	g.Undo()
	v = g.View()
	if v.Cells[2].Notes != (1<<1) || v.Cells[3].Notes != 0 {
		t.Fatalf("Undo sau AutoNotes(true) không khôi phục đầy đủ: cell2=%b cell3=%b", v.Cells[2].Notes, v.Cells[3].Notes)
	}
}

func TestAutoClearNotesToggle(t *testing.T) {
	g := newTestGame(t)
	g.SetAutoClearNotes(false)

	_ = g.ToggleNote(3, 4)
	_ = g.Place(2, 4) // điền đúng 4 ở ô 2 (peer của ô 3)
	if g.View().Cells[3].Notes&(1<<4) == 0 {
		t.Fatalf("khi tắt AutoClearNotes, ghi chú 4 ở ô peer phải được giữ lại")
	}
}
